package compare

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/alectronic0/steam-app/internal/steam"
)

func TestGames(t *testing.T) {
	a := Library{SteamID: "a", Games: []steam.Game{{AppID: 1, Name: "Alpha"}, {AppID: 2, Name: "Beta"}, {AppID: 3, Name: "Gamma"}}}
	b := Library{SteamID: "b", Games: []steam.Game{{AppID: 2, Name: "Beta"}, {AppID: 3, Name: "Gamma"}}}
	c := Library{SteamID: "c", Games: []steam.Game{{AppID: 3, Name: "Gamma"}, {AppID: 1, Name: "Alpha"}}}

	tests := map[string]struct {
		libs      []Library
		minOwners int
		wantIDs   []int
	}{
		"two users":               {libs: []Library{a, b}, minOwners: 2, wantIDs: []int{2, 3}},
		"three users all own":     {libs: []Library{a, b, c}, minOwners: 3, wantIDs: []int{3}},
		"three users two or more": {libs: []Library{a, b, c}, minOwners: 2, wantIDs: []int{3, 1, 2}},
		"no overlap":              {libs: []Library{b, {SteamID: "d"}}, minOwners: 2, wantIDs: []int{}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ids := []int{}
			for _, g := range Games(tc.libs, tc.minOwners) {
				ids = append(ids, g.AppID)
			}
			assert.Equal(t, tc.wantIDs, ids)
		})
	}
}
