package main

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSetup(t *testing.T) {
	const host = "127.0.0.1:37991"
	const origin = "http://" + host
	id := strings.Repeat("a", 30)
	for _, failure := range []error{nil, errors.New("account mismatch")} {
		calls := 0
		done := make(chan struct{})
		handler := setup(host, func(client string) error {
			calls++
			if client != id {
				t.Fatal("wrong ID")
			}
			return failure
		}, done)
		request := func(method, path, source, client string, code int) string {
			t.Helper()
			r := httptest.NewRequest(method, origin+path, strings.NewReader("client="+client))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			r.Header.Set("Origin", source)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != code {
				t.Fatalf("status %d, expected %d", w.Code, code)
			}
			return w.Body.String()
		}
		if !strings.Contains(request("GET", "/", "", "", 200), "Continue to Twitch") {
			t.Fatal("missing form")
		}
		request("POST", "/login", "https://example.com", id, 404)
		request("POST", "/login", origin, "bad", 400)
		if calls != 0 {
			t.Fatal("premature login")
		}
		body := request("POST", "/login", origin, id, 200)
		if strings.Contains(body, "RageGPT verified") != (failure == nil) || strings.Contains(body, id) {
			t.Fatal("unexpected sign-in result")
		}
		select {
		case <-done:
		default:
			t.Fatal("server did not finish")
		}
		request("POST", "/login", origin, id, 409)
		if calls != 1 {
			t.Fatal("duplicate attempt")
		}
	}
}
