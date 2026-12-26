package twitchauth

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/night5037/e/internal/preview"
)

func TestRefreshEmotes(t *testing.T) {
	const sample = `{"data":[{"id":"emotesv2_abc","name":"rageWave","emote_type":"subscriptions","format":["static","animated"],"images":{"url_1x":"https://example.org/"}}],"ignored":"private"}`
	body := sample + strings.Repeat(" ", 65536)
	s := mockSession(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer example-access" {
			t.Fatal("unexpected authorization")
		}
		switch r.URL.String() {
		case issuer + "validate":
			io.WriteString(w, identity)
		case users:
			io.WriteString(w, channel)
		case "https://api.twitch.tv/helix/chat/emotes?broadcaster_id=36926489":
			if r.Header.Get("Client-Id") != "app" {
				t.Fatal("missing Client-ID")
			}
			io.WriteString(w, body)
		default:
			t.Fatal("unexpected endpoint")
		}
	})
	file := filepath.Join(t.TempDir(), preview.TwitchEmotesFile)
	if err := s.RefreshEmotes(t.Context(), file); err != ErrLogin {
		t.Fatal(err)
	}
	if err := s.vault.Save(Pair{Access: "example-access", Refresh: "example-refresh"}); err != nil {
		t.Fatal(err)
	}
	if err := s.RefreshEmotes(t.Context(), file); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, sensitive := range []string{"example-access", "example-refresh", "private", "example.org"} {
		if strings.Contains(string(raw), sensitive) {
			t.Fatal("unexpected snapshot field")
		}
	}
	var snap preview.TwitchEmoteSnapshot
	if json.Unmarshal(raw, &snap) != nil || !snap.Valid(time.Now()) || len(snap.Entries) != 1 || !snap.Entries[0].Animated || snap.Entries[0].URL != "https://static-cdn.jtvnw.net/emoticons/v2/emotesv2_abc/animated/dark/3.0" {
		t.Fatal("unexpected entry")
	}
	for _, invalid := range []string{"{}", strings.Replace(sample, "emotesv2_abc", "../bad", 1), strings.Replace(sample, "subscriptions", "unknown", 1), sample + strings.Repeat(" ", 1<<20)} {
		body = invalid
		if err := s.RefreshEmotes(t.Context(), file); err != ErrService {
			t.Fatal("bad response accepted")
		}
		current, err := os.ReadFile(file)
		if err != nil || string(raw) != string(current) {
			t.Fatal("failed refresh changed snapshot")
		}
	}
}
