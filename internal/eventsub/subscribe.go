package eventsub

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/night5037/e/internal/preview"
)

type helixFilter struct {
	Broadcaster string `json:"broadcaster_user_id"`
	User        string `json:"user_id"`
}
type helixTransport struct {
	Method  string `json:"method"`
	Session string `json:"session_id"`
}
type helixRegistration struct {
	Type      string         `json:"type"`
	Version   string         `json:"version"`
	Condition helixFilter    `json:"condition"`
	Transport helixTransport `json:"transport"`
}

func subscribe(ctx context.Context, client *http.Client, clientID, access, sessionID string) (string, error) {
	return subscribeChannel(ctx, client, clientID, access, sessionID, preview.BroadcasterID)
}

func approvedChannel(id string) bool {
	return id == BotID || id == preview.BroadcasterID
}

func subscribeChannel(ctx context.Context, client *http.Client, clientID, access, sessionID, channelID string) (string, error) {
	if !approvedChannel(channelID) {
		return "", ErrRejected
	}
	if strings.TrimSpace(clientID) == "" || strings.TrimSpace(access) == "" {
		return "", ErrAuth
	}
	if client == nil || strings.TrimSpace(sessionID) == "" {
		return "", ErrSubscribe
	}
	want := helixRegistration{"channel.chat.message", "1", helixFilter{channelID, BotID}, helixTransport{"websocket", sessionID}}
	data, err := json.Marshal(want)
	if err != nil {
		return "", ErrSubscribe
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.twitch.tv/helix/eventsub/subscriptions", bytes.NewReader(data))
	if err != nil {
		return "", ErrSubscribe
	}
	req.Header.Set("Client-Id", clientID)
	req.Header.Set("Authorization", "Bearer "+access)
	req.Header.Set("Content-Type", "application/json")
	// Keep the supplied transport and timeout without mutating shared redirect policy.
	local := *client
	local.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := local.Do(req)
	if err != nil {
		return "", ErrSubscribe
	}
	defer resp.Body.Close()
	switch s := resp.StatusCode; {
	case s == 401 || s == 403:
		return "", ErrAuth
	case s == 429:
		return "", ErrSubscribe
	case s >= 400 && s < 500:
		return "", ErrRejected
	case s != http.StatusAccepted:
		return "", ErrSubscribe
	}
	var ack struct {
		Data []struct {
			helixRegistration
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"data"`
	}
	const maxBytes = 64 << 10
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil || len(body) > maxBytes || json.Unmarshal(body, &ack) != nil || len(ack.Data) != 1 {
		return "", ErrSubscribe
	}
	got := ack.Data[0]
	if got.helixRegistration != want || got.Status != "enabled" || got.ID == "" || strings.ContainsAny(got.ID, " \r\n\t") {
		return "", ErrSubscribe
	}
	return got.ID, nil
}
