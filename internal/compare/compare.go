// Package compare works out which games a group of players have in common.
package compare

import (
	"sort"
	"strconv"

	"github.com/alectronic0/steam-app/internal/steam"
)

type Library struct {
	SteamID string
	Games   []steam.Game
}

type SharedGame struct {
	AppID      int            `json:"appId"`
	Name       string         `json:"name"`
	IconURL    string         `json:"iconUrl"`
	Owners     []string       `json:"owners"`
	Playtime   map[string]int `json:"playtimeMinutes"`
	Categories []string       `json:"categories,omitempty"`
}

// Games returns every game owned by at least minOwners libraries, most owners first then by name.
func Games(libs []Library, minOwners int) []SharedGame {
	byID := map[int]*SharedGame{}
	for _, lib := range libs {
		for _, g := range lib.Games {
			sg, ok := byID[g.AppID]
			if !ok {
				sg = &SharedGame{AppID: g.AppID, Name: g.Name, IconURL: iconURL(g), Playtime: map[string]int{}}
				byID[g.AppID] = sg
			}
			sg.Owners = append(sg.Owners, lib.SteamID)
			sg.Playtime[lib.SteamID] = g.PlaytimeMinutes
		}
	}

	out := []SharedGame{}
	for _, sg := range byID {
		if len(sg.Owners) < minOwners {
			continue
		}
		out = append(out, *sg)
	}
	sort.Slice(out, func(i, j int) bool {
		if len(out[i].Owners) != len(out[j].Owners) {
			return len(out[i].Owners) > len(out[j].Owners)
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func iconURL(g steam.Game) string {
	if g.IconHash == "" {
		return ""
	}
	return "https://media.steampowered.com/steamcommunity/public/images/apps/" +
		strconv.Itoa(g.AppID) + "/" + g.IconHash + ".jpg"
}
