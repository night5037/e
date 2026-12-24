package policy

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/preview"
)

type preferences func(string, string, string, bool) (bool, error)

func (f preferences) Allowed(_ context.Context, a, b, c string, strict bool) (bool, error) {
	return f(a, b, c, strict)
}

func enabled() Snapshot {
	return Snapshot{ChannelID: preview.BroadcasterID, Generation: 1, Connected: true, Active: true, Enabled: true, SingleChannel: true, Mode: "Offline"}
}

func input(line string) command.Input {
	return command.Input{ID: "chat", DeliveryID: "delivery", UserID: "42", Text: line, Received: time.Now(), Generation: 1}
}

func testWorker(t *testing.T, s *Snapshot, check preferences, handler command.Handler) *Worker {
	t.Helper()
	m := map[string]command.Handler{}
	for _, name := range []string{"ping", "commands", "cookie", "poll", "status", "remind", "block", "optin", "song", "trivia", "clockformat"} {
		m[name] = handler
	}
	r, err := command.New(m)
	if err != nil {
		t.Fatal(err)
	}
	if check == nil {
		check = func(string, string, string, bool) (bool, error) { return true, nil }
	}
	w, err := New(r, Controls{OwnerID: "42", Preferences: check, Snapshot: func(string, string) Snapshot { return *s }, ResolveLogin: func(_ context.Context, login string) (string, error) {
		if login == "alex" {
			return "99", nil
		}
		return "", errors.New("unknown login")
	}})
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestAccessBeforeHandler(t *testing.T) {
	s := enabled()
	calls := 0
	var seen command.Request
	allow := false
	checks := 0
	w := testWorker(t, &s, func(sender, recipient, feature string, strict bool) (bool, error) {
		checks++
		if sender != "42" {
			t.Error("spoofed sender")
		}
		if feature == "cookie" && (!strict || recipient != "99") {
			t.Error("target or consent missing")
		}
		return allow, nil
	}, func(_ context.Context, r command.Request) (string, error) { calls++; seen = r; return "ok", nil })
	attempt := func(in command.Input, want bool) {
		t.Helper()
		before := calls
		_, ok := w.prepare(t.Context(), in)
		if ok != want || ((calls > before) != want) {
			t.Fatalf("unexpected admission for %s", in.Text)
		}
	}
	x := input("~poll Q A B")
	x.UserID = "100"
	attempt(x, false)
	s.Mode = ""
	attempt(input("~poll Q A B"), false)
	s.Mode = "Live"
	attempt(input("~trivia"), false)
	s.Mode = "Offline"
	attempt(input("~giftcookie @unknown"), false)
	if checks != 0 {
		t.Fatal("unnecessary preference read")
	}
	attempt(input("~giftcookie @Alex"), false)
	allow = true
	attempt(input("~cookie @Alex"), true)
	if seen.SubjectID != "99" {
		t.Fatal("unverified recipient")
	}
	attempt(input("~giftcookie @Alex"), false)
	attempt(input("~poll Q A B"), true)
	attempt(input("~remindme 20m @Alex"), true)
	if seen.SubjectID != "42" || seen.PeerID != "" {
		t.Fatal("note retargeted self action")
	}
	allow = false
	attempt(input("~block @Alex all"), true)
	if seen.SubjectID != "42" || seen.PeerID != "99" {
		t.Fatal("block changed wrong account")
	}
	attempt(input("~optin cookie"), true)
	x = input("~ping")
	x.Received = time.Now().Add(-16 * time.Second)
	attempt(x, false)
	x = input("~ping")
	x.UserID = "@owner"
	attempt(x, false)
}

func TestRecheckBeforeDelivery(t *testing.T) {
	changes := map[string]func(*Snapshot){
		"pause":             func(s *Snapshot) { s.Paused = true },
		"deletion":          func(s *Snapshot) { s.Deleted = true },
		"disconnect":        func(s *Snapshot) { s.Connected = false },
		"shared or unknown": func(s *Snapshot) { s.SingleChannel = false },
		"different channel": func(s *Snapshot) { s.ChannelID = "999" },
		"disabled":          func(s *Snapshot) { s.Enabled = false },
		"deactivated":       func(s *Snapshot) { s.Active = false },
		"reconnected":       func(s *Snapshot) { s.Generation++ },
		"stream live":       func(s *Snapshot) { s.Mode = "Live" },
		"mode unknown":      func(s *Snapshot) { s.Mode = "" },
		"new block":         nil, "storage unavailable": nil,
	}
	for name, change := range changes {
		t.Run(name, func(t *testing.T) {
			s := enabled()
			allowed := true
			var storageErr error
			w := testWorker(t, &s, func(string, string, string, bool) (bool, error) { return allowed, storageErr }, func(context.Context, command.Request) (string, error) { return "ok", nil })
			item, ok := w.prepare(t.Context(), input("~cookie @Alex"))
			if !ok {
				t.Fatal("command not queued")
			}
			if change != nil {
				change(&s)
			} else if name == "new block" {
				allowed = false
			} else {
				storageErr = errors.New("offline")
			}
			if w.deliver(t.Context(), newPacer(time.Now().Add(-time.Minute)), item, func(context.Context, Reply) (Receipt, error) {
				t.Fatal("sent after permission changed")
				return Receipt{}, nil
			}) {
				t.Fatal("expected suppression")
			}
		})
	}
}

func TestQueueTiming(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		s := enabled()
		w := testWorker(t, &s, nil, func(_ context.Context, r command.Request) (string, error) { return r.Command.Name, nil })
		in := make(chan command.Input, 20)
		var slow atomic.Int64
		w.controls.Snapshot = func(string, string) Snapshot {
			state := enabled()
			state.Slow = time.Duration(slow.Load())
			return state
		}
		attempts := make(chan time.Time, 8)
		send := func(_ context.Context, r Reply) (Receipt, error) {
			attempts <- time.Now()
			if len(attempts) == 1 {
				return Receipt{RetryAt: time.Now().Add(4 * time.Second)}, errors.New("lost acknowledgement")
			}
			return Receipt{Sent: true}, nil
		}
		done := make(chan error, 1)
		go func() { done <- w.Run(ctx, in, send) }()
		synctest.Wait()
		if w.Run(ctx, in, send) == nil {
			t.Fatal("second sender admitted")
		}
		in <- input("~ping")
		synctest.Wait()
		if len(attempts) != 0 || w.Dropped.Load() != 1 {
			t.Fatal("cold start bypass")
		}
		time.Sleep(30 * time.Second)
		in <- input("~ping")
		in <- input("~help")
		in <- input("~commands")
		synctest.Wait()
		if len(attempts) != 1 {
			t.Fatal("incorrect initial burst")
		}
		slow.Store(int64(6 * time.Second))
		time.Sleep(5 * time.Second)
		synctest.Wait()
		if len(attempts) != 1 {
			t.Fatal("rate reset or slow mode ignored")
		}
		time.Sleep(time.Second)
		synctest.Wait()
		if len(attempts) != 2 || w.Sent.Load() != 1 || w.Failed.Load() != 1 {
			t.Fatal("bad accounting or retry")
		}
		in <- input("~trivia")
		synctest.Wait()
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
		if len(attempts) != 2 {
			t.Fatal("queued item replayed on shutdown")
		}
		first, second := <-attempts, <-attempts
		if second.Sub(first) != 6*time.Second {
			t.Fatal("incorrect delay")
		}
	})
}

func TestReplyBoundaries(t *testing.T) {
	if !validReply(strings.Repeat("😀", 450)) {
		t.Fatal("character boundary")
	}
	for _, bad := range []string{"", "  ", "hi\nthere", "\xff", strings.Repeat("😀", 451)} {
		if validReply(bad) {
			t.Fatal("unsafe reply accepted")
		}
	}
}
