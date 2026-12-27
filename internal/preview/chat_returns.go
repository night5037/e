package preview

import (
	"fmt"
	"slices"
	"time"
)

type awayTimer struct {
	since  time.Time
	parent string
}

type returnNotice struct {
	user, parent, text string
	expires            time.Time
}

// Called under ChatPeople.mu. Use the same paced queue as reminders and drop
// stale notices rather than announcing a return minutes after the fact.
func (p *ChatPeople) returnFromAway(u, parent string, now time.Time) {
	a := &p.session.away
	e := a.entries[u]
	if e == nil || !e.returnedAt.IsZero() {
		return
	}
	timer := p.awayTimers[u]
	if timer.since.IsZero() || now.Before(timer.since) {
		return
	}
	if !e.expiresAt.IsZero() && !now.Before(e.expiresAt) {
		a.clear(u)
		delete(p.awayTimers, u)
		return
	}
	e.returnedAt = now
	if a.quietUntil[u].After(now) || !p.session.data.Prefs.allowed(u, u, "afk") {
		return
	}
	if parent == "" {
		parent = timer.parent
	}
	if parent == "" {
		return
	}
	p.pruneReturns(u, now)
	if len(p.returns) >= 64 {
		return
	}
	duration := now.Sub(timer.since).Truncate(time.Second)
	text := fmt.Sprintf("%s is back! afk for %s", p.labels[u], duration)
	if e.label == "Goodnight" {
		text = fmt.Sprintf("%s woke up Awoken ! sleeping for %s", p.labels[u], duration)
	}
	p.returns = append(p.returns, returnNotice{u, parent, text, now.Add(30 * time.Second)})
}

func (p *ChatPeople) pruneReturns(u string, now time.Time) {
	p.returns = slices.DeleteFunc(p.returns, func(n returnNotice) bool { return n.user == u || !now.Before(n.expires) })
}

func (p *ChatPeople) clearAway(u string, now time.Time) {
	p.session.away.clear(u)
	delete(p.awayTimers, u)
	p.pruneReturns(u, now)
}

func (p *ChatPeople) setAway(u, kind, note, parent string, now time.Time) string {
	a := &p.session.away
	if kind == "rafk" {
		e := a.entries[u]
		timer := p.awayTimers[u]
		if e == nil || timer.since.IsZero() || e.returnedAt.IsZero() || now.Before(e.returnedAt) || (!e.expiresAt.IsZero() && !now.Before(e.expiresAt)) {
			return "No recent away status to restore."
		}
		e.returnedAt = time.Time{}
		timer.parent = parent
		p.awayTimers[u] = timer
		p.pruneReturns(u, now)
		return fmt.Sprintf("%s • %s timer restored • %s", p.labels[u], e.label, now.Sub(timer.since).Truncate(time.Second))
	}
	var out string
	if !safeAwayNote(note) {
		return "Invalid away status."
	}
	switch kind {
	case "brb":
		out = a.BRB(u, note, now)
	case "afk", "gn":
		// Keep the original start across an accidental return and -rafk.
		label := "AFK"
		out = p.labels[u] + " is now afk"
		if kind == "gn" {
			label = "Goodnight"
			out = p.labels[u] + " is going to sleep heSleep zzz"
		}
		a.share(u, label, note, time.Time{})
	}
	p.startAway(u, parent, now)
	return out
}

func (p *ChatPeople) startAway(u, parent string, now time.Time) {
	if p.awayTimers == nil {
		p.awayTimers = make(map[string]awayTimer)
	}
	p.awayTimers[u] = awayTimer{now, parent}
	p.pruneReturns(u, now)
}
