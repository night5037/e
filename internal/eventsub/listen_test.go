package eventsub

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/policy"
)

const welcome = `{"metadata":{"message_type":"session_welcome"},"payload":{"session":{"id":"session-1","status":"connected","keepalive_timeout_seconds":10}}}`
const transfer = "wss://eventsub.wss.twitch.tv/ws?ticket=X%2By&n=2"
const reconnect = `{"metadata":{"message_type":"session_reconnect"},"payload":{"session":{"id":"session-1","status":"reconnecting","reconnect_url":"` + transfer + `"}}}`
const revoked = `{"metadata":{"message_type":"revocation"},"payload":{"subscription":{"id":"abc"}}}`

// The client uses real WebSocket frames. Both the endpoint and the Helix
// transport are replaced locally, with no DNS or Twitch credentials involved.
type harness struct {
	ctx     context.Context
	cancel  context.CancelFunc
	sockets chan *websocket.Conn
	targets chan string
	out     chan Message
	subs    atomic.Int32
	stats   Stats
	done    chan error
}

func startLocal(t *testing.T, capacity int) *harness {
	return startLocalFor(t, capacity, 6*time.Second)
}

func startLocalFor(t *testing.T, capacity int, duration time.Duration) *harness {
	ctx, cancel := context.WithTimeout(t.Context(), duration)
	h := &harness{ctx: ctx, cancel: cancel, sockets: make(chan *websocket.Conn, 8), targets: make(chan string, 8), out: make(chan Message, capacity), done: make(chan error, 1)}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		select {
		case h.sockets <- conn:
		case <-ctx.Done():
			return
		}
		_, _, _ = conn.Read(ctx)
	}))
	l := listener{
		stats: &h.stats, out: h.out, filter: newFilter(nil),
		credentials: func(_ context.Context, bot string) (string, string, time.Duration, error) {
			if bot != BotID {
				return "", "", 0, ErrAuth
			}
			return "app", "fake", time.Hour, nil
		},
		dial: func(ctx context.Context, target string) (*websocket.Conn, error) {
			select {
			case h.targets <- target:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
			return dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http"))
		},
		client: &http.Client{Transport: registrationRoundTrip(func(r *http.Request) (*http.Response, error) {
			h.subs.Add(1)
			return registrationResponse(202, registrationAck()), nil
		})},
		retry: func(int) time.Duration { return time.Millisecond },
	}
	go func() { h.done <- l.run(ctx); close(h.done) }()
	t.Cleanup(func() {
		cancel()
		server.Close()
		select {
		case <-h.done:
		case <-time.After(3 * time.Second):
			t.Error("listener did not exit")
		}
	})
	return h
}

func receive[T any](t *testing.T, h *harness, c <-chan T) T {
	t.Helper()
	select {
	case x := <-c:
		return x
	case <-h.ctx.Done():
		t.Fatal("timeout waiting for simulated Twitch")
	}
	panic("unreachable")
}
func (h *harness) connect(t *testing.T, want string) *websocket.Conn {
	t.Helper()
	if got := receive(t, h, h.targets); got != want {
		t.Fatalf("wrong dial target: %s", got)
	}
	return receive(t, h, h.sockets)
}
func (h *harness) send(t *testing.T, c *websocket.Conn, raw string) {
	t.Helper()
	if err := c.Write(h.ctx, websocket.MessageText, []byte(raw)); err != nil {
		t.Fatal(err)
	}
}
func notice(n string) string {
	return strings.NewReplacer(`"sub"`, `"abc"`, `"delivery"`, `"d-`+n+`"`, `"chat"`, `"c-`+n+`"`).Replace(filterFixture(time.Now()))
}

func TestWebSocketLifecycle(t *testing.T) {
	h := startLocal(t, 8)
	first := h.connect(t, endpoint)
	if h.stats.Ready.Load() {
		t.Fatal("ready before welcome")
	}
	h.send(t, first, welcome)
	h.send(t, first, `{"metadata":{"message_type":"session_keepalive"}}`)
	if err := first.Ping(h.ctx); err != nil {
		t.Fatal("missing pong", err)
	}
	h.send(t, first, reconnect)
	second := h.connect(t, transfer)
	// The old socket must still deliver commands before the replacement welcomes us.
	h.send(t, first, notice("1"))
	if got := receive(t, h, h.out); got.ID != "c-1" || !h.stats.Ready.Load() {
		t.Fatal("old socket abandoned early")
	}
	h.send(t, second, welcome)
	h.send(t, second, notice("1"))
	h.send(t, second, notice("2"))
	if got := receive(t, h, h.out); got.ID != "c-2" || h.subs.Load() != 1 || h.stats.Transfers.Load() != 1 {
		t.Fatal("transfer replay or duplicate subscription")
	}
	_ = second.CloseNow()
	third := h.connect(t, endpoint)
	h.send(t, third, welcome)
	h.send(t, third, strings.Replace(notice("2"), "d-2", "new-delivery", 1))
	h.send(t, third, notice("3"))
	if got := receive(t, h, h.out); got.ID != "c-3" || h.subs.Load() != 2 || h.stats.Gaps.Load() != 1 {
		t.Fatal("fresh connection lost replay history")
	}
	h.send(t, third, revoked)
	if err := receive(t, h, h.done); err != ErrRevoked || h.stats.Ready.Load() {
		t.Fatal("revocation ignored", err)
	}
}

