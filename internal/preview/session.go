package preview

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/config"
)

const ChannelVersion = 1

// Session is a synthetic two-chatter channel, serialized by the desktop app.
// Only pending timers, their delivery receipts and preferences survive restart.
type Session struct {
	path string
	away awayState
	data channelData
}

type channelData struct {
	Version int
	Timers  timerState
	Prefs   preferences
	Pending map[string]Batch
}
type Batch struct {
	ID       string
	Messages []string
	Issued   time.Time
}

func OpenSession(path string) (*Session, error) {
	s := &Session{path: path, data: channelData{Version: ChannelVersion}}
	if path == "" {
		return s, nil
	}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	s.data = channelData{}
	const limit = 4 << 20
	raw, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(raw) > limit || json.Unmarshal(raw, &s.data) != nil || s.data.Version != ChannelVersion {
		return nil, errors.New("invalid local test channel")
	}
	return s, nil
}

// Do not expose a change or confirm a timer until the write succeeds.
func (s *Session) update(change func(*channelData)) error {
	raw, err := json.Marshal(s.data)
	if err != nil {
		return err
	}
	var next channelData
	if err = json.Unmarshal(raw, &next); err != nil {
		return err
	}
	change(&next)
	after, err := json.Marshal(next)
	if err != nil {
		return err
	}
	if string(raw) == string(after) {
		return nil
	}
	if s.path != "" {
		if err = config.WriteLocal(s.path, next); err != nil {
			return err
		}
	}
	s.data = next
	return nil
}
func validUser(user string) bool { return user == "you" || user == "guest" }

func (s *Session) Try(ctx context.Context, user, line string, ping, commands bool, now time.Time) (string, string) {
	if !validUser(user) || ctx.Err() != nil {
		return "", ""
	}
	if trimmed := strings.TrimSpace(line); trimmed != "" && !strings.HasPrefix(trimmed, Prefix) && len(line) <= 2048 && utf8.ValidString(line) && strings.IndexFunc(line, unicode.IsControl) < 0 {
		return s.away.chat(user, line, now, func(target string) bool { return s.data.Prefs.allowed(target, user, "afk") }), ""
	}
	r, err := command.Parse(command.Input{UserID: user, Text: line})
	if err != nil || r.Command.Stage != "First 12" || r.Command.Name == "ping" {
		return Try(ctx, line, ping, commands)
	}
	name := r.Command.Name
	allowed := func(feature string) bool { return s.data.Prefs.allowed(user, user, feature) }
	switch name {
	case "commands":
		if !commands {
			return "", "~commands is switched off."
		}
		if len(r.Args) > 0 {
			if spec, ok := command.Lookup(strings.TrimPrefix(r.Args[0], Prefix)); ok && spec.Stage == "First 12" {
				return fmt.Sprintf("%s · Cooldown %ds per user, %ds shared", spec.Describe(), spec.UserSeconds, spec.GlobalSeconds), ""
			}
		}
		return Try(ctx, line, ping, commands)
	case "afk", "gn", "rafk":
		if !allowed("afk") {
			return "", "Use ~optin afk to enable away statuses."
		}
		return s.away.set(user, name, strings.Join(r.Args, " "), now), ""
	case "remind", "reminders", "unset":
		if !allowed("reminders") {
			return "", "Use ~optin reminders to enable timers."
		}
		if name == "reminders" {
			return s.data.Timers.command(user, name, r.Args, now), ""
		}
	case "block", "unblock":
		if !validUser(strings.ToLower(strings.TrimPrefix(r.Args[0], "@"))) {
			return "", "Choose @you or @guest in this test channel."
		}
	case "optin", "optout":
	default:
		return "", ""
	}
	var reply string
	err = s.update(func(d *channelData) {
		switch name {
		case "remind", "unset":
			reply = d.Timers.command(user, name, r.Args, now)
		default:
			reply = d.Prefs.command(user, name, r.Args)
			if !d.Prefs.allowed(user, user, "reminders") {
				d.Timers.clear(user)
				delete(d.Pending, user)
			}
		}
	})
	if err != nil {
		return "", "Could not save local test data. No changes applied."
	}
	if !allowed("afk") {
		s.away.clear(user)
	}
	return reply, ""
}

// Retry a batch with the same receipt until the browser confirms rendering.
func (s *Session) Notices(user, ack string, now time.Time) (Batch, error) {
	if !validUser(user) || !s.data.Prefs.allowed(user, user, "reminders") {
		return Batch{}, nil
	}
	prev := s.data.Pending[user]
	if prev.ID != "" && prev.ID != ack {
		return prev, nil
	}
	if prev.ID == "" {
		ready := false
		for _, timer := range s.data.Timers.Pending {
			if timer.User == user && !timer.At.After(now) {
				ready = true
				break
			}
		}
		if !ready {
			return Batch{}, nil
		}
	}
	var next Batch
	err := s.update(func(d *channelData) {
		delete(d.Pending, user)
		if messages := d.Timers.due(user, now); len(messages) > 0 {
			next = Batch{ID: rand.Text(), Messages: messages, Issued: now}
			if d.Pending == nil {
				d.Pending = make(map[string]Batch)
			}
			d.Pending[user] = next
		}
	})
	if err != nil {
		return Batch{}, err
	}
	return next, nil
}

// SaveSnapshot writes only durable channel data. The caller holds the session lock.
func (s *Session) SaveSnapshot(path string) error {
	return config.WriteLocal(path, s.data)
}

// QueueStats contains no chat data, user identifiers or delivery receipts.
type QueueStats struct {
	Scheduled, Due, Overdue, Unconfirmed, SlowReceipts int
	OldestDueSeconds                                   int64
}

// Stats observes the queue without claiming or delivering any reminders.
func (s *Session) Stats(now time.Time) QueueStats {
	var q QueueStats
	for _, r := range s.data.Timers.Pending {
		age := now.Sub(r.At)
		if age < 0 {
			q.Scheduled++
			continue
		}
		q.Due++
		if age >= time.Minute {
			q.Overdue++
		}
		q.OldestDueSeconds = max(q.OldestDueSeconds, int64(age/time.Second))
	}
	for _, b := range s.data.Pending {
		q.Unconfirmed += len(b.Messages)
		if !b.Issued.IsZero() && now.Sub(b.Issued) >= time.Minute {
			q.SlowReceipts += len(b.Messages)
		}
	}
	return q
}
