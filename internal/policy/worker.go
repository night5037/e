// Package policy gates chat work and serializes replies. No Twitch sender is
// installed here. The preview is a separate, local-only command consumer.
package policy

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/diagnostics"
	"github.com/night5037/e/internal/preview"
)

const lifetime = 15 * time.Second

var numericID = regexp.MustCompile(`^[1-9][0-9]{0,24}$`)

// Snapshot is supplied by trusted application state, never command arguments.
// Unknown routing, missing switches and unconfirmed connectivity fail closed.
type Snapshot struct {
	ChannelID                                                  string
	Generation                                                 uint64
	Connected, Active, Enabled, Paused, SingleChannel, Deleted bool
	Mode                                                       string
	Slow                                                       time.Duration
}

type Preferences interface {
	Allowed(ctx context.Context, sender, recipient, feature string, optIn bool) (bool, error)
}
type Controls struct {
	NextDue func(time.Time) (string, string)
	// ChannelID is pinned by the local operator. Empty preserves the original YRG default.
	ChannelID    string
	OwnerID      string
	Preferences  Preferences
	Snapshot     func(commandName, messageID string) Snapshot
	ResolveLogin func(context.Context, string) (string, error)
}

type Reply struct{ MessageID, Text string }
type Receipt struct {
	Sent    bool
	RetryAt time.Time
}
type Sender func(context.Context, Reply) (Receipt, error)

type Worker struct {
	router                command.Router
	controls              Controls
	limits                cooldowns
	running               atomic.Bool
	Sent, Dropped, Failed atomic.Uint64
}

func New(r command.Router, c Controls) (*Worker, error) {
	if c.ChannelID == "" {
		c.ChannelID = preview.BroadcasterID
	}
	if c.ChannelID != preview.BroadcasterID && c.ChannelID != "1621990854" {
		return nil, errors.New("unsupported channel")
	}
	if c.Snapshot == nil || c.Preferences == nil || c.OwnerID != "" && !numericID.MatchString(c.OwnerID) {
		return nil, errors.New("invalid chat controls")
	}
	return &Worker{router: r, controls: c}, nil
}

// A pending item carries only routing metadata, never the raw input or args.
type ticket struct {
	id, actor, subject string
	spec               command.Spec
	generation         uint64
	expires            time.Time
}

type pending struct {
	ticket
	text string
}

func (w *Worker) state(t ticket) (Snapshot, bool) {
	s := w.controls.Snapshot(t.spec.Name, t.id)
	if !s.Active || !s.Enabled || s.Paused || s.Deleted || !s.Connected || !s.SingleChannel || s.ChannelID != w.controls.ChannelID || s.Slow < 0 || s.Generation == 0 || s.Generation != t.generation || !time.Now().Before(t.expires) {
		return s, false
	}
	if t.spec.Mode != "Both" && (t.spec.Mode != "Offline" && t.spec.Mode != "Live" || string(t.spec.Mode) != s.Mode) {
		return s, false
	}
	switch t.spec.Access {
	case "Owner":
		return s, w.controls.OwnerID != "" && w.controls.OwnerID == t.actor
	case "Self":
		return s, t.actor == t.subject
	case "Anyone", "Opt-in":
		return s, true
	default:
		return s, false
	}
}

// The catalog places a target in the first or final argument. Never scan
// arbitrary note text for mentions or treat a typed login as an identity.
func target(r command.Request) string {
	if len(r.Args) == 0 {
		return ""
	}
	p := r.Command.Pattern
	var v string
	if strings.HasPrefix(p, "<@user>") || strings.HasPrefix(p, "[@user]") {
		v = r.Args[0]
	} else if strings.HasSuffix(p, " [@user]") {
		v = r.Args[len(r.Args)-1]
	}
	if !strings.HasPrefix(v, "@") {
		return ""
	}
	return strings.ToLower(v[1:])
}

func (w *Worker) permitted(ctx context.Context, t ticket) bool {
	if _, ok := w.state(t); !ok || ctx.Err() != nil {
		return false
	}
	// Privacy controls remain available to the actor to undo an opt-out.
	switch t.spec.Name {
	case "block", "unblock", "optin", "optout":
		return t.subject == t.actor
	}
	allowed, err := w.controls.Preferences.Allowed(ctx, t.actor, t.subject, t.spec.Name, t.spec.Access == "Opt-in")
	if err != nil && ctx.Err() == nil {
		diagnostics.Record(diagnostics.PreferenceFailed)
	}
	return err == nil && allowed && ctx.Err() == nil
}

