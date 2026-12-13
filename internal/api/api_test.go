package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alectronic0/steam-app/internal/cache"
	"github.com/alectronic0/steam-app/internal/steam"
)

type fakeSteam struct{}

func (fakeSteam) ResolveVanity(_ context.Context, name string) (string, error) {
	ids := map[string]string{"alice": "76561190000000001", "bob": "76561190000000002"}
	if id, ok := ids[name]; ok {
		return id, nil
	}
	return "", steam.ErrNotFound
}

func (fakeSteam) Players(_ context.Context, ids []string) ([]steam.Player, error) {
	out := []steam.Player{}
	for _, id := range ids {
		out = append(out, steam.Player{SteamID: id, Name: "p" + id[len(id)-1:]})
	}
	return out, nil
}

func (fakeSteam) OwnedGames(_ context.Context, id string) ([]steam.Game, error) {
	if id == "76561190000000003" {
		return nil, steam.ErrPrivateLibrary
	}
	return []steam.Game{{AppID: 10, Name: "Shared"}}, nil
}

func (fakeSteam) Categories(context.Context, int) ([]string, error) {
	return []string{"Online Co-op"}, nil
}

func TestCompare(t *testing.T) {
	tests := map[string]struct {
		query      string
		wantStatus int
		wantGames  int
		wantErrors []string
	}{
		"two vanity names":     {query: "?u=alice&u=bob", wantStatus: 200, wantGames: 1, wantErrors: []string{"", ""}},
		"unknown and private":  {query: "?u=alice&u=nobody&u=76561190000000003", wantStatus: 200, wantGames: 0, wantErrors: []string{"", "profile not found", "game library is private"}},
		"one user is rejected": {query: "?u=alice", wantStatus: 400},
	}
	h := New(fakeSteam{}, cache.Noop{}, fstest.MapFS{"index.html": {Data: []byte("ui")}})
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/compare"+tc.query, nil))
			require.Equal(t, tc.wantStatus, rec.Code)
			if tc.wantStatus != 200 {
				return
			}
			var res compareResponse
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
			assert.Len(t, res.Games, tc.wantGames)
			errs := []string{}
			for _, u := range res.Users {
				errs = append(errs, u.Error)
			}
			assert.Equal(t, tc.wantErrors, errs)
		})
	}
}

func TestServesUI(t *testing.T) {
	h := New(fakeSteam{}, cache.Noop{}, fstest.MapFS{"index.html": {Data: []byte("ui")}})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	assert.Equal(t, 200, rec.Code)
	assert.Equal(t, "ui", rec.Body.String())
}

func TestCompareDeduplicatesInputs(t *testing.T) {
	h := New(fakeSteam{}, cache.Noop{}, fstest.MapFS{})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/compare?u=alice&u=Alice&u=bob", nil))
	require.Equal(t, 200, rec.Code)
	var res compareResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
	assert.Len(t, res.Users, 2)
}

func TestCompareRateLimited(t *testing.T) {
	h := New(fakeSteam{}, cache.Noop{}, fstest.MapFS{})
	codes := map[int]int{}
	for range 12 {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/compare?u=alice&u=bob", nil))
		codes[rec.Code]++
	}
	assert.Equal(t, 10, codes[http.StatusOK])
	assert.Equal(t, 2, codes[http.StatusTooManyRequests])
}

func TestRateLimitIgnoresForwardedFor(t *testing.T) {
	h := New(fakeSteam{}, cache.Noop{}, fstest.MapFS{})
	last := 0
	for i := range 12 {
		req := httptest.NewRequest(http.MethodGet, "/api/compare?u=alice&u=bob", nil)
		req.Header.Set("X-Forwarded-For", "10.0.0."+strconv.Itoa(i))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		last = rec.Code
	}
	assert.Equal(t, http.StatusTooManyRequests, last)
}

func TestLimiterSweepKeepsActiveClients(t *testing.T) {
	l := newLimiter(time.Hour, 1)
	start := time.Now()
	require.True(t, l.allow("active", start))
	require.True(t, l.allow("idle", start))
	later := start.Add(idleAfter + 2*time.Minute)
	l.clients["active"].lastSeen = later.Add(-time.Minute)
	assert.False(t, l.allow("active", later), "active client must stay limited")
	_, idleKept := l.clients["idle"]
	assert.False(t, idleKept)
}

func TestClientIP(t *testing.T) {
	tests := map[string]struct {
		remote string
		want   string
	}{
		"ipv4":          {remote: "1.2.3.4:5000", want: "1.2.3.4"},
		"ipv6 grouped":  {remote: "[2001:db8:1:2:aaaa::1]:443", want: "2001:db8:1:2::/64"},
		"ipv6 same /64": {remote: "[2001:db8:1:2:ffff::9]:443", want: "2001:db8:1:2::/64"},
		"unparseable":   {remote: "garbage", want: "garbage"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = tc.remote
			assert.Equal(t, tc.want, clientIP(r))
		})
	}
}

func TestLimiterFailsClosedWhenFull(t *testing.T) {
	l := newLimiter(time.Second, 1)
	now := time.Now()
	for i := range maxClients {
		l.clients[strconv.Itoa(i)] = &client{lastSeen: now}
	}
	l.lastSweep = now
	assert.False(t, l.allow("new", now))
}
