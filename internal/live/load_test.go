package live

import (
	"context"
	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/eventsub"
	"github.com/night5037/e/internal/policy"
	"strconv"
	"testing"
	"testing/synctest"
	"time"
)

func TestBusyChat(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, err := New(senderID)
		if err != nil {
			t.Fatal(err)
		}
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		done := make(chan error, 1)
		var input chan<- command.Input
		seen := map[string]bool{}
		var times []time.Time
		go func() {
			done <- c.run(ctx, func(ctx context.Context, out chan<- command.Input, stats *eventsub.Stats) error {
				stats.Generation.Store(1)
				stats.Ready.Store(true)
				input = out
				<-ctx.Done()
				return ctx.Err()
			}, func(_ context.Context, r policy.Reply) (policy.Receipt, error) {
				if seen[r.MessageID] || r.Text == "" {
					t.Error("invalid delivery")
				}
				seen[r.MessageID] = true
				now := time.Now()
				if n := len(times); n > 0 && now.Sub(times[n-1]) < 2*time.Second || n >= 10 && now.Sub(times[n-10]) < 30*time.Second {
					t.Error("rate limit")
				}
				times = append(times, now)
				return policy.Receipt{Sent: true}, nil
			})
		}()
		synctest.Wait()
		time.Sleep(32 * time.Second)
		lines := []string{"?ping", "?help", "?calc 6*7", "?commands", "?botstatus", "?unknown", "?ask private", "?remind 1m private", "?lore yrg", "?yrgdict gyatt"}
		for batch := range 100 {
			for i := range 100 {
				id := strconv.Itoa(100*batch + i + 1)
				input <- command.Input{ID: id, DeliveryID: id, UserID: id, Text: lines[i%len(lines)], Generation: 1, Received: time.Now()}
			}
			synctest.Wait()
			time.Sleep(time.Second)
		}
		time.Sleep(16 * time.Second)
		stop()
		<-done
		status := c.Status()
		if status.Received != 10000 || status.Sent == 0 || status.Sent != uint64(len(seen)) || status.Failed != 0 {
			t.Fatal(status)
		}
		t.Logf("%d synthetic commands, %d unique mock replies, %d dropped by bounded queues or deadlines", status.Received, status.Sent, status.Dropped)
	})
}
