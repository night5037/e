package main

import (
	"context"
	"github.com/night5037/e/internal/live"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestChatControls(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const host = "127.0.0.1:37991"
		const origin = "http://" + host
		calls := 0
		p := &chatPanel{host: host, ctx: t.Context(), done: make(chan struct{}), run: func(ctx context.Context, id string, c *live.Chat) error { calls++; <-ctx.Done(); return ctx.Err() }}
		request := func(path, source, body string, status int) string {
			t.Helper()
			r := httptest.NewRequest("POST", origin+path, strings.NewReader(body))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			r.Header.Set("Origin", source)
			w := httptest.NewRecorder()
			p.ServeHTTP(w, r)
			synctest.Wait()
			if w.Code != status || strings.Contains(w.Body.String(), strings.Repeat("a", 30)) {
				t.Fatal(path, w.Code)
			}
			return w.Body.String()
		}
		key := "client=" + strings.Repeat("a", 30)
		for _, bad := range []string{"&channel=ragegpt", "&confirm=yes&channel=yourragegaming", "&confirm=yes&channel=other"} {
			request("/start", origin, key+bad, 400)
		}
		valid := key + "&channel=ragegpt&confirm=yes"
		request("/start", "https://example.org", valid, 403)
		if calls != 0 {
			t.Fatal("unexpected start")
		}
		request("/start", origin, valid, 200)
		request("/start", origin, valid, 409)
		request("/login", origin, key, 409)
		request("/quit", origin, "", 409)
		request("/stop", origin, "", 200)
		if !strings.Contains(request("/status", origin, "", 200), "Stopped") {
			t.Fatal("still active")
		}
		request("/start", origin, key+"&channel=yourragegaming&verify=yourragegaming&confirm=yes", 200)
		p.expire(time.Now().Add(101 * time.Second))
		synctest.Wait()
		if calls != 2 || p.running {
			t.Fatal("lease expiry")
		}
		request("/quit", origin, "", 204)
	})
}
