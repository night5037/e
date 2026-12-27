// Package live connects a single authorized Twitch channel to stateless handlers.
// No simulator profiles, timers or owner commands are available here.
package live

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/eventsub"
	"github.com/night5037/e/internal/policy"
	"github.com/night5037/e/internal/preview"
	"github.com/night5037/e/internal/twitchauth"
	"github.com/night5037/e/internal/utility"
	"github.com/night5037/e/internal/yrg"
)

const Names = "ping commands botstatus calculate convert lore dictionary pit throwback thisday era collabs source timeline loresearch " + PublicNames

var liveHandlers map[string]command.Handler

func init() {
	handlers := make(map[string]command.Handler)
	for _, name := range strings.Fields(Names) {
		handlers[name] = answer
	}
	liveHandlers = handlers
}
func allowed(name string) bool { return liveHandlers[name] != nil }

type publicOnly struct{}

func (publicOnly) Allowed(_ context.Context, a, b, name string, opt bool) (bool, error) {
	return !opt && a == b && allowed(name), nil
}
func answer(ctx context.Context, r command.Request) (string, error) {
	name := r.Command.Name
	if !allowed(name) || r.Command.Access != "Anyone" || r.Command.Mode != "Both" {
		return "", command.ErrDisabled
	}
	if strings.Contains(" "+PublicNames+" ", " "+name+" ") {
		return publicAnswer(ctx, r)
	}
	switch name {
	case "ping":
		return "Pong!", nil
	case "botstatus":
		return "RageGPT is connected to Twitch chat. Try -commands.", nil
	case "commands":
		if len(r.Args) > 0 {
			if s, ok := command.Lookup(strings.TrimPrefix(r.Args[0], "-")); ok && allowed(s.Name) {
				return s.Describe(), nil
			}
		}
		return "Live commands • -" + strings.ReplaceAll(Names, " ", " -"), nil
	case "calculate", "convert":
		return utility.Lookup(name, r.Args), nil
	}
	q := strings.Join(r.Args, " ")
	if name == "thisday" && q == "" {
		q = time.Now().UTC().Format("01-02")
	}
	return yrg.Lookup(name, q), nil
}

type Chat struct {
	channel string
	stats   eventsub.Stats
	worker  *policy.Worker
	readyAt time.Time
	seen    atomic.Uint64
}
type Status struct {
	State                                       string
	Sent, Failed, Dropped, Received, Reconnects uint64
}

func New(channel string) (*Chat, error) {
	if channel != senderID && channel != preview.BroadcasterID {
		return nil, eventsub.ErrRejected
	}
	router, err := command.New(liveHandlers)
	if err != nil {
		return nil, err
	}
	c := &Chat{channel: channel, readyAt: time.Now().Add(31 * time.Second)}
	c.worker, err = policy.New(router, policy.Controls{ChannelID: channel, Preferences: publicOnly{}, Snapshot: func(name, id string) policy.Snapshot {
		return policy.Snapshot{ChannelID: c.channel, Generation: c.stats.Generation.Load(), Connected: c.stats.Ready.Load(), Enabled: allowed(name), Active: !time.Now().Before(c.readyAt), SingleChannel: true}
	}})
	return c, err
}
func (c *Chat) Status() Status {
	state := "Connecting"
	if c.stats.Ready.Load() {
		state = "Ready"
		if time.Now().Before(c.readyAt) {
			state = "Connected · warming up (about 30 seconds)"
		}
	} else if c.stats.Gaps.Load() > 0 {
		state = "Reconnecting"
	}
	return Status{State: state, Received: c.seen.Load(), Sent: c.worker.Sent.Load(), Failed: c.worker.Failed.Load(), Dropped: c.stats.Dropped.Load() + c.worker.Dropped.Load(), Reconnects: c.stats.Gaps.Load()}
}

type listenFunc func(context.Context, chan<- command.Input, *eventsub.Stats) error

func (c *Chat) Run(ctx context.Context, auth *twitchauth.Session) error {
	if auth == nil {
		return eventsub.ErrAuth
	}
	client := &http.Client{}
	var id, access string
	var expires time.Time
	return c.run(ctx, func(ctx context.Context, out chan<- command.Input, stats *eventsub.Stats) error {
		return eventsub.ListenChannel(ctx, auth, c.channel, nil, out, stats)
	}, func(ctx context.Context, r policy.Reply) (policy.Receipt, error) {
		generation := c.stats.Generation.Load()
		if !time.Now().Before(expires) {
			cid, key, ttl, err := auth.ChatCredentials(ctx, senderID)
			if err != nil {
				return policy.Receipt{}, err
			}
			id, access, expires = cid, key, time.Now().Add(min(ttl, time.Minute))
		}
		if generation != c.stats.Generation.Load() || !c.stats.Ready.Load() || ctx.Err() != nil {
			return policy.Receipt{}, context.Canceled
		}
		return send(ctx, client, id, access, c.channel, r)
	})
}

func (c *Chat) run(parent context.Context, listen listenFunc, deliver policy.Sender) error {
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)
	messages := make(chan command.Input, 32)
	work := make(chan command.Input, 32)
	stopped := make(chan struct{})
	go func() { defer close(stopped); cancel(listen(ctx, messages, &c.stats)) }()
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		err := c.worker.Run(ctx, work, func(ctx context.Context, r policy.Reply) (policy.Receipt, error) {
			receipt, err := deliver(ctx, r)
			if errors.Is(err, ErrSendAuth) || errors.Is(err, twitchauth.ErrIdentity) || errors.Is(err, twitchauth.ErrLogin) {
				cancel(ErrSendAuth)
			}
			return receipt, err
		})
		cancel(err)
	}()
	for {
		select {
		case <-ctx.Done():
			<-stopped
			<-finished
			return context.Cause(ctx)
		case msg := <-messages:
			c.seen.Add(1)
			if msg.UserID == senderID || msg.Received.Before(c.readyAt) {
				continue
			}
			select {
			// EventSub already has a bounded, nonblocking queue. Avoid a second drop point.
			case work <- msg:
			case <-ctx.Done():
				continue
			}
		}
	}
}
