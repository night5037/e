package words

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type transport func(*http.Request) (*http.Response, error)

func (t transport) RoundTrip(r *http.Request) (*http.Response, error) { return t(r) }
func reply(status int, data string) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{"Location": []string{"https://other.invalid/"}}, Body: io.NopCloser(strings.NewReader(data))}
}
func TestReadWord(t *testing.T) {
	c := New()
	calls := 0
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.String() != endpoint+"quick" || r.Method != "GET" || r.Header.Get("Authorization") != "" {
			t.Fatal("unexpected request")
		}
		return reply(200, `[{"word":"other","meanings":[{"synonyms":["bad"]}]},{"word":"quick","license":{"name":"CC BY-SA 3.0"},"sourceUrls":["https://en.wiktionary.org/wiki/quick"],"meanings":[{"synonyms":["fast","Fast","@unsafe","quick"],"definitions":[{"definition":"<unsafe>"},{"definition":"Moving   at high speed.","synonyms":["rapid","swift","brisk"],"antonyms":["slow"]}]}]}]`), nil
	})
	at, err := c.Refresh(t.Context(), "Quick")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Refresh(t.Context(), "QUICK"); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"define": "Moving at high speed.", "synonyms": "fast, rapid, swift", "antonyms": "slow"} {
		got := c.Lookup(name, []string{"quick"}, at)
		if !strings.Contains(got, want+" •") || !strings.Contains(got, "CC BY-SA 3.0") || strings.Contains(got, "bad") {
			t.Fatal(got)
		}
	}
	if _, err := c.Refresh(t.Context(), "other"); err != ErrBusy {
		t.Fatal(err)
	}
	for _, when := range []time.Time{at.Add(-1), at.Add(ttl)} {
		if !strings.Contains(c.Lookup("define", []string{"quick"}, when), "Refresh") {
			t.Fatal("stale")
		}
	}
	if calls != 1 {
		t.Fatal(calls)
	}
}
func TestInvalidInputAndResponse(t *testing.T) {
	c := New()
	for _, v := range []string{"", "@foo", "two words", "a/b", "a?b", "http://x", "1234", strings.Repeat("a", 49)} {
		if _, err := c.Refresh(t.Context(), v); err != ErrInvalid {
			t.Fatal(v)
		}
	}
	for _, tt := range []struct {
		status int
		body   string
		err    error
	}{{404, "", ErrMissing}, {429, "", ErrBusy}, {302, "", ErrUnavailable}, {200, "{", ErrUnavailable}, {200, "[]", ErrMissing}, {200, strings.Repeat(" ", maxResponse+1), ErrUnavailable}} {
		c := New()
		count := 0
		c.http.Transport = transport(func(r *http.Request) (*http.Response, error) { count++; return reply(tt.status, tt.body), nil })
		if _, err := c.Refresh(t.Context(), "orbit"); err != tt.err || count != 1 {
			t.Fatal(tt.status, err)
		}
	}
}
func TestBoundedCache(t *testing.T) {
	c := New()
	for i := 0; i < maxWords; i++ {
		c.entries[fmt.Sprint(i)] = entry{at: time.Now().Add(time.Duration(i-maxWords) * time.Minute)}
	}
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		return reply(200, `[{"word":"orbit","meanings":[{"definitions":[{"definition":"A closed path."}]}]}]`), nil
	})
	at, err := c.Refresh(t.Context(), "orbit")
	if err != nil {
		t.Fatal(err)
	}
	if _, found := c.entries["0"]; found || len(c.entries) != maxWords {
		t.Fatal("eviction")
	}
	if !strings.Contains(c.Lookup("antonyms", []string{"orbit"}, at), "No antonyms") {
		t.Fatal("missing antonyms")
	}
}
