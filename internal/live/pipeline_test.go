package live

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/coder/websocket"
	"github.com/night5037/e/internal/twitchauth"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFullPipelineLocal(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	posted := make(chan string, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.CloseNow()
		err = conn.Write(ctx, websocket.MessageText, []byte(`{"metadata":{"message_type":"session_welcome"},"payload":{"session":{"id":"ws1","status":"connected","keepalive_timeout_seconds":60}}}`))
		if err != nil {
			t.Error(err)
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(32 * time.Second):
		}
		msg := fmt.Sprintf(`{"metadata":{"message_id":"frame","message_type":"notification","message_timestamp":"%s","subscription_type":"channel.chat.message","subscription_version":"1"},"payload":{"subscription":{"id":"sub","type":"channel.chat.message","version":"1","status":"enabled","condition":{"broadcaster_user_id":"1621990854","user_id":"1621990854"}},"event":{"message_id":"parent","chatter_user_id":"44","broadcaster_user_id":"1621990854","message":{"text":"?ping"}}}}`, time.Now().UTC().Format(time.RFC3339Nano))
		for range 2 {
			if err := conn.Write(ctx, websocket.MessageText, []byte(msg)); err != nil {
				t.Error(err)
			}
		}
		<-ctx.Done()
	}))
	defer srv.Close()
	defer cancel()
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = mockSend(func(r *http.Request) (*http.Response, error) {
		body := ""
		code := 200
		switch r.URL.Path {
		case "/ws":
			r = r.Clone(ctx)
			r.URL.Scheme = "http"
			r.Host = strings.TrimPrefix(srv.URL, "http://")
			r.URL.Host = r.Host
			return old.RoundTrip(r)
		case "/oauth2/validate":
			body = `{"client_id":"app","user_id":"1621990854","login":"ragegpt","scopes":["user:read:chat","user:write:chat"],"expires_in":7200}`
		case "/helix/channels":
			body = `{"data":[{"broadcaster_id":"36926489","title":"test"}]}`
		case "/helix/streams", "/helix/chat/settings":
			body = `{"data":[]}`
		case "/helix/users":
			body = `{"data":[{"id":"36926489","login":"yourragegaming"}]}`
		case "/helix/eventsub/subscriptions":
			var sub map[string]any
			json.NewDecoder(r.Body).Decode(&sub)
			sub["status"] = "enabled"
			sub["id"] = "sub"
			raw, _ := json.Marshal(sub)
			body = `{"data":[` + string(raw) + `]}`
			code = 202
		case "/helix/chat/messages":
			raw, _ := io.ReadAll(r.Body)
			posted <- string(raw)
			body = confirmed
		default:
			return nil, fmt.Errorf("unknown endpoint")
		}
		return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	vault := twitchauth.Vault{Path: t.TempDir() + "/test", Key: make([]byte, 32), Binding: "ragegpt:app:1621990854"}
	if err := vault.Save(twitchauth.Pair{Access: "test", Refresh: "fake"}); err != nil {
		t.Fatal(err)
	}
	auth, err := twitchauth.New("app", senderID, vault.Path, vault.Key)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := New(senderID)
	done := make(chan error, 1)
	go func() { done <- c.Run(ctx, auth) }()
	select {
	case msg := <-posted:
		t.Log(msg)
		if !strings.Contains(msg, "Pong!") || !strings.Contains(msg, `"reply_parent_message_id":"parent"`) {
			t.Fatal("wrong reply")
		}
	case err := <-done:
		t.Fatal(err, c.Status())
	case <-ctx.Done():
		t.Fatal("timeout", c.Status())
	}
	time.Sleep(500 * time.Millisecond)
	cancel()
	<-done
	if c.Status().Sent != 1 || c.Status().Received != 1 {
		t.Fatal(c.Status())
	}
}
