package live

import (
	"context"
	"github.com/night5037/e/internal/twitchauth"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/eventsub"
	"github.com/night5037/e/internal/policy"
	"github.com/night5037/e/internal/preview"
	"strconv"
)

func TestPolicyMatrixLocal(t *testing.T) {
	old := http.DefaultTransport
	http.DefaultTransport = mockSend(func(r *http.Request) (*http.Response, error) {
		var body string
		switch r.URL.Host + r.URL.Path {
		case "id.twitch.tv/oauth2/validate":
			body = `{"client_id":"app","user_id":"1621990854","login":"ragegpt","scopes":["user:read:chat","user:write:chat"],"expires_in":7200}`
		case "api.twitch.tv/helix/users":
			if r.Header.Get("Client-Id") != "app" || r.Header.Get("Authorization") != "Bearer test" {
				return offlineTransport{}.RoundTrip(r)
			}
			if r.URL.Query().Get("login") == "guest" {
				body = `{"data":[{"id":"43","login":"guest"}]}`
			} else {
				body = `{"data":[{"id":"36926489","login":"yourragegaming"}]}`
			}
		default:
			return offlineTransport{}.RoundTrip(r)
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	defer func() { http.DefaultTransport = old }()
	synctest.Test(t, func(t *testing.T) {
		c, err := New(preview.BroadcasterID)
		if err != nil {
			t.Fatal(err)
		}
		vault := twitchauth.Vault{Path: t.TempDir() + "/test", Key: make([]byte, 32), Binding: "ragegpt:app:1621990854"}
		if err := vault.Save(twitchauth.Pair{Access: "test", Refresh: "fake"}); err != nil {
			t.Fatal(err)
		}
		auth, err := twitchauth.New("app", senderID, vault.Path, vault.Key)
		if err != nil {
			t.Fatal(err)
		}
		c.auth.Store(auth)
		for _, group := range []string{"profile", "sharing", "stats", "leaderboard", "cookies", "incoming"} {
			req, e := command.Parse(command.Input{UserID: "43", Login: "guest", Text: "-optin " + group})
			if e != nil {
				t.Fatal(e)
			}
			if _, err := c.people.Handle(t.Context(), req); err != nil {
				t.Fatal(err)
			}
		}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var input chan<- command.Input
		var outputs []policy.Reply
		done := make(chan error, 1)
		go func() {
			done <- c.run(ctx, func(ctx context.Context, out chan<- command.Input, s *eventsub.Stats) error {
				s.Generation.Store(1)
				s.Ready.Store(true)
				input = out
				<-ctx.Done()
				return ctx.Err()
			}, func(ctx context.Context, r policy.Reply) (policy.Receipt, error) {
				outputs = append(outputs, r)
				return policy.Receipt{Sent: true}, nil
			})
		}()
		synctest.Wait()
		time.Sleep(33 * time.Second)
		i := 0
		post := func(text string) bool {
			i++
			id := strconv.Itoa(i)
			time.Sleep(60 * time.Second)
			c.cache.latest.Store(&preview.ChannelSnapshot{Fetched: time.Now(), BroadcasterID: preview.BroadcasterID, Title: "Test"})
			input <- command.Input{ID: id, DeliveryID: id, UserID: preview.BroadcasterID, Login: preview.Channel, Text: text, Generation: 1, Received: time.Now()}
			synctest.Wait()
			return len(outputs) > 0 && outputs[len(outputs)-1].MessageID == id
		}
		ex := command.Examples()
		n := 0
		for _, s := range command.Specs() {
			if !allowed(s.Name) {
				continue
			}
			line := ex[s.Number-1]

			if s.Access == "Opt-in" {
				for _, group := range []string{"profile", "sharing", "cookies", "stats", "leaderboard", "ai"} {
					post("-optin " + group)
				}
			}
			if !post(line) {
				t.Errorf("no reply %s", s.Name)
			} else {
				n++
			}
		}
		if n != 195 {
			t.Error(n, c.Status())
		}
		cancel()
		<-done
	})
}
