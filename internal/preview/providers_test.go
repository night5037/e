package preview

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPublicProviders(t *testing.T) {
	if os.Getenv("RAGEGPT_CHECK_PROVIDERS") != "1" {
		t.Skip()
	}
	testRealChatQueries(t)
	for _, tc := range []struct{ source, key, line string }{
		{"gameinfo", "Portal", "-gameinfo Portal"}, {"gameinfo", "730", "-steamplayers 730"}, {"gameinfo", "pokemon:pikachu", "-dex 25"},
		{"anime", "Cowboy Bebop", "-anime Cowboy Bebop"}, {"anime", "manga:Death Note", "-manga Death Note"},
		{"words", "orbit", "-define orbit"},
		{"weather", "Miami FL", "-weather Miami FL"},
		{"jaylen", "2026", "-events"}, {"potat", "25", "-emote Kappa"}, {"history", Channel, "-laststream"}, {"seventv", Channel, "-set"}, {"bttv", Channel, "-bttv"}, {"ffz", Channel, "-ffz"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			if tc.source == "anime" && strings.HasPrefix(tc.key, "manga:") {
				time.Sleep(5 * time.Second)
			}
			s, e := OpenSession(filepath.Join(t.TempDir(), "channel.json"))
			if e != nil {
				t.Fatal(e)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
			defer cancel()
			source := s.SourceForRefresh(tc.source)
			if source == nil {
				t.Fatal("source disabled")
			}
			if _, err := source.Refresh(ctx, tc.key); err != nil {
				if tc.source == "anime" {
					t.Fatal("AniList refresh:", err)
				}
				t.Fatal("refresh unavailable")
			}
			r, d := s.Try(t.Context(), "you", tc.line, true, true, time.Now().UTC())
			if d != "" || r == "" || strings.HasPrefix(r, "Refresh") || strings.HasPrefix(r, "No fresh") {
				t.Fatal("no result after refresh")
			}
		})
	}
}
