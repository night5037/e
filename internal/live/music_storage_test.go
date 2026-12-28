package live

import (
	"github.com/night5037/e/internal/command"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMusicPrivacyRestarts(t *testing.T) {
	for _, remove := range []string{"?unlinkfm", "?optout all", "?forgetme"} {
		t.Run(remove, func(t *testing.T) {
			dir := t.TempDir()
			file := filepath.Join(dir, "links.json")
			if err := os.WriteFile(file, []byte(`{"Version":1,"Links":{"42":{"Login":"viewer","Name":"Example","Spotify":true}}}`), 0600); err != nil {
				t.Fatal(err)
			}
			var c *Chat
			var h map[string]command.Handler
			restart := func() {
				c = &Chat{channel: "123"}
				h = c.handlers()
				if err := c.LoadCookies(filepath.Join(dir, "cookies")); err != nil {
					t.Fatal(err)
				}
				if err := c.LoadMusic(file); err != nil {
					t.Fatal(err)
				}
			}
			run := func(line string) string {
				r, err := command.LiveParse(command.Input{ID: "test", UserID: "42", Login: "viewer", Text: line})
				if err != nil {
					t.Fatal(err)
				}
				r.SubjectID = "42"
				s, err := h[r.Command.Name](t.Context(), r)
				if err != nil {
					t.Fatal(err)
				}
				return s
			}
			restart()
			got := run("?optout wk")
			restart()
			if c.music.Visible(t.Context(), "99", "42") {
				t.Fatal("optout lost", got)
			}
			run("?optin wk")
			restart()
			if !c.music.Visible(t.Context(), "99", "42") {
				t.Fatal("optin lost")
			}
			if b, _ := os.ReadFile(file); !strings.Contains(string(b), "Example") {
				t.Fatal("optout deleted link")
			}
			got = run(remove)
			restart()
			if b, err := os.ReadFile(file); err != nil || strings.Contains(string(b), "Example") {
				t.Fatal("link survived", got)
			}
		})
	}
}
