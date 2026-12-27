package lastfm

import (
	"net/http"
	"strings"
	"testing"
)

func TestChatMusic(t *testing.T) {
	c := New()
	c.key = "test"
	c.secret = ""
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		if q.Get("api_key") != "test" || q.Get("user") != "example" || q.Has("api_sig") {
			t.Fatal("invalid public request")
		}
		switch q.Get("method") {
		case "user.getInfo":
			return fixture(`{"user":{"name":"example"}}`)
		case "user.getRecentTracks":
			return fixture(`{"recenttracks":{"@attr":{"total":"324"},"track":[{"name":"Test Title","artist":{"#text":"Test Artist"},"@attr":{"nowplaying":"true"}}]}}`)
		}
		return fixture(`{"error":6}`)
	})
	call := func(name string, args ...string) string { return c.Chat(t.Context(), "42", "42", name, args) }
	if got := call("linklastfm", "example"); !strings.Contains(got, "Linked public Last.fm profile example") {
		t.Fatal(got)
	}
	if got := call("song"); !strings.Contains(got, "Test Artist — Test Title") {
		t.Fatal(got)
	}
	if got := call("scrobbles"); !strings.Contains(got, "324 total") {
		t.Fatal(got)
	}
	if got := call("unlinklastfm"); !strings.Contains(got, "cleared") {
		t.Fatal(got)
	}
	if got := call("song"); !strings.Contains(got, "?linkfm") {
		t.Fatal(got)
	}
}
