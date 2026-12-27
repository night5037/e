package main

import (
	"context"
	"github.com/night5037/e/internal/community"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestPublicIsolation(t *testing.T) {
	for _, ch := range []string{"", "other", "yourragegaming"} {
		t.Setenv("RAGEGPT_CHAT_CHANNEL", ch)
		t.Setenv("RAGEGPT_BOT_CLIENT_ID", strings.Repeat("a", 30))
		t.Setenv("RAGEGPT_BOT_VAULT_KEY", strings.Repeat("b", 64))
		t.Setenv("RAGEGPT_BOT_CONNECT_KEY", strings.Repeat("c", 64))
		ctx, cancel := context.WithCancel(t.Context())
		var wg sync.WaitGroup
		h := website(ctx, community.Config{Origin: "https://site.test"}, t.TempDir(), &wg)
		for _, path := range []string{"/try", "/ready", "/bot/connect", "/api/v1/status", "/bot.vault"} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", "https://site.test"+path, nil))
			enabled := ch == "yourragegaming"
			if path == "/api/v1/status" {
				if w.Code != 200 || strings.Contains(w.Body.String(), "Awaiting authorization") != enabled {
					t.Error(w.Body.String())
				}
			} else if (w.Code == 200) != (enabled && path == "/bot/connect") {
				t.Error(ch, path, w.Code)
			}
		}
		cancel()
		wg.Wait()
	}
}
