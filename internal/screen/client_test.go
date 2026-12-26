package screen

import (
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

const showData = `{"id":1,"name":"Under the Dome","premiered":"2013-06-24","summary":"private plot","_embedded":{"nextepisode":{"season":2,"number":1,"airstamp":"2099-01-02T01:00:00+01:00"}}}`
const episodeData = `{"name":"Pilot","season":1,"number":1,"summary":"plot"}`
const movieData = `{"Response":"True","Type":"movie","Title":"Inception","Year":"2010","Runtime":"148 min","Actors":"Leonardo DiCaprio, Joseph Gordon-Levitt, Elliot Page, Fourth","Director":"Christopher Nolan","Plot":"private plot"}`

func TestTV(t *testing.T) {
	t.Setenv("RAGEGPT_OMDB_API_KEY", "private")
	c := New()
	calls := 0
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Host != "api.tvmaze.com" || strings.Contains(r.URL.String(), "private") || r.Header.Get("Authorization") != "" {
			t.Fatal("unexpected request")
		}
		switch r.URL.Path {
		case "/singlesearch/shows":
			if r.URL.Query().Get("q") != "under the dome" || r.URL.Query().Get("embed") != "nextepisode" {
				t.Fatal("show query")
			}
			return response(200, showData), nil
		case "/shows/1/episodebynumber":
			if r.URL.Query().Get("season") != "1" || r.URL.Query().Get("number") != "1" {
				t.Fatal("episode query")
			}
			return response(200, episodeData), nil
		default:
			t.Fatal("unknown URL")
			return nil, nil
		}
	})
	at, err := c.TV().Refresh(t.Context(), "Under the Dome s01e01")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.Refresh(t.Context(), "tv Under the Dome"); err != nil {
		t.Fatal(err)
	}
	for cmd, want := range map[string]string{"show": "(2013)", "nextair": "2099-01-02 00:00 UTC", "episode": "S01E01 • Pilot"} {
		args := []string{"UNDER the dome"}
		if cmd == "episode" {
			args = append(args, "s01e01")
		}
		got := c.Lookup(cmd, args, at)
		if !strings.Contains(got, want) || strings.Contains(got, "plot") || !strings.Contains(got, "tvmaze.com/shows/1") {
			t.Fatal(cmd, got)
		}
	}
	if got := c.Lookup("show", []string{"Under the Dome"}, at.Add(freshness)); !strings.HasPrefix(got, "Refresh") {
		t.Fatal(got)
	}
	if calls != 2 {
		t.Fatal(calls)
	}
}
func TestMovies(t *testing.T) {
	t.Setenv("RAGEGPT_OMDB_API_KEY", "")
	c := New()
	if _, err := c.Movies().Refresh(t.Context(), "Inception 2010"); err != errKey {
		t.Fatal(err)
	}
	c.key = "secret"
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		if r.URL.Host != "www.omdbapi.com" || r.URL.Scheme != "https" || q.Get("apikey") != "secret" || q.Get("y") != "2010" || q.Get("type") != "movie" || q.Get("t") != "inception" {
			t.Fatal("bad movie request")
		}
		return response(200, movieData), nil
	})
	at, err := c.Movies().Refresh(t.Context(), "Inception 2010")
	if err != nil {
		t.Fatal(err)
	}
	for cmd, want := range map[string]string{"movie": "148 min", "director": "Christopher Nolan", "cast": "Elliot Page"} {
		got := c.Lookup(cmd, []string{"Inception", "2010"}, at)
		if !strings.Contains(got, want) || strings.Contains(got, "Fourth") || strings.Contains(got, "plot") {
			t.Fatal(got)
		}
	}
	if got := c.Lookup("movie", []string{"Inception", "2011"}, at); !strings.HasPrefix(got, "Refresh") {
		t.Fatal(got)
	}
}
func TestProviderFailure(t *testing.T) {
	for _, data := range []string{"", movieData, strings.Repeat(" ", maxBody+1), "redirect", "busy", "transport"} {
		c := New()
		c.key = "secret"
		calls := 0
		c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
			calls++
			switch data {
			case "redirect":
				res := response(302, "")
				res.Header.Set("Location", "https://example.invalid")
				return res, nil
			case "busy":
				return response(429, ""), nil
			case "transport":
				return nil, errors.New(r.URL.String())
			}
			return response(200, data), nil
		})
		if _, err := c.Movies().Refresh(t.Context(), "Inception 2011"); err == nil || strings.Contains(err.Error(), c.key) {
			t.Fatal("unexpected result")
		}
		if len(c.cache) != 0 || calls != 1 {
			t.Fatal("cached error or followed redirect")
		}
		if data == "busy" && time.Until(c.retry["movie"]) < time.Second {
			t.Fatal("retry")
		}
	}
	for _, v := range []string{"", "tv ", "movie https://example.invalid", "tv @you", "tv tit\nle", "bad Foo", "tv " + strings.Repeat("a", 81)} {
		if _, err := parse(v); err == nil && v != "tv tit\nle" {
			t.Fatal(v)
		}
	}
}
func TestPublicTV(t *testing.T) {
	if os.Getenv("RAGEGPT_CHECK_PROVIDERS") != "1" {
		t.Skip("manual public contract")
	}
	c := New()
	at, err := c.TV().Refresh(t.Context(), "Under the Dome S01E01")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Lookup("episode", []string{"Under the Dome", "S01E01"}, at); !strings.Contains(got, "Pilot") {
		t.Fatal("missing pilot")
	}
}
