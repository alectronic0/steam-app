package steam

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseInput(t *testing.T) {
	tests := map[string]struct {
		input      string
		wantID     string
		wantVanity string
	}{
		"steam id":     {input: "76561197960287930", wantID: "76561197960287930"},
		"profile url":  {input: "https://steamcommunity.com/profiles/76561197960287930/", wantID: "76561197960287930"},
		"vanity url":   {input: "https://steamcommunity.com/id/gabelogannewell", wantVanity: "gabelogannewell"},
		"bare vanity":  {input: "  gabelogannewell ", wantVanity: "gabelogannewell"},
		"short number": {input: "12345", wantVanity: "12345"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			id, vanity := ParseInput(tc.input)
			assert.Equal(t, tc.wantID, id)
			assert.Equal(t, tc.wantVanity, vanity)
		})
	}
}
