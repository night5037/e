package policy

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/night5037/e/internal/command"
)

func TestWorkerSurvivesHandlerAndSenderPanics(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := enabled()
		w := testWorker(t, &s, nil, func(_ context.Context, r command.Request) (string, error) {
			if r.Command.Name == "commands" {
				panic("fake handler detail")
			}
			return r.Command.Name, nil
		})
		in := make(chan command.Input, 4)
		done := make(chan error, 1)
		attempts := make(chan string, 8)
		send := func(_ context.Context, reply Reply) (Receipt, error) {
			attempts <- reply.Text
			if reply.Text == "ping" {
				panic("fake sender detail")
			}
			return Receipt{Sent: true}, nil
		}
		go func() { done <- w.Run(t.Context(), in, send) }()
		synctest.Wait()
		time.Sleep(paceWindow)
		in <- input("~help")
		in <- input("~commands")
		in <- input("~ping")
		in <- input("~status")
		synctest.Wait()
		if len(attempts) != 1 || w.Failed.Load() != 1 || w.Sent.Load() != 0 {
			t.Fatal("panic changed attempt accounting or bypassed pacing")
		}
		time.Sleep(paceGap - time.Nanosecond)
		synctest.Wait()
		if len(attempts) != 1 {
			t.Fatal("sender panic reset pacing")
		}
		time.Sleep(time.Nanosecond)
		synctest.Wait()
		close(in)
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if len(attempts) != 2 || <-attempts != "ping" || <-attempts != "status" || w.Failed.Load() != 1 || w.Sent.Load() != 1 || w.Dropped.Load() != 0 {
			t.Fatal("lost subsequent reply or retried after panic")
		}
	})
}

func TestDeliveryPolicyPanicSuppressesOnlyThatReply(t *testing.T) {
	s := enabled()
	count := 0
	w := testWorker(t, &s, func(string, string, string, bool) (bool, error) {
		count++
		if count == 2 {
			panic("fake preference lookup")
		}
		return true, nil
	}, func(context.Context, command.Request) (string, error) { return "ok", nil })
	p := newPacer(time.Now().Add(-time.Minute))
	sends := 0
	send := func(context.Context, Reply) (Receipt, error) { sends++; return Receipt{Sent: true}, nil }
	for i, line := range []string{"~ping", "~help"} {
		item, ok := w.prepare(t.Context(), input(line))
		if !ok {
			t.Fatal("preparation failed")
		}
		if w.deliver(t.Context(), p, item, send) != (i == 1) {
			t.Fatal("incorrect decision after policy panic")
		}
	}
	if sends != 1 || w.Sent.Load() != 1 || w.Failed.Load() != 0 {
		t.Fatal("incorrect send accounting")
	}
}
