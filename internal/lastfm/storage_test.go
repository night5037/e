package lastfm

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPersistMusic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lastfm-links.json")
	start := func() *Client {
		c := New()
		c.key = "not-for-disk"
		c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
			switch r.URL.Query().Get("method") {
			case "user.getInfo":
				return fixture(`{"user":{"name":"Alexa"}}`)
			case "user.getRecentTracks":
				return fixture(`{"recenttracks":{"track":[{"name":"SongName","artist":{"#text":"Singer"}}]}}`)
			case "artist.getInfo":
				return fixture(`{"artist":{"name":"Singer","userplaycount":72}}`)
			}
			return fixture(`{"error":6}`)
		})
		if err := c.LoadLinks(path); err != nil {
			t.Fatal(err)
		}
		return c
	}
	c := start()
	call := func(name string, args ...string) string {
		return c.ChatAs(t.Context(), "viewer", "42", "42", name, args)
	}
	if got := call("linklastfm", "Alexa"); !strings.Contains(got, "Saved across restarts") {
		t.Fatal(got)
	}
	if got := call("song", "spotify"); !strings.Contains(got, "Spotify") {
		t.Fatal(got)
	}
	c.users["42"].pending = "token-test"
	if got := call("whoknows", "Singer"); !strings.Contains(got, "viewer (72)") {
		t.Fatal(got)
	}
	data, e := os.ReadFile(path)
	if e != nil || strings.Contains(string(data), "not-for-disk") || strings.Contains(string(data), "token-test") || strings.Contains(string(data), "Singer") {
		t.Fatal("unexpected storage contents")
	}
	c = start()
	if got := call("song"); !strings.Contains(got, "Spotify") {
		t.Fatal(got)
	}
	if got := call("whoknows", "Singer"); !strings.Contains(got, "viewer (72)") || !strings.Contains(got, "Spotify") {
		t.Fatal(got)
	}
	call("song", "apple")
	c = start()
	if got := call("song"); !strings.Contains(got, "Apple Music") {
		t.Fatal(got)
	}
	original := c.path
	c.path = filepath.Dir(path)
	if got := call("song", "spotify"); !strings.Contains(got, "storage") || c.users["42"].spotify {
		t.Fatal(got)
	}
	if got := call("unlinklastfm"); !strings.Contains(got, "Retry") || c.users["42"] == nil {
		t.Fatal(got)
	}
	c.path = original
	if got := call("unlinklastfm"); !strings.Contains(got, "cleared") {
		t.Fatal(got)
	}
	c = start()
	if got := call("song"); !strings.Contains(got, "?linkfm") {
		t.Fatal(got)
	}
}

func TestBadLinkFile(t *testing.T) {
	for _, s := range []string{"{", `{"Version":1,"Links":null}`, `{"Version":1,"Links":{"1":{"Name":"X","Login":"bad login"}}}`, `{"Version":2,"Links":{}}`} {
		path := filepath.Join(t.TempDir(), "links")
		if err := os.WriteFile(path, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
		c := New()
		if c.LoadLinks(path) == nil || c.Unlink("1") == nil {
			t.Fatal("bad data accepted")
		}
		if data, _ := os.ReadFile(path); string(data) != s {
			t.Fatal("corrupt file overwritten")
		}
	}
}
