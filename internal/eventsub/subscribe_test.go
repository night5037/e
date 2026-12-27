package eventsub

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/night5037/e/internal/preview"
)

type registrationRoundTrip func(*http.Request) (*http.Response, error)

func (f registrationRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func registrationResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}
func registrationAck() string {
	return fmt.Sprintf(`{"data":[{"id":"abc","status":"enabled","type":"channel.chat.message","version":"1","condition":{"broadcaster_user_id":%q,"user_id":%q},"transport":{"method":"websocket","session_id":"session-1","connected_at":"some-time"}}],"total":1}`, preview.BroadcasterID, BotID)
}

func TestHelixRegistration(t *testing.T) {
	client := &http.Client{Transport: registrationRoundTrip(func(r *http.Request) (*http.Response, error) {
		if r.Method != "POST" || r.URL.String() != "https://api.twitch.tv/helix/eventsub/subscriptions" || r.Header.Get("Authorization") != "Bearer secret" || r.Header.Get("Client-ID") != "app" || r.Header.Get("Content-Type") != "application/json" {
			t.Fatal("bad subscription request")
		}
		var wire struct {
			Type      string
			Version   string
			Condition map[string]string
			Transport map[string]string
		}
		if json.NewDecoder(r.Body).Decode(&wire) != nil || wire.Type != "channel.chat.message" || wire.Version != "1" || wire.Condition["broadcaster_user_id"] != preview.BroadcasterID || wire.Condition["user_id"] != BotID || wire.Transport["session_id"] != "session-1" || wire.Transport["method"] != "websocket" {
			t.Fatal("bad subscription payload")
		}
		return registrationResponse(202, registrationAck()), nil
	})}
	id, err := subscribe(context.Background(), client, "app", "secret", "session-1")
	if id != "abc" || err != nil || client.CheckRedirect != nil {
		t.Fatal("registration failed or modified caller client")
	}
}
func TestHelixRegistrationRejectsBadAck(t *testing.T) {
	valid := registrationAck()
	invalid := []string{"", "{}", valid + "junk", strings.Repeat(" ", 65537) + valid}
	for _, old := range []string{"abc", "enabled", "channel.chat.message", `"1"`, preview.BroadcasterID, BotID, "websocket", "session-1"} {
		invalid = append(invalid, strings.Replace(valid, old, "", 1))
	}
	for i, body := range invalid {
		client := &http.Client{Transport: registrationRoundTrip(func(*http.Request) (*http.Response, error) { return registrationResponse(202, body), nil })}
		id, err := subscribe(context.Background(), client, "app", "secret", "session-1")
		if id != "" || err != ErrSubscribe {
			t.Errorf("accepted malformed acknowledgement %d", i)
		}
	}
}
func TestHelixRegistrationFailures(t *testing.T) {
	for s, want := range map[int]error{0: ErrSubscribe, 200: ErrSubscribe, 307: ErrSubscribe, 400: ErrRejected, 401: ErrAuth, 403: ErrAuth, 409: ErrRejected, 429: ErrSubscribe, 500: ErrSubscribe} {
		calls := 0
		client := &http.Client{Transport: registrationRoundTrip(func(*http.Request) (*http.Response, error) {
			calls++
			if calls > 1 {
				t.Fatal("followed redirect")
			}
			if s == 0 {
				return nil, errors.New("secret")
			}
			resp := registrationResponse(s, "secret")
			resp.Header.Set("Location", "https://api.twitch.tv/other")
			return resp, nil
		})}
		id, err := subscribe(context.Background(), client, "app", "secret", "session-1")
		if id != "" || err != want || calls != 1 {
			t.Errorf("wrong error handling for %d", s)
		}
	}
}

func TestOwnChannelRegistration(t *testing.T) {
	ack := strings.ReplaceAll(registrationAck(), preview.BroadcasterID, BotID)
	client := &http.Client{Transport: registrationRoundTrip(func(r *http.Request) (*http.Response, error) {
		var reg helixRegistration
		if json.NewDecoder(r.Body).Decode(&reg) != nil || reg.Condition != (helixFilter{BotID, BotID}) {
			t.Fatal("wrong listener account or channel")
		}
		return registrationResponse(http.StatusAccepted, ack), nil
	})}
	id, err := subscribeChannel(t.Context(), client, "app", "token", "session-1", BotID)
	if err != nil || id != "abc" {
		t.Fatal("own channel registration failed")
	}
	ack = registrationAck()
	if _, err := subscribeChannel(t.Context(), client, "app", "token", "session-1", BotID); err != ErrSubscribe {
		t.Fatal("cross-channel registration accepted")
	}
	for _, bad := range []string{"", "123", " " + BotID} {
		if _, err := subscribeChannel(t.Context(), client, "app", "token", "session-1", bad); err != ErrRejected {
			t.Fatal("unapproved channel")
		}
	}
}
