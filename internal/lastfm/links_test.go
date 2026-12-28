package lastfm

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestSongLinks(t *testing.T) {
	c := New()
	c.key = "private"
	c.users["1"] = &profile{name: "example", share: true}
	c.EnableCatalog()
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Query().Get("method") == "user.getRecentTracks" {
			return fixture(`{"recenttracks":{"track":[{"name":"Song & B","artist":{"#text":"Singer"}}]}}`)
		}
		return fixture(`{"track":{"name":"Song & B","artist":{"name":"Singer"},"userplaycount":"18"}}`)
	})
	c.catalog.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "itunes.apple.com" || r.URL.Query().Get("term") != "Singer Song & B" || strings.Contains(r.URL.String(), "private") || strings.Contains(r.URL.String(), "example") {
			t.Error("unexpected catalog request")
		}
		return fixture(`{"results":[{"artistName":"Other","trackName":"Song & B","artistId":666,"collectionId":1,"trackId":2},{"artistName":"Singer","trackName":"Song & B","artistId":123,"collectionId":456,"trackId":789}]}`)
	})
	t.Setenv("RAGEGPT_SPOTIFY_CLIENT_ID", "")
	call := func(name string, args ...string) string { return c.Chat(t.Context(), "1", "1", name, args) }
	got := call("song")
	if !strings.HasPrefix(got, "🎵 You last played Song & B by Singer (Play #18) ● Apple Music: https://music.apple.com/us/album/456?i=789 ● Artist: https://music.apple.com/us/artist/123 ● YouTube search: https://www.youtube.com/") {
		t.Fatal(got)
	}
	if got := call("song", "spotify"); !strings.Contains(got, "Spotify search: https://open.spotify.com/search/Song%20%26%20B%20Singer/tracks") {
		t.Fatal(got)
	}
	wk := call("whoknows")
	if !strings.HasPrefix(wk, `Who knows "Song & B" by Singer • all time • 1. example (18) ● Spotify search:`) || !strings.Contains(wk, "Singer/artists") {
		t.Fatal(wk)
	}
	if got := call("song", "apple"); got != call("song") || !strings.Contains(got, "Apple Music:") {
		t.Fatal(got)
	}
}

func TestSpotifyMetadata(t *testing.T) {
	t.Setenv("RAGEGPT_SPOTIFY_CLIENT_ID", "mock")
	t.Setenv("RAGEGPT_SPOTIFY_CLIENT_SECRET", "fake")
	c := newCatalog()
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "accounts.spotify.com" {
			id, secret, ok := r.BasicAuth()
			if !ok || id != "mock" || secret != "fake" {
				t.Error("auth")
			}
			return fixture(`{"access_token":"token","expires_in":3600}`)
		}
		if r.URL.Host != "api.spotify.com" || r.Header.Get("Authorization") != "Bearer token" {
			t.Error("token scope")
		}
		return fixture(`{"tracks":{"items":[{"name":"Title","id":"aaaaaaaaaaaaaaaaaaaaaa","artists":[{"id":"bbbbbbbbbbbbbbbbbbbbbb","name":"Singer"}]}]}}`)
	})
	l := c.resolve(t.Context(), songKey{"Singer", "Title"}, true)
	if !l.directSong || !l.directArtist || !strings.Contains(l.song, "/track/aaa") || !strings.Contains(l.artist, "/artist/bbb") {
		t.Fatal(l)
	}
}

func TestCompactMusic(t *testing.T) {
	t.Setenv("RAGEGPT_SITE_ORIGIN", "https://site.test")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /m/{id}", MusicLink)
	get := func(raw string) *httptest.ResponseRecorder {
		u, _ := url.Parse(raw)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", u.Path, nil))
		return w
	}
	l := searchLinks(songKey{"Singer", strings.Repeat("世界", 32)}, false)
	if compactLink("https://example.com") != "" || get("/m/unknown").Code != 410 {
		t.Fatal("invalid link")
	}
	if w := get(compactLink(l.song)); w.Code != 302 || w.Header().Get("Location") != l.song {
		t.Fatal(w)
	}
	if w := get(saveLink(l.song + "\n" + l.artist)); w.Code != 200 || strings.Count(w.Body.String(), "href=") != 2 || strings.Contains(w.Body.String(), "ZgotmplZ") {
		t.Fatal(w.Body.String())
	}
}
