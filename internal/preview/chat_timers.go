package preview

import (
	"fmt"
	"github.com/night5037/e/internal/command"
	"slices"
	"strconv"
	"strings"
	"time"
)

const TimerNames = "remind reminders unset remindat snooze reschedule repeatreminder reminduser nextchat nextreminder pausealerts unpausealerts clockformat"

type parentNote struct {
	parent, command string
	recent          localReminder
	until           time.Time
}

func (p *ChatPeople) pruneTimers(now time.Time) {
	active := map[int64]bool{}
	for _, r := range p.session.data.Timers.Pending {
		active[r.ID] = true
	}
	for id, item := range p.parents {
		if !active[id] && !now.Before(item.until) {
			delete(p.parents, id)
		}
	}
}
func (p *ChatPeople) timer(u, v string, r command.Request, args []string, now time.Time) string {
	d := &p.session.data
	t := &d.Timers
	n := r.Command.Name
	if n == "clockformat" {
		return d.settings(u, n, args[0])
	}
	if !d.Prefs.allowed(u, u, "reminders") {
		return "Use ?optin reminders first."
	}
	if n == "reminders" {
		return t.list(u, args, d.People[u], now)
	}
	if p.parents == nil {
		p.parents = map[int64]parentNote{}
	}
	p.pruneTimers(now)
	before := t.Last
	var out string
	switch n {
	case "remind", "remindat", "repeatreminder", "reminduser", "nextchat":
		note := args[len(args)-1]
		if !safeAwayNote(note) || privateText.MatchString(note) || len([]rune(note)) > 220 {
			return "Use a short public note without links, mentions or private information."
		}
		if (n == "remind" && args[0] == "0s") || (n == "nextchat" && v == u) {
			out = t.add(localReminder{User: u, Note: note, OnChat: true})
		} else if n == "reminduser" && v == u {
			out = t.command(u, "remind", args[1:], now)
		} else if n == "reminduser" || n == "nextchat" {
			args[0] = "@" + v
			out = d.shared(u, n, args, now)
		} else {
			out = t.command(u, n, args, now)
		}
	case "unset":
		id, _ := strconv.ParseInt(args[0], 10, 64)
		for i, item := range t.Pending {
			if item.ID == id && (item.Sender == u || item.User == u) {
				t.Pending = slices.Delete(t.Pending, i, i+1)
				delete(p.parents, id)
				return fmt.Sprintf("Reminder #%d canceled.", id)
			}
		}
		return "No matching pending reminder."
	case "snooze":
		id, _ := strconv.ParseInt(args[0], 10, 64)
		item := p.parents[id]
		delay, ok := reminderDelay(args[1])
		if !ok || item.recent.User != u || !now.Before(item.until) {
			return "Choose a reminder received within ten minutes."
		}
		out = t.add(localReminder{User: u, Note: item.recent.Note, At: now.Add(delay)})
		if t.Last != before {
			item.until = time.Time{}
			item.recent = localReminder{}
			p.parents[id] = item
		}
	default:
		out = t.command(u, n, args, now)
	}
	if t.Last != before {
		p.parents[t.Last] = parentNote{parent: r.ID, command: n}
		out += fmt.Sprintf(" Cancel with ?unset %d • Public until restart.", t.Last)
	}
	return out
}
func (p *ChatPeople) clearTimers(u string) {
	p.session.data.Timers.clear(u)
	for k, item := range p.parents {
		if item.recent.User == u || item.recent.Sender == u {
			delete(p.parents, k)
		}
	}
	p.pruneTimers(time.Now())
}

// NextDue runs on the sole paced sender. Claim at most one occurrence.
// An unconfirmed delivery is never replayed.
func (p *ChatPeople) NextDue(now time.Time) (string, string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	d := &p.session.data
	t := &d.Timers
	p.pruneReturns("", now)
	for len(p.returns) > 0 {
		notice := p.returns[0]
		p.returns = slices.Delete(p.returns, 0, 1)
		e := p.session.away.entries[notice.user]
		if e != nil && !e.returnedAt.IsZero() && !p.session.away.quietUntil[notice.user].After(now) && d.Prefs.allowed(notice.user, notice.user, "afk") {
			return notice.parent, notice.text
		}
	}
	if len(p.parents) == 0 {
		return "", ""
	}
	p.pruneTimers(now)
	for i, r := range t.Pending {
		if r.OnChat || now.Before(r.At) || t.Hold[r.User].After(now) || p.session.away.quietUntil[r.User].After(now) {
			continue
		}
		item := p.parents[r.ID]
		if item.parent == "" || p.choices[r.User][item.command] || p.choices[r.Sender][item.command] || !d.Prefs.allowed(r.User, r.User, "reminders") || r.Sender != "" && !d.accepts(r.User, r.Sender) {
			t.Pending = slices.Delete(t.Pending, i, i+1)
			delete(p.parents, r.ID)
			return "", ""
		}
		for len(r.Future) > 0 && !r.Future[0].After(now) {
			r.Future = r.Future[1:]
		}
		if len(r.Future) > 0 {
			next := r
			next.At = next.Future[0]
			next.Future = next.Future[1:]
			t.Pending[i] = next
			t.sort()
		} else {
			t.Pending = slices.Delete(t.Pending, i, i+1)
		}
		item.recent = r
		item.until = now.Add(10 * time.Minute)
		p.parents[r.ID] = item
		who := p.labels[r.User]
		if !d.People[r.User].Unping {
			who = "@" + who
		}
		from := ""
		if r.Sender != "" {
			from = " from " + p.labels[r.Sender]
		}
		return item.parent, fmt.Sprintf("%s • Reminder #%d%s • %s", who, r.ID, from, strings.Join(strings.Fields(r.Note), " "))
	}
	return "", ""
}
