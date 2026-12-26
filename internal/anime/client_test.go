package anime

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type transport func(*http.Request) (*http.Response, error)

func (t transport) RoundTrip(r *http.Request) (*http.Response, error) { return t(r) }
func response(code int, body string) (*http.Response, error) {
	return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
}

const fixture = `{"data":{"Page":{"media":[{"id":1,"isAdult":false,"type":"ANIME","title":{"english":"Cowboy Bebop"},"genres":["Adventure"],"format":"TV","episodes":26,"startDate":{"year":1998},"studios":{"nodes":[{"name":"Sunrise"},{"name":"@unsafe"}]}}]}}}`

func TestAnime(t *testing.T) {
	c := New()
	requests := 0
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		requests++
		if r.Method != "POST" || r.URL.String() != endpoint || r.Header.Get("Authorization") != "" {
			t.Fatal("unexpected request")
		}
		var body struct {
			Query     string
			Variables map[string]string
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || body.Query != query || body.Variables["kind"] != "ANIME" || body.Variables["name"] != "cowboy bebop" || !strings.Contains(body.Query, "isAdult:false") {
			t.Fatal("invalid query")
		}
		return response(200, fixture)
	})
	at, e := c.Refresh(t.Context(), "anime:Cowboy Bebop")
	if e != nil {
		t.Fatal(e)
	}
	for name, want := range map[string]string{"anime": "TV • 1998 • 26 episodes", "studio": "Sunrise", "manga": "Refresh manga:title", "airing": "No upcoming"} {
		got := c.Lookup(name, []string{"cowboy bebop"}, at)
		if !strings.Contains(got, want) || strings.Contains(got, "@") {
			t.Fatal(got)
		}
	}
	if _, err := c.Refresh(t.Context(), "Cowboy Bebop"); err != nil || requests != 1 {
		t.Fatal("missing cache")
	}
	if !strings.HasPrefix(c.Lookup("anime", []string{"Cowboy Bebop"}, at.Add(ttl)), "Refresh") {
		t.Fatal("stale entry")
	}
}

func TestManga(t *testing.T) {
	c := New()
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		return response(200, `{"data":{"Page":{"media":[{"id":2,"isAdult":false,"genres":["Mystery"],"title":{"romaji":"Death Note"},"type":"MANGA","format":"MANGA","status":"FINISHED","volumes":12}]}}}`)
	})
	at, e := c.Refresh(t.Context(), "manga:Death Note")
	if e != nil || !strings.Contains(c.Lookup("manga", []string{"Death Note"}, at), "finished • 12 volumes") {
		t.Fatal("manga lookup")
	}
	if !strings.HasPrefix(c.Lookup("anime", []string{"Death Note"}, at), "Refresh") {
		t.Fatal("crossed kinds")
	}
}

func TestAiring(t *testing.T) {
	c := New()
	when := time.Now().UTC().Add(3 * time.Minute).Truncate(time.Second)
	body := strings.Replace(fixture, `"episodes":26`, fmt.Sprintf(`"nextAiringEpisode":{"episode":3,"airingAt":%d}`, when.Unix()), 1)
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) { return response(200, body) })
	at, e := c.Refresh(t.Context(), "Cowboy Bebop")
	if e != nil {
		t.Fatal(e)
	}
	if got := c.Lookup("airing", []string{"Cowboy Bebop"}, at); !strings.Contains(got, when.Format("2006-01-02 15:04")+" UTC") {
		t.Fatal(got)
	}
	if got := c.Lookup("airing", []string{"Cowboy Bebop"}, when); !strings.Contains(got, "No upcoming") {
		t.Fatal(got)
	}
}
func TestInvalid(t *testing.T) {
	for _, body := range []string{
		strings.Replace(fixture, "false", "true", 1), strings.Replace(fixture, "false", "null", 1),
		strings.Replace(fixture, "Adventure", "Ecchi", 1), strings.Replace(fixture, "Bebop", "Movie", 1),
		strings.Replace(fixture, `"data":`, `"errors":[{}],"data":`, 1),
		strings.Repeat("x", limit+1), `{}`,
	} {
		c := New()
		c.http.Transport = transport(func(r *http.Request) (*http.Response, error) { return response(200, body) })
		if _, err := c.Refresh(t.Context(), "Cowboy Bebop"); err != unavailable || len(c.cache) > 0 {
			t.Fatal("unverified result", err)
		}
	}
	c := New()
	requests := 0
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) { requests++; return response(429, "") })
	if _, e := c.Refresh(t.Context(), "manga:"); e != invalid {
		t.Fatal("empty title")
	}
	for i := 0; i < 2; i++ {
		if _, e := c.Refresh(t.Context(), "test"); e != busy {
			t.Fatal("rate limit")
		}
	}
	if requests != 1 {
		t.Fatal("requests", requests)
	}
}
func TestSeriesAndOneShot(t *testing.T) {
	series := `{"id":1,"isAdult":false,"genres":[],"title":{"english":"Example"},"type":"MANGA","format":"MANGA","volumes":12}`
	short := strings.Replace(strings.Replace(series, `"format":"MANGA"`, `"format":"ONE_SHOT"`, 1), `"volumes":12`, `"volumes":1`, 1)
	for _, data := range []string{series + "," + short, short + "," + series, series + "," + series} {
		c := New()
		c.http.Transport = transport(func(*http.Request) (*http.Response, error) {
			return response(200, `{"data":{"Page":{"media":[`+data+`]}}}`)
		})
		at, e := c.Refresh(t.Context(), "manga:Example")
		if data == series+","+series {
			if e == nil {
				t.Fatal("ambiguous selection")
			}
			continue
		}
		if e != nil || !strings.Contains(c.Lookup("manga", []string{"Example"}, at), "12 volumes") {
			t.Fatal("wrong edition", e)
		}
	}
}
