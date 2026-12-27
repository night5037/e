package live

import (
	"context"
	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/eventsub"
	"github.com/night5037/e/internal/policy"
	"github.com/night5037/e/internal/preview"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestPublicList(t *testing.T) {
	if _, err := New("7"); err == nil {
		t.Fatal("unapproved channel")
	}
	for _, name := range strings.Fields(Names) {
		s, ok := command.Lookup(name)
		if !ok || s.Access != "Anyone" || s.Mode != "Both" || s.Stage != "Preview" {
			t.Error(name)
		}
	}
}
func TestLiveSession(t *testing.T) {
	for _, id := range []string{senderID, preview.BroadcasterID} {
		synctest.Test(t, func(t *testing.T) {
			c, err := New(id)
			if err != nil {
				t.Fatal(err)
			}
			ctx, stop := context.WithCancel(context.Background())
			defer stop()
			var input chan<- command.Input
			var replies []policy.Reply
			done := make(chan error, 1)
			go func() {
				done <- c.run(ctx, func(ctx context.Context, out chan<- command.Input, s *eventsub.Stats) error {
					s.Generation.Store(1)
					s.Ready.Store(true)
					input = out
					<-ctx.Done()
					return ctx.Err()
				}, func(ctx context.Context, r policy.Reply) (policy.Receipt, error) {
					replies = append(replies, r)
					return policy.Receipt{Sent: true}, nil
				})
			}()
			synctest.Wait()
			post := func(user, text string, g uint64) {
				input <- command.Input{ID: "parent", DeliveryID: "event", UserID: user, Text: text, Generation: g, Received: time.Now()}
				synctest.Wait()
			}
			post("42", "~ping", 1)
			time.Sleep(32 * time.Second)
			for _, line := range []string{"~remind 1m hi", "~forgetme", "~ping | ~commands", "~unknown", "~ask yrg"} {
				post("42", line, 1)
			}
			post(senderID, "~ping", 1)
			post("42", "~ping", 2)
			if len(replies) != 0 {
				t.Fatal("unwanted reply", replies)
			}
			post("42", "~ping", 1)
			post("42", "~ping", 1)
			if len(replies) != 1 || replies[0].Text != "Pong!" || replies[0].MessageID != "parent" {
				t.Fatal(replies)
			}
			time.Sleep(3 * time.Second)
			post("43", "~calc 5+4", 1)
			if len(replies) != 2 || !strings.Contains(replies[1].Text, "9") || c.Status().Sent != 2 {
				t.Fatal(replies)
			}
			post("42", "~help", 1)
			stop()
			if <-done != context.Canceled || len(replies) != 2 {
				t.Fatal("pending reply escaped")
			}
		})
	}
}