func TestSlowConsumerAndCancellation(t *testing.T) {
	h := startLocal(t, 1)
	c := h.connect(t, endpoint)
	h.send(t, c, welcome)
	h.send(t, c, notice("1"))
	h.send(t, c, notice("2"))
	h.send(t, c, revoked)
	if err := receive(t, h, h.done); err != ErrRevoked || h.stats.Dropped.Load() != 1 {
		t.Fatal("full queue stalled reader", err)
	}
	h = startLocal(t, 1)
	c = h.connect(t, endpoint)
	h.send(t, c, welcome)
	h.send(t, c, reconnect)
	h.connect(t, transfer)
	h.cancel()
	select {
	case err := <-h.done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("handoff did not stop")
	}
}

func TestSilentSocket(t *testing.T) {
	if testing.Short() {
		t.Skip("real keepalive deadline")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		_ = c.Write(ctx, websocket.MessageText, []byte(welcome))
		_, _, _ = c.Read(ctx)
	}))
	defer server.Close()
	l := listener{dial: dial}
	s := l.start(ctx, "ws"+strings.TrimPrefix(server.URL, "http"))
	defer s.stop()
	start := time.Now()
	if _, ok := <-s.frames; !ok {
		t.Fatal("no welcome")
	}
	if _, ok := <-s.frames; ok || ctx.Err() != nil || time.Since(start) < 9*time.Second {
		t.Fatal("keepalive deadline not enforced")
	}
}

func TestTransferDestinationsAndRetry(t *testing.T) {
	for _, bad := range []string{"ws://eventsub.wss.twitch.tv", "wss://example.org", "wss://eventsub.wss.twitch.tv.example.org", "wss://user@eventsub.wss.twitch.tv", "wss://eventsub.wss.twitch.tv:9999"} {
		if transferURL(bad) {
			t.Fatal("untrusted transfer accepted")
		}
	}
	for i := range 40 {
		d := backoff(i)
		if d < 500*time.Millisecond || d > 32*time.Second {
			t.Fatal("unbounded retry", d)
		}
	}
}

type testPreferences struct{}

func (testPreferences) Allowed(context.Context, string, string, string, bool) (bool, error) {
	return true, nil
}

func TestNotificationDispatch(t *testing.T) {
	h := startLocal(t, 4)
	c := h.connect(t, endpoint)
	h.send(t, c, welcome)
	raw := strings.Replace(notice("alias"), "~Ping", "~remindme 30m Keep  EmoteCase", 1)
	h.send(t, c, raw)
	h.send(t, c, raw)
	handled := make(chan struct{}, 2)
	router, err := command.New(map[string]command.Handler{
		"remind": func(_ context.Context, req command.Request) (string, error) {
			if req.UserID != "12345" || req.ID != "c-alias" || req.DeliveryID != "d-alias" || len(req.Args) != 2 || req.Args[1] != "Keep  EmoteCase" {
				t.Fatal("lost message fields")
			}
			handled <- struct{}{}
			return "simulated", nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	worker, err := policy.New(router, policy.Controls{Preferences: testPreferences{}, Snapshot: func(name, id string) policy.Snapshot {
		return policy.Snapshot{ChannelID: "36926489", Generation: h.stats.Generation.Load(), Active: true, Enabled: true, Connected: h.stats.Ready.Load(), SingleChannel: true}
	}})
	if err != nil {
		t.Fatal(err)
	}
	finished := make(chan error, 1)
	go func() {
		finished <- worker.Run(h.ctx, h.out, func(context.Context, policy.Reply) (policy.Receipt, error) {
			t.Error("unexpected send during cold start")
			return policy.Receipt{}, nil
		})
	}()
	receive(t, h, handled)
	h.send(t, c, revoked)
	if err := receive(t, h, h.done); err != ErrRevoked {
		t.Fatal(err)
	}
	close(h.out)
	if err := receive(t, h, finished); err != nil || len(handled) != 0 {
		t.Fatal("duplicate or failed dispatch", err)
	}
}

func TestCredentialPanicStopsBeforeDial(t *testing.T) {
	l := listener{stats: &Stats{}, credentials: func(context.Context, string) (string, string, time.Duration, error) {
		panic("private callback details")
	}}
	if err := l.run(t.Context()); err != ErrAuth || l.stats.Ready.Load() {
		t.Fatal("credential failure not contained")
	}
}

func TestSocketPanicBacksOff(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	l := listener{stats: &Stats{}, credentials: func(context.Context, string) (string, string, time.Duration, error) {
		return "mock", "fake", time.Hour, nil
	},
		dial:  func(context.Context, string) (*websocket.Conn, error) { panic("private connection details") },
		retry: func(n int) time.Duration { cancel(); return time.Minute }}
	if err := l.run(ctx); !errors.Is(err, context.Canceled) || l.stats.Gaps.Load() != 1 || l.stats.Ready.Load() {
		t.Fatal("incorrect recovery after transport panic")
	}
}
