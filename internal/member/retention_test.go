package member

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestIdleExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := fixture()
		count := func() int { s.mu.Lock(); defer s.mu.Unlock(); return len(s.members) }
		apply := func(a string) {
			if _, status := s.process("42", "viewer", change{Action: a}, time.Now()); status != 200 {
				t.Fatal(status)
			}
		}
		apply("list")
		time.Sleep(23 * time.Hour)
		apply("hide")
		time.Sleep(time.Hour)
		synctest.Wait()
		if count() == 0 {
			t.Fatal("expired after renewal")
		}
		apply("erase")
		if count() != 0 {
			t.Fatal("erase missed profile")
		}
		time.Sleep(time.Hour)
		apply("list")
		time.Sleep(23 * time.Hour)
		synctest.Wait()
		if count() == 0 {
			t.Fatal("old timer removed new profile")
		}
		time.Sleep(time.Hour)
		synctest.Wait()
		if count() != 0 {
			t.Fatal("idle store retained profile")
		}
	})
}
