package bttv

import (
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type transport func(*http.Request) *http.Response

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r), nil }
func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}
}

func TestRefreshAndLookup(t *testing.T) {
	c := New()
	var calls atomic.Int32
	c.http.Transport = transport(func(r *http.Request) *http.Response {
		calls.Add(1)
		if r.Method != "GET" || r.Header.Get("Authorization") != "" {
			t.Error("unexpected request")
		}
		switch r.URL.String() {
		case channelURL:
			return response(200, `{"channelEmotes":[{"id":"54fa8f1401e468494b85b537","code":"First"}],"sharedEmotes":[{"id":"55b6f480e66682f576dd94f5","code":"Clap","animated":true}]}`)
		case globalURL:
			return response(200, `[{"id":"54fa8f1401e468494b85b537","code":":tf:"}]`)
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
	if _, err = c.Refresh(t.Context(), ""); err != nil || calls.Load() != 2 {
		t.Fatal("cache", err)
	}
	if got := c.Lookup("bttv", nil, at); !strings.Contains(got, "1 channel • 1 shared") {
		t.Fatal(got)
	}
	list := c.Entries(at, false)
	if len(list) != 2 || list[1].Name != "Clap" || !list[1].Animated || !strings.HasSuffix(list[1].URL, "/3x.webp") {
		t.Fatal(list)
	}
	list[0].Name = "changed"
	if c.Entries(at, false)[0].Name != "First" || c.Entries(at, true)[0].Name != ":tf:" {
		t.Fatal("cache mutated")
	}
	if c.Entries(at.Add(ttl+time.Second), false) != nil {
		t.Fatal("expired data")
	}
}

func TestFailureHandling(t *testing.T) {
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
	for _, body := range []string{`null`, `{}`, `{"channelEmotes":[]}`, `{"channelEmotes":[{"id":"../bad","code":"bad"}],"sharedEmotes":[]}`} {
		if _, ok := decode([]byte(body), false); ok {
			t.Fatal("invalid metadata accepted")
		}
	}
}
