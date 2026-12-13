// Package api serves the comparison endpoint and the embedded UI.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/alectronic0/steam-app/internal/cache"
	"github.com/alectronic0/steam-app/internal/compare"
	"github.com/alectronic0/steam-app/internal/steam"
)

const (
	maxUsers          = 8
	maxCategoryLookup = 100
)

type Steam interface {
	ResolveVanity(ctx context.Context, name string) (string, error)
	Players(ctx context.Context, ids []string) ([]steam.Player, error)
	OwnedGames(ctx context.Context, id string) ([]steam.Game, error)
	Categories(ctx context.Context, appID int) ([]string, error)
}

type Server struct {
	steam Steam
	cache cache.Cache
}

func New(s Steam, c cache.Cache, ui fs.FS) http.Handler {
	srv := &Server{steam: s, cache: c}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/compare", newLimiter(6*time.Second, 10).wrap(srv.compare))
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.Handle("GET /", http.FileServerFS(ui))
	return mux
}

type userResult struct {
	Input  string        `json:"input"`
	Player *steam.Player `json:"player,omitempty"`
	Games  int           `json:"gameCount"`
	Error  string        `json:"error,omitempty"`
}

type compareResponse struct {
	Users []userResult         `json:"users"`
	Games []compare.SharedGame `json:"games"`
}

func (s *Server) compare(w http.ResponseWriter, r *http.Request) {
	inputs := unique(r.URL.Query()["u"])
	if len(inputs) < 2 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "give at least 2 users (?u=a&u=b)"})
		return
	}
	if len(inputs) > maxUsers {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "max " + strconv.Itoa(maxUsers) + " users"})
		return
	}

	ctx := r.Context()
	users := make([]userResult, len(inputs))
	libs := make([]*compare.Library, len(inputs))
	g, gctx := errgroup.WithContext(ctx)
	for i, in := range inputs {
		users[i].Input = in
		g.Go(func() error {
			lib, err := s.library(gctx, in)
			if err != nil {
				users[i].Error = userError(err)
				return nil
			}
			libs[i] = lib
			users[i].Games = len(lib.Games)
			return nil
		})
	}
	_ = g.Wait()

	found := []compare.Library{}
	ids := []string{}
	for _, lib := range libs {
		if lib == nil {
			continue
		}
		found = append(found, *lib)
		ids = append(ids, lib.SteamID)
	}
	s.attachPlayers(ctx, users, libs, ids)

	games := []compare.SharedGame{}
	if len(found) >= 2 {
		games = compare.Games(found, 2)
		s.attachCategories(ctx, games)
	}
	writeJSON(w, http.StatusOK, compareResponse{Users: users, Games: games})
}

func (s *Server) library(ctx context.Context, input string) (*compare.Library, error) {
	id, vanity := steam.ParseInput(input)
	if id == "" {
		resolved, err := cache.Fetch(ctx, s.cache, "vanity:"+vanity, 7*24*time.Hour, func() (string, error) {
			return s.steam.ResolveVanity(ctx, vanity)
		})
		if err != nil {
			return nil, err
		}
		id = resolved
	}
	games, err := cache.Fetch(ctx, s.cache, "owned:"+id, time.Hour, func() ([]steam.Game, error) {
		return s.steam.OwnedGames(ctx, id)
	})
	if err != nil {
		return nil, err
	}
	return &compare.Library{SteamID: id, Games: games}, nil
}

func (s *Server) attachPlayers(ctx context.Context, users []userResult, libs []*compare.Library, ids []string) {
	if len(ids) == 0 {
		return
	}
	players, err := s.steam.Players(ctx, ids)
	if err != nil {
		log.Printf("player summaries: %v", err)
		return
	}
	byID := map[string]steam.Player{}
	for _, p := range players {
		byID[p.SteamID] = p
	}
	for i, lib := range libs {
		if lib == nil {
			continue
		}
		p := byID[lib.SteamID]
		users[i].Player = &p
	}
}

// attachCategories adds store categories (co-op, multiplayer...) to the first maxCategoryLookup games.
func (s *Server) attachCategories(ctx context.Context, games []compare.SharedGame) {
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(8)
	for i := range games {
		if i >= maxCategoryLookup {
			break
		}
		g.Go(func() error {
			key := "categories:" + strconv.Itoa(games[i].AppID)
			cats, err := cache.Fetch(gctx, s.cache, key, 7*24*time.Hour, func() ([]string, error) {
				return s.steam.Categories(gctx, games[i].AppID)
			})
			if err != nil {
				return nil
			}
			games[i].Categories = cats
			return nil
		})
	}
	_ = g.Wait()
}

func unique(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range in {
		key := strings.ToLower(strings.TrimSpace(s))
		if key == "" {
			continue
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, s)
	}
	return out
}

func userError(err error) string {
	if errors.Is(err, steam.ErrNotFound) {
		return "profile not found"
	}
	if errors.Is(err, steam.ErrPrivateLibrary) {
		return "game library is private"
	}
	log.Printf("library: %v", err)
	return "could not load from Steam"
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write json: %v", err)
	}
}
