package eventsub

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"net/http"
	"net/url"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/night5037/e/internal/diagnostics"
	"github.com/night5037/e/internal/preview"
	"github.com/night5037/e/internal/twitchauth"
)

const endpoint = "wss://eventsub.wss.twitch.tv/ws"

// Stats contains no user IDs, message bodies or reconnect URLs.
type Stats struct {
	Ready                    atomic.Bool
	Generation               atomic.Uint64
	Gaps, Transfers, Dropped atomic.Uint64
}

type listener struct {
	stats       *Stats
	filter      *filter
	out         chan<- Message
	credentials func(context.Context, string) (string, string, time.Duration, error)
	dial        func(context.Context, string) (*websocket.Conn, error)
	client      *http.Client
	retry       func(int) time.Duration
}

func dial(ctx context.Context, target string) (*websocket.Conn, error) {
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	c, _, err := websocket.Dial(ctx, target, &websocket.DialOptions{HTTPClient: client})
	return c, err
}

func backoff(n int) time.Duration {
	cap := time.Second << min(n, 5)
	return cap/2 + time.Duration(rand.Int64N(int64(cap/2)))
}

// Listen is opt-in. The caller owns the bounded queue and closes it only
// after Listen returns. A slow consumer never stalls WebSocket keepalives.
func Listen(ctx context.Context, auth *twitchauth.Session, ignored []string, out chan<- Message, stats *Stats) error {
	return ListenChannel(ctx, auth, preview.BroadcasterID, ignored, out, stats)
}

// ListenChannel pins registration, filtering and every reconnect to one approved
// channel. Use BotID for testing with a second account in RageGPT's own chat.
func ListenChannel(ctx context.Context, auth *twitchauth.Session, channelID string, ignored []string, out chan<- Message, stats *Stats) error {
	return ListenObserved(ctx, auth, channelID, ignored, out, stats, nil)
}
func ListenObserved(ctx context.Context, auth *twitchauth.Session, channelID string, ignored []string, out chan<- Message, stats *Stats, ordinary func(string, time.Time), observer ...func(string, string, string, time.Time) bool) error {
	if !approvedChannel(channelID) {
		return ErrRejected
	}
	if auth == nil || stats == nil || cap(out) == 0 {
		return errors.New("missing EventSub session, stats or buffered queue")
	}
	l := listener{stats, newFilter(ignored), out, auth.ChatCredentials, dial, &http.Client{}, backoff}
	l.filter.channelID = channelID
	l.filter.ordinary = ordinary
	if len(observer) > 0 {
		l.filter.observe = observer[0]
	}
	return l.run(ctx)
}

// Credential callbacks run both at startup and during the connection.
func (l *listener) verified(ctx context.Context) (client, token string, ttl time.Duration, err error) {
	defer func() {
		if recover() != nil {
			diagnostics.Record(diagnostics.StreamPanic)
			client, token, ttl, err = "", "", 0, ErrAuth
		}
	}()
	return l.credentials(ctx, BotID)
}

