package ffz

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type transport func(*http.Request) *http.Response

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r), nil }
func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}
}

const globalData = `{"default_sets":[1],"sets":{"1":{"emoticons":[{"id":2,"name":"Sample","urls":{"1":"//cdn.frankerfacez.com/emote/2/1"}},{"id":3,"name":"Hidden","hidden":true}]},"2":{"emoticons":[{"id":4,"name":"private"}]}}}`
const channelData = `{"room":{"id":"yourragegaming","twitch_id":36926489,"set":1},"sets":{"1":{"emoticons":[{"id":7,"name":"MiXeD","animated":{"2":"https://cdn.frankerfacez.com/emote/7/animated/2"}}]}}}`

func TestMissingRoom(t *testing.T) {
	c := New()
	c.http.Transport = transport(func(r *http.Request) *http.Response {
		if r.Method != "GET" || r.Header.Get("Authorization") != "" {
			t.Error("unexpected request")
		}
		switch r.URL.String() {
		case channelURL:
			return response(404, "no room")
		case globalURL:
			return response(200, globalData)
		default:
			t.Error("unknown route")
			return response(400, "")
		}
	})
	if _, err := c.Refresh(t.Context(), "other"); err != ErrInvalid {
		t.Fatal(err)
	}
	at, err := c.Refresh(t.Context(), "yourragegaming")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(c.Lookup("ffz", nil, at), "no channel") || c.Entries(at, false) != nil {
		t.Fatal("missing room treated as empty")
	}
	list := c.Entries(at, true)
	if len(list) != 1 || list[0].Name != "Sample" || list[0].URL != "https://cdn.frankerfacez.com/emote/2/1" {
		t.Fatal(list)
	}
	if c.Entries(at.Add(ttl+time.Second), true) != nil {
		t.Fatal("expired data")
	}
}
func TestPrimarySet(t *testing.T) {
	s, ok := decode([]byte(channelData), false)
	if !ok || len(s.entries) != 1 || s.entries[0].Name != "MiXeD" || !s.entries[0].Animated {
		t.Fatal(s)
	}
	for _, bad := range []string{strings.Replace(channelData, "36926489", "1", 1), strings.Replace(channelData, "cdn.frankerfacez.com", "example.com", 1), globalData, "null"} {
		if _, ok := decode([]byte(bad), false); ok {
			t.Fatal("invalid channel accepted")
		}
	}
}
func TestRateLimit(t *testing.T) {
	c := New()
	c.http.Transport = transport(func(r *http.Request) *http.Response {
		resp := response(429, "private")
		resp.Header.Set("Retry-After", "90")
		return resp
	})
	if _, err := c.Refresh(t.Context(), "global"); err != ErrUnavailable {
		t.Fatal(err)
	}
	if _, err := c.Refresh(t.Context(), ""); err != ErrBusy || time.Until(c.retry) < 80*time.Second {
		t.Fatal("backoff")
	}
}
