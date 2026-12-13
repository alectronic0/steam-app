// Package steam is a minimal Steam Web API client: only the calls the comparison needs.
package steam

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	ErrNotFound       = errors.New("steam profile not found")
	ErrPrivateLibrary = errors.New("game library is private")
)

var steamID64 = regexp.MustCompile(`^7656\d{13}$`)

type Client struct {
	apiKey   string
	apiURL   string
	storeURL string
	http     *http.Client
}

func New(apiKey string) *Client {
	return &Client{
		apiKey:   apiKey,
		apiURL:   "https://api.steampowered.com",
		storeURL: "https://store.steampowered.com",
		http:     &http.Client{Timeout: 10 * time.Second},
	}
}

type Player struct {
	SteamID    string `json:"steamid"`
	Name       string `json:"personaname"`
	ProfileURL string `json:"profileurl"`
	Avatar     string `json:"avatarfull"`
}

type Game struct {
	AppID           int    `json:"appid"`
	Name            string `json:"name"`
	PlaytimeMinutes int    `json:"playtime_forever"`
	IconHash        string `json:"img_icon_url"`
}

// ParseInput turns a SteamID64, profile URL or vanity name into either an ID or a vanity name.
func ParseInput(input string) (id string, vanity string) {
	s := strings.TrimSpace(input)
	s = strings.TrimSuffix(s, "/")
	if i := strings.LastIndex(s, "/"); i >= 0 {
		s = s[i+1:]
	}
	if steamID64.MatchString(s) {
		return s, ""
	}
	return "", s
}

func (c *Client) ResolveVanity(ctx context.Context, name string) (string, error) {
	var out struct {
		Response struct {
			SteamID string `json:"steamid"`
			Success int    `json:"success"`
		} `json:"response"`
	}
	q := url.Values{"vanityurl": {name}}
	if err := c.get(ctx, c.apiURL+"/ISteamUser/ResolveVanityURL/v1/", q, &out); err != nil {
		return "", err
	}
	if out.Response.Success != 1 {
		return "", fmt.Errorf("%q: %w", name, ErrNotFound)
	}
	return out.Response.SteamID, nil
}

func (c *Client) Players(ctx context.Context, ids []string) ([]Player, error) {
	var out struct {
		Response struct {
			Players []Player `json:"players"`
		} `json:"response"`
	}
	q := url.Values{"steamids": {strings.Join(ids, ",")}}
	if err := c.get(ctx, c.apiURL+"/ISteamUser/GetPlayerSummaries/v2/", q, &out); err != nil {
		return nil, err
	}
	return out.Response.Players, nil
}

func (c *Client) OwnedGames(ctx context.Context, id string) ([]Game, error) {
	var out struct {
		Response struct {
			GameCount *int   `json:"game_count"`
			Games     []Game `json:"games"`
		} `json:"response"`
	}
	q := url.Values{"steamid": {id}, "include_appinfo": {"1"}, "include_played_free_games": {"1"}}
	if err := c.get(ctx, c.apiURL+"/IPlayerService/GetOwnedGames/v1/", q, &out); err != nil {
		return nil, err
	}
	if out.Response.GameCount == nil {
		return nil, ErrPrivateLibrary
	}
	return out.Response.Games, nil
}

// Categories returns the store category names for an app (e.g. "Online Co-op").
func (c *Client) Categories(ctx context.Context, appID int) ([]string, error) {
	var out map[string]struct {
		Success bool `json:"success"`
		Data    struct {
			Categories []struct {
				Description string `json:"description"`
			} `json:"categories"`
		} `json:"data"`
	}
	id := strconv.Itoa(appID)
	q := url.Values{"appids": {id}, "filters": {"categories"}}
	if err := c.getPublic(ctx, c.storeURL+"/api/appdetails", q, &out); err != nil {
		return nil, err
	}
	names := []string{}
	for _, cat := range out[id].Data.Categories {
		names = append(names, cat.Description)
	}
	return names, nil
}

func (c *Client) get(ctx context.Context, endpoint string, q url.Values, dst any) error {
	q.Set("key", c.apiKey)
	return c.getPublic(ctx, endpoint, q, dst)
}

func (c *Client) getPublic(ctx context.Context, endpoint string, q url.Values, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+q.Encode(), nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// *url.Error embeds the full URL, which contains the API key.
		var ue *url.Error
		if errors.As(err, &ue) {
			return fmt.Errorf("steam request %s: %w", req.URL.Path, ue.Err)
		}
		return fmt.Errorf("steam request %s: failed", req.URL.Path)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("steam %s: status %d", req.URL.Path, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return fmt.Errorf("decode %s: %w", req.URL.Path, err)
	}
	return nil
}
