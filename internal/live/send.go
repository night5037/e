package live

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/night5037/e/internal/policy"
	"github.com/night5037/e/internal/preview"
)

var (
	ErrSendAuth    = errors.New("Twitch denied chat authorization")
	errUnconfirmed = errors.New("Twitch did not confirm delivery")
	errLimited     = errors.New("Twitch chat rate limit reached")
)

const senderID = "1621990854"

// send attempts exactly one threaded reply. Never surface API response bodies,
// request details, or transport errors to the operator. The pacer applies
// RetryAt to future messages without resending this one.
func send(ctx context.Context, client *http.Client, clientID, token, broadcaster string, reply policy.Reply) (policy.Receipt, error) {
	var receipt policy.Receipt
	if client == nil || (broadcaster != senderID && broadcaster != preview.BroadcasterID) ||
		strings.TrimSpace(clientID) == "" || strings.TrimSpace(token) == "" ||
		len(reply.MessageID) == 0 || len(reply.MessageID) > 128 ||
		strings.IndexFunc(reply.MessageID, func(r rune) bool { return r < 33 || r > 126 }) >= 0 ||
		strings.TrimSpace(reply.Text) == "" || !utf8.ValidString(reply.Text) || utf8.RuneCountInString(reply.Text) > 450 ||
		strings.IndexFunc(reply.Text, func(r rune) bool { return unicode.IsControl(r) || r == '\u2028' || r == '\u2029' }) >= 0 {
		return receipt, errUnconfirmed
	}
	if ctx.Err() != nil {
		return receipt, ctx.Err()
	}
	body, err := json.Marshal(map[string]string{"broadcaster_id": broadcaster, "sender_id": senderID, "message": reply.Text, "reply_parent_message_id": reply.MessageID})
	if err != nil {
		return receipt, errUnconfirmed
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.twitch.tv/helix/chat/messages", bytes.NewReader(body))
	if err != nil {
		return receipt, errUnconfirmed
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Client-Id", clientID)
	req.Header.Set("Content-Type", "application/json")
	local := *client
	local.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := local.Do(req)
	if err != nil {
		return receipt, errUnconfirmed
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests || resp.Header.Get("Ratelimit-Remaining") == "0" {
		now := time.Now()
		receipt.RetryAt = now.Add(time.Minute)
		if sec, e := strconv.ParseInt(resp.Header.Get("Ratelimit-Reset"), 10, 64); e == nil && sec > now.Unix() {
			receipt.RetryAt = time.Unix(sec, 0)
		}
		if sec, e := strconv.Atoi(resp.Header.Get("Retry-After")); e == nil && sec > 0 && sec <= 86400 {
			if until := now.Add(time.Duration(sec) * time.Second); until.After(receipt.RetryAt) {
				receipt.RetryAt = until
			}
		}
	}
	switch resp.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return receipt, ErrSendAuth
	case http.StatusTooManyRequests:
		return receipt, errLimited
	case http.StatusOK:
	default:
		return receipt, errUnconfirmed
	}
	var ack struct {
		Data []struct {
			ID   string           `json:"message_id"`
			Sent bool             `json:"is_sent"`
			Drop *json.RawMessage `json:"drop_reason"`
		} `json:"data"`
	}
	const limit = 64 << 10
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(b) > limit || json.Unmarshal(b, &ack) != nil || len(ack.Data) != 1 {
		return receipt, errUnconfirmed
	}
	got := ack.Data[0]
	if !got.Sent || strings.TrimSpace(got.ID) == "" || got.Drop != nil {
		return receipt, errUnconfirmed
	}
	receipt.Sent = true
	return receipt, nil
}
