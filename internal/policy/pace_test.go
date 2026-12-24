package policy

import (
	"testing"
	"time"
)

func TestPacerGates(t *testing.T) {
	start := time.Unix(0, 0)
	p := newPacer(start)
	check := func(elapsed, slow, want time.Duration) {
		t.Helper()
		if got := p.wait(start.Add(elapsed), slow); got != want {
			t.Fatalf("at %v slow %v got %v want %v", elapsed, slow, got, want)
		}
	}
	const s = time.Second
	p.hold(start.Add(10 * s))
	check(0, 0, 30*s)
	check(30*s-1, 0, 1)
	check(30*s, 0, 0)
	p.record(start.Add(30 * s))
	check(30*s, 0, 2*s)
	check(31*s, s, s)
	check(32*s, 0, 0)
	check(32*s, 20*s, 18*s)
	p.hold(start.Add(40 * s))
	p.hold(start.Add(35 * s))
	check(33*s, 20*s, 17*s)
	check(33*s, 0, 7*s)
	check(40*s, 0, 0)
	check(50*s, 20*s, 0)
	check(200*s, 0, 0)
}

func TestPacerSlidingWindow(t *testing.T) {
	start := time.Unix(0, 0)
	p := newPacer(start)
	for group := 1; group <= 4; group++ {
		base := start.Add(time.Duration(group) * 30 * time.Second)
		for i := 0; i < 10; i++ {
			now := base.Add(time.Duration(i) * 2 * time.Second)
			if got := p.wait(now.Add(-time.Nanosecond), 0); got != time.Nanosecond {
				t.Fatalf("early attempt at %v waited %v", now, got)
			}
			if got := p.wait(now, 0); got != 0 {
				t.Fatalf("attempt at %v blocked for %v", now, got)
			}
			p.record(now)
		}
		if got := p.wait(base.Add(20*time.Second), 0); got != 10*time.Second {
			t.Fatalf("eleventh attempt delayed by %v", got)
		}
	}
}
