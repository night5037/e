package live

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/night5037/e/internal/policy"
	"github.com/night5037/e/internal/preview"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

type mockSend func(*http.Request) (*http.Response, error)

func (f mockSend) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

const confirmed = `{"data":[{"message_id":"outbound","is_sent":true,"drop_reason":null}]}`

func TestThreadedSend(t *testing.T) {
	for _, channel := range []string{senderID, preview.BroadcasterID} {
		calls := 0
		client := &http.Client{Transport: mockSend(func(req *http.Request) (*http.Response, error) {
			calls++
			if req.Method != "POST" || req.URL.String() != "https://api.twitch.tv/helix/chat/messages" || req.Header.Get("Authorization") != "Bearer mock" || req.Header.Get("Client-Id") != "client" || req.Header.Get("Content-Type") != "application/json" {
				t.Fatal("bad request")
			}
			var got map[string]string
			if json.NewDecoder(req.Body).Decode(&got) != nil || len(got) != 4 || got["sender_id"] != "1621990854" || got["broadcaster_id"] != channel || got["message"] != "Pong!" || got["reply_parent_message_id"] != "parent" {
				t.Fatal("wrong routing")
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(confirmed))}, nil
		})}
		receipt, err := send(context.Background(), client, "client", "mock", channel, policy.Reply{MessageID: "parent", Text: "Pong!"})
		if err != nil || !receipt.Sent || calls != 1 || !receipt.RetryAt.IsZero() {
			t.Fatal(receipt, err, calls)
		}
	}
}
func TestUnconfirmedSend(t *testing.T) {
	for _, tc := range []struct {
		code int
		body string
		want error
	}{
		{200, `{"data":[{"is_sent":false,"drop_reason":{"message":"sensitive"}}]}`, errUnconfirmed},
		{200, `{"data":[{"is_sent":true}]}`, errUnconfirmed},
		{200, confirmed + strings.Repeat(" ", 65536), errUnconfirmed},
		{200, "sensitive", errUnconfirmed}, {401, "", ErrSendAuth}, {403, "", ErrSendAuth}, {307, "", errUnconfirmed}, {429, "", errLimited}, {503, "", errUnconfirmed}, {0, "", errUnconfirmed},
	} {
		calls := 0
		reset := time.Now().Unix() + 135
		client := &http.Client{Transport: mockSend(func(req *http.Request) (*http.Response, error) {
			calls++
			if tc.code == 0 {
				return nil, errors.New("sensitive")
			}
			h := make(http.Header)
			h.Set("Location", "https://redirect.invalid/")
			h.Set("Ratelimit-Reset", strconv.FormatInt(reset, 10))
			return &http.Response{Header: h, StatusCode: tc.code, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})}
		receipt, err := send(context.Background(), client, "client", "sensitive", senderID, policy.Reply{MessageID: "trigger", Text: "Pong!"})
		if err != tc.want || receipt.Sent || calls != 1 || strings.Contains(err.Error(), "sensitive") {
			t.Fatal(tc.code, err, calls)
		}
		if tc.code == 429 && receipt.RetryAt.Unix() != reset {
			t.Fatal("missing hold")
		}
	}
}
func TestRejectedBeforeSend(t *testing.T) {
	client := &http.Client{Transport: mockSend(func(*http.Request) (*http.Response, error) { t.Fatal("unexpected API request"); return nil, nil })}
	for _, tc := range []struct{ target, parent, text string }{{"1", "id", "Pong!"}, {senderID, "", "Pong!"}, {senderID, "id", "\n"}, {senderID, "id", strings.Repeat("z", 451)}} {
		if _, e := send(context.Background(), client, "client", "mock", tc.target, policy.Reply{MessageID: tc.parent, Text: tc.text}); e == nil {
			t.Fatal(tc)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := send(ctx, client, "client", "mock", senderID, policy.Reply{MessageID: "parent", Text: "Pong!"}); e != context.Canceled {
		t.Fatal(e)
	}
}