func (w *Worker) prepare(parent context.Context, in command.Input) (pending, bool) {
	// Recovery returns a zero pending item and false. Never inspect panic data.
	defer func() {
		if recover() != nil {
			diagnostics.Record(diagnostics.CommandPanic)
		}
	}()
	if in.ID == "" || in.DeliveryID == "" || !numericID.MatchString(in.UserID) || in.Received.IsZero() || in.Received.After(time.Now()) {
		return pending{}, false
	}
	r, h, err := w.router.Resolve(in)
	if err != nil {
		return pending{}, false
	}
	t := ticket{in.ID, in.UserID, in.UserID, r.Command, in.Generation, in.Received.Add(lifetime)}
	if _, ok := w.state(t); !ok {
		return pending{}, false
	}
	ctx, cancel := context.WithDeadline(parent, t.expires)
	defer cancel()
	if login := target(r); login != "" {
		if w.controls.ResolveLogin == nil {
			return pending{}, false
		}
		id, err := w.controls.ResolveLogin(ctx, login)
		if err != nil || !numericID.MatchString(id) {
			return pending{}, false
		}
		if t.spec.Name == "block" || t.spec.Name == "unblock" {
			if id == t.actor {
				return pending{}, false
			}
			r.PeerID = id
		} else {
			t.subject = id
		}
	}
	r.SubjectID = t.subject
	if !w.permitted(ctx, t) {
		return pending{}, false
	}
	if _, ok := w.state(t); !ok || !w.limits.allow(time.Now(), t.actor, t.spec) {
		return pending{}, false
	}
	text, err := h(ctx, r)
	if ctx.Err() != nil {
		return pending{}, false
	}
	if err != nil {
		if !errors.Is(err, command.ErrDisabled) && !errors.Is(err, command.ErrUsage) && !errors.Is(err, command.ErrUnknown) && !errors.Is(err, command.ErrPlanned) {
			diagnostics.Record(diagnostics.CommandFailed)
		}
		return pending{}, false
	}
	if !validReply(text) {
		return pending{}, false
	}
	return pending{t, text}, true
}

func validReply(text string) bool {
	return strings.TrimSpace(text) != "" && utf8.ValidString(text) && utf8.RuneCountInString(text) <= 450 && strings.IndexFunc(text, func(r rune) bool { return unicode.IsControl(r) || r == '\u2028' || r == '\u2029' }) < 0
}

// Run owns one bounded output queue. Closing input or cancelling discards
// pending replies. All handlers, lookups and senders must honor cancellation.
func (w *Worker) Run(parent context.Context, in <-chan command.Input, send Sender) error {
	if in == nil || send == nil || !w.running.CompareAndSwap(false, true) {
		return errors.New("invalid or already running chat worker")
	}
	defer w.running.Store(false)
	ctx, cancel := context.WithCancel(parent)
	queue := make(chan pending, 32)
	done := make(chan struct{})
	go func() {
		defer close(done)
		p := newPacer(time.Now())
		var ticks <-chan time.Time
		if w.controls.NextDue != nil {
			ticker := time.NewTicker(time.Second)
			defer ticker.Stop()
			ticks = ticker.C
		}
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticks:
				s := w.controls.Snapshot("remind", "")
				now := time.Now()
				if ctx.Err() != nil || !s.Active || !s.Enabled || s.Paused || s.Deleted || !s.Connected || !s.SingleChannel || s.ChannelID != w.controls.ChannelID || s.Generation == 0 || s.Slow < 0 || p.wait(now, s.Slow) > 0 {
					continue
				}
				id, text := w.controls.NextDue(now)
				if id != "" && validReply(text) {
					p.record(time.Now())
					attempt, end := context.WithTimeout(ctx, lifetime)
					w.sendOnce(attempt, p, Reply{id, text}, send)
					end()
				}
			case item := <-queue:
				if !w.deliver(ctx, p, item, send) {
					w.Dropped.Add(1)
				}
			}
		}
	}()
	defer func() { cancel(); <-done }()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg, ok := <-in:
			if !ok {
				return ctx.Err()
			}
			item, ok := w.prepare(ctx, msg)
			if !ok {
				continue
			}
			select {
			case queue <- item:
			default:
				diagnostics.Record(diagnostics.QueueFull)
				w.Dropped.Add(1)
			}
		}
	}
}

func (w *Worker) deliver(parent context.Context, p *pacer, item pending, send Sender) bool {
	defer func() {
		if recover() != nil {
			diagnostics.Record(diagnostics.PolicyPanic)
		}
	}()
	ctx, cancel := context.WithDeadline(parent, item.expires)
	defer cancel()
	for ctx.Err() == nil {
		s, ok := w.state(item.ticket)
		if !ok {
			return false
		}
		now := time.Now()
		if d := p.wait(now, s.Slow); d > 0 {
			if !now.Add(d).Before(item.expires) {
				return false
			}
			timer := time.NewTimer(d)
			select {
			case <-ctx.Done():
				timer.Stop()
				return false
			case <-timer.C:
				continue
			}
		}
		if !w.permitted(ctx, item.ticket) {
			return false
		}
		// A database round trip may have overlapped a pause or slow-mode change.
		s, ok = w.state(item.ticket)
		if !ok || ctx.Err() != nil {
			return false
		}
		now = time.Now()
		if p.wait(now, s.Slow) > 0 {
			continue
		}
		p.record(now)
		w.sendOnce(ctx, p, Reply{item.id, item.text}, send)
		return true
	}
	return false
}

// The attempt has already consumed a pacing slot. Lost acknowledgements and
// sender panics are terminal for this reply, so neither is safe to retry.
func (w *Worker) sendOnce(ctx context.Context, p *pacer, reply Reply, send Sender) {
	defer func() {
		if recover() != nil {
			w.Failed.Add(1)
			diagnostics.Record(diagnostics.SendPanic)
		}
	}()
	receipt, err := send(ctx, reply)
	p.hold(receipt.RetryAt)
	if err == nil && receipt.Sent {
		w.Sent.Add(1)
	} else {
		w.Failed.Add(1)
		diagnostics.Record(diagnostics.SendFailed)
	}
}