func (l *listener) run(ctx context.Context) error {
	defer l.stats.Ready.Store(false)
	failures := 0
	for ctx.Err() == nil {
		client, token, ttl, err := l.verified(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if !errors.Is(err, twitchauth.ErrService) {
				diagnostics.Record(diagnostics.AuthRejected)
				return ErrAuth
			}
		} else {
			started := time.Now()
			err = l.session(ctx, client, token, ttl)
			l.stats.Ready.Store(false)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err == ErrAuth || err == ErrRevoked || err == ErrRejected {
				diagnostics.Record(diagnostics.StreamStopped)
				return err
			}
			if time.Since(started) >= time.Minute {
				failures = 0
			}
		}
		diagnostics.Record(diagnostics.StreamLost)
		l.stats.Gaps.Add(1)
		timer := time.NewTimer(l.retry(failures))
		failures++
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return ctx.Err()
}

type envelope struct {
	Meta struct {
		Kind string `json:"message_type"`
	} `json:"metadata"`
	Payload struct {
		Session struct {
			ID, Status string
			Keepalive  int    `json:"keepalive_timeout_seconds"`
			URL        string `json:"reconnect_url"`
		}
		Subscription struct{ ID string }
	}
}
type frame struct {
	raw  []byte
	data envelope
}
type stream struct {
	frames chan frame
	cancel context.CancelFunc
	done   chan struct{}
}

func (s *stream) stop() {
	if s == nil {
		return
	}
	s.cancel()
	<-s.done
}

func (l *listener) start(parent context.Context, target string) *stream {
	ctx, cancel := context.WithCancel(parent)
	s := &stream{make(chan frame), cancel, make(chan struct{})}
	go func() {
		defer close(s.done)
		defer close(s.frames)
		defer func() {
			if recover() != nil {
				diagnostics.Record(diagnostics.StreamPanic)
			}
		}()
		connect, stop := context.WithTimeout(ctx, 10*time.Second)
		conn, err := l.dial(connect, target)
		stop()
		if err != nil {
			return
		}
		defer conn.CloseNow()
		conn.SetReadLimit(64 << 10)
		deadline := time.Now().Add(10 * time.Second)
		var timeout time.Duration
		for {
			read, end := context.WithDeadline(ctx, deadline)
			kind, raw, err := conn.Read(read)
			end()
			if err != nil || kind != websocket.MessageText {
				return
			}
			f := frame{raw: raw}
			if json.Unmarshal(raw, &f.data) != nil {
				return
			}
			sess := f.data.Payload.Session
			if timeout == 0 {
				if f.data.Meta.Kind != "session_welcome" || sess.Status != "connected" || sess.ID == "" || sess.Keepalive < 10 || sess.Keepalive > 600 {
					return
				}
				timeout = time.Duration(sess.Keepalive)*time.Second + 2*time.Second // Allow for network jitter between keepalives.
				deadline = time.Now().Add(timeout)
			} else {
				switch f.data.Meta.Kind {
				case "session_keepalive", "notification":
					deadline = time.Now().Add(timeout)
				case "session_reconnect":
					deadline = time.Now().Add(30 * time.Second)
				case "session_welcome":
					return
				}
			}
			select {
			case s.frames <- f:
			case <-ctx.Done():
				return
			}
		}
	}()
	return s
}

func transferURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "wss" && u.Host == "eventsub.wss.twitch.tv" && u.User == nil && u.Fragment == ""
}

func (l *listener) session(parent context.Context, client, token string, ttl time.Duration) (err error) {
	defer func() {
		if recover() != nil {
			diagnostics.Record(diagnostics.StreamPanic)
			err = ErrRejected
		}
	}()
	ctx, cancel := context.WithCancel(parent)
	active := l.start(ctx, endpoint)
	var pending *stream
	defer func() { cancel(); active.stop(); pending.stop() }()
	var id, sub string
	validate := time.NewTimer(ttl)
	defer validate.Stop()
	type check struct {
		ttl time.Duration
		err error
	}
	checked := make(chan check, 1)
	for {
		var next <-chan frame
		if pending != nil {
			next = pending.frames
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-validate.C:
			go func() {
				_, _, d, err := l.verified(ctx)
				checked <- check{d, err}
			}()
		case result := <-checked:
			if result.err != nil {
				if errors.Is(result.err, twitchauth.ErrService) {
					return errLost
				}
				return ErrAuth
			}
			validate.Reset(result.ttl)
		case welcome, ok := <-next:
			if !ok {
				return errLost
			}
			// A migrated session inherits its subscription. Never POST it twice.
			active.stop()
			active, pending = pending, nil
			id = welcome.data.Payload.Session.ID
			diagnostics.Record(diagnostics.StreamTransfer)
			l.stats.Transfers.Add(1)
		case f, ok := <-active.frames:
			if !ok {
				return errLost
			}
			sess := f.data.Payload.Session
			switch f.data.Meta.Kind {
			case "session_welcome":
				id = sess.ID
				limit, stop := context.WithTimeout(ctx, 9*time.Second)
				var err error
				sub, err = subscribeChannel(limit, l.client, client, token, id, l.filter.channelID)
				stop()
				if err != nil {
					return err
				}
				l.stats.Generation.Add(1)
				l.stats.Ready.Store(true)
				diagnostics.Record(diagnostics.StreamReady)
			case "session_reconnect":
				if pending != nil {
					continue
				}
				if sess.ID != id || sess.Status != "reconnecting" || !transferURL(sess.URL) {
					return errLost
				}
				pending = l.start(ctx, sess.URL)
			case "revocation":
				if f.data.Payload.Subscription.ID == sub {
					return ErrRevoked
				}
			case "notification":
				msg, accept := l.filter.accept(f.raw, sub, time.Now())
				if accept {
					msg.Generation = l.stats.Generation.Load()
					select {
					case l.out <- msg:
					default:
						l.stats.Dropped.Add(1)
						diagnostics.Record(diagnostics.QueueFull)
					}
				}
			}
		}
	}
}
