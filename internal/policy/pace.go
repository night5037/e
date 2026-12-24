package policy

import "time"

const (
	paceWindow = 30 * time.Second
	paceGap    = 2 * time.Second
	paceLimit  = 10
)

// A single sender owns the pacer. The ring retains the most recent attempts,
// including failed sends. The next write replaces the oldest attempt.
type pacer struct {
	attempts    [paceLimit]time.Time
	next, count int
	until       time.Time
}

func newPacer(start time.Time) *pacer {
	return &pacer{until: start.Add(paceWindow)}
}

// wait reports the earliest allowed delay. Recheck after waking because
// slow mode and the provider's reset time can change while waiting.
func (p *pacer) wait(now time.Time, slow time.Duration) time.Duration {
	delay := max(time.Duration(0), p.until.Sub(now))
	if p.count > 0 {
		last := p.attempts[(p.next+paceLimit-1)%paceLimit]
		delay = max(delay, last.Add(max(paceGap, slow)).Sub(now))
	}
	if p.count == paceLimit {
		delay = max(delay, p.attempts[p.next].Add(paceWindow).Sub(now))
	}
	return delay
}

// record is called immediately before each outbound attempt.
func (p *pacer) record(now time.Time) {
	p.attempts[p.next] = now
	p.next = (p.next + 1) % paceLimit
	p.count = min(p.count+1, paceLimit)
}

func (p *pacer) hold(until time.Time) {
	if until.After(p.until) {
		p.until = until
	}
}
