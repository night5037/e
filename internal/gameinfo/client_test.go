package gameinfo

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type mock func(*http.Request) (*http.Response, error)

func (m mock) RoundTrip(r *http.Request) (*http.Response, error) { return m(r) }
func reply(status int, body string) (*http.Response, error) {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
}

func TestGame(t *testing.T) {
	c := New()
	requests := 0
	c.http.Transport = mock(func(r *http.Request) (*http.Response, error) {
		requests++
		if r.Method != "GET" || r.URL.Host != "store.steampowered.com" || r.Header.Get("Authorization") != "" {
			t.Fatal("unexpected request")
		}
		switch r.URL.Path {
		case "/api/storesearch/":
			if r.URL.Query().Get("term") != "portal" {
				t.Fatal("term")
			}
			return reply(200, `{"items":[{"type":"app","id":620,"name":"Portal 2"},{"type":"app","id":400,"name":"Portal™"}]}`)
		case "/api/appdetails":
			if r.URL.Query().Get("appids") != "400" {
				t.Fatal("matched the wrong app")
			}
			return reply(200, `{"400":{"success":true,"data":{"type":"game","name":"Portal","steam_appid":400,"genres":[{"description":"Action"}],"developers":["Valve","@ignored"],"platforms":{"windows":true,"linux":true},"release_date":{"coming_soon":false,"date":"Oct 10, 2007"}}}}`)
		}
		t.Fatal("unknown route")
		return nil, nil
	})
	at, e := c.Refresh(t.Context(), "Portal")
	if e != nil {
		t.Fatal(e)
	}
	for name, want := range map[string]string{"release": "Oct 10, 2007", "gameinfo": "Action", "developer": "Valve", "platforms": "Windows, Linux"} {
		args := []string{"PORTAL"}
		if name == "release" {
			args = append(args, "PC")
		}
		if got := c.Lookup(name, args, at); !strings.Contains(got, want) || strings.Contains(got, "@") {
			t.Fatal(got)
		}
	}
	if !strings.Contains(c.Lookup("release", []string{"Portal", "ps5"}, at), "unavailable") {
		t.Fatal("console claim")
	}
	if !strings.HasPrefix(c.Lookup("developer", []string{"Portal"}, at.Add(time.Hour)), "Refresh") {
		t.Fatal("stale data")
	}
	if _, err := c.Refresh(t.Context(), "PORTAL"); err != nil || requests != 2 {
		t.Fatal("missing cache")
	}
}

func TestPlayerCountAndPokemon(t *testing.T) {
	c := New()
	c.http.Transport = mock(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != stats+"730" {
			t.Fatal("wrong endpoint")
		}
		return reply(200, `{"response":{"result":1,"player_count":0}}`)
	})
	at, e := c.Refresh(t.Context(), "730")
	if e != nil || !strings.Contains(c.Lookup("steamplayers", []string{"730"}, at), "0 concurrent") {
		t.Fatal("verified zero rejected")
	}
	if !strings.HasPrefix(c.Lookup("steamplayers", []string{"730"}, at.Add(time.Minute)), "Refresh") {
		t.Fatal("stale count")
	}
	c = New()
	c.http.Transport = mock(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != dex+"pikachu/" {
			t.Fatal("wrong dex endpoint")
		}
		return reply(200, `{"name":"pikachu","id":25,"types":[{"slot":1,"type":{"name":"electric"}}]}`)
	})
	at, e = c.Refresh(t.Context(), "pokemon:PIKACHU")
	if e != nil {
		t.Fatal(e)
	}
	for _, key := range []string{"25", "Pikachu"} {
		if !strings.Contains(c.Lookup("pokemon", []string{key}, at), "electric") {
			t.Fatal(key)
		}
	}
	if cached, err := c.Refresh(t.Context(), "pokemon:25"); err != nil || !cached.Equal(at) {
		t.Fatal("not cached")
	}
}

func TestValidation(t *testing.T) {
	for _, key := range []string{"", "0", "-\n\t1", "4294967296", "pokemon:../1", "pokemon:#2", "pokemon:", "pokemon:ab/c"} {
		if _, e := New().Refresh(t.Context(), key); e != invalid {
			t.Fatal(key, e)
		}
	}
	for _, test := range []struct{ key, body string }{
		{"pokemon:25", `{"name":"unknown","id":2,"types":[{"slot":1,"type":{"name":"grass"}}]}`},
		{"730", `{"response":{"result":1}}`},
		{"730", `{"response":{"result":0,"player_count":5}}`},
		{"Portal", `{"items":[{"type":"app","id":620,"name":"Portal 2"}]}`},
		{"Portal", `{"items":[{"type":"app","id":620,"name":"Portal"},{"type":"app","id":400,"name":"Portal"}]}`},
		{"Portal", strings.Repeat("a", maxBytes+1)},
	} {
		c := New()
		c.http.Transport = mock(func(r *http.Request) (*http.Response, error) { return reply(200, test.body) })
		if _, e := c.Refresh(t.Context(), test.key); e != unavailable || len(c.data) != 0 {
			t.Fatal(test.key, e)
		}
	}
	c := New()
	n := 0
	c.http.Transport = mock(func(r *http.Request) (*http.Response, error) { n++; return reply(429, "") })
	for i := 0; i < 2; i++ {
		if _, err := c.Refresh(t.Context(), "730"); err != busy {
			t.Fatal(err)
		}
	}
	if n != 1 {
		t.Fatal("ignored backoff")
	}
}
