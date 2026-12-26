package lastfm

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func fixture(body string) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
}
func TestLink(t *testing.T) {
	c := New()
	c.key = "test"
	c.secret = "private"
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		if q.Get("api_sig") == "" || strings.Contains(r.URL.String(), c.secret) {
			t.Fatal("signature")
		}
		if q.Get("method") == "auth.getToken" {
			return fixture(`{"token":"temporary"}`)
		}
		if q.Get("token") != "temporary" {
			t.Fatal("token")
		}
		return fixture(`{"session":{"name":"Example","key":"discard-me"}}`)
	})
	start, link := c.Action(t.Context(), "you", "start", "")
	if !strings.HasPrefix(link, "https://www.last.fm/api/auth/") || strings.Contains(start, "temporary") {
		t.Fatal("start")
	}
	if got, _ := c.Action(t.Context(), "guest", "confirm", ""); !strings.Contains(got, "again") {
		t.Fatal(got)
	}
	if got, _ := c.Action(t.Context(), "you", "confirm", ""); !strings.Contains(got, "Linked Example") || strings.Contains(got, "discard") {
		t.Fatal(got)
	}
	c.Lookup("you", "unlinklastfm", nil, time.Now())
	if c.users["you"] != nil {
		t.Fatal("still linked")
	}
}
