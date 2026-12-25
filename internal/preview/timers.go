package preview

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	remindersPerPage    = 5
	remindersPerUser    = 20
	remindersPerSession = 256
)

type localReminder struct {
	ID     int64
	User   string
	At     time.Time
	Note   string
	Sender string      `json:",omitempty"`
	OnChat bool        `json:",omitempty"`
	Future []time.Time `json:",omitempty"`
}

// timerState is owned by a locked local preview session. IDs are never reused.
type timerState struct {
	Last     int64
	Pending  []localReminder
	Hold     map[string]time.Time `json:",omitempty"`
	Incoming map[string]bool      `json:",omitempty"`
}

func reminderDelay(raw string) (time.Duration, bool) {
	const maxSeconds = int64((1<<63 - 1) / time.Second)
	var secs int64
	for len(raw) > 0 {
		i := strings.IndexAny(raw, "smhdw")
		if i <= 0 || raw[0] < '1' || raw[0] > '9' {
			return 0, false
		}
		n, err := strconv.ParseInt(raw[:i], 10, 64)
		scale := map[byte]int64{'s': 1, 'm': 60, 'h': 3600, 'd': 86400, 'w': 604800}[raw[i]]
		if err != nil || n > (maxSeconds-secs)/scale {
			return 0, false
		}
		secs += n * scale
		raw = raw[i+1:]
	}
	return time.Duration(secs) * time.Second, secs > 0
}

func (t *timerState) command(user, name string, args []string, now time.Time) string {
	if user == "" {
		return ""
	}
	switch name {
	case "remind":
		const usage = "Usage: ~remind <duration> <note>"
		if len(args) != 2 {
			return usage
		}
		d, ok := reminderDelay(args[0])
		note := strings.TrimSpace(args[1])
		if !ok || note == "" || !utf8.ValidString(note) || utf8.RuneCountInString(note) > 400 || strings.IndexFunc(note, unicode.IsControl) >= 0 {
			return usage
		}
		return t.add(localReminder{User: user, At: now.Add(d), Note: strings.Clone(note)})
	case "remindat", "repeatreminder", "pausealerts", "unpausealerts", "nextreminder", "reschedule":
		return t.schedule(user, name, args, now)
	case "reminders":
		return t.list(user, args, personal{}, now)
	case "unset":
		if len(args) != 1 {
			return "Usage: ~unset <id>"
		}
		id, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil || id < 1 || strings.HasPrefix(args[0], "+") {
			return "Usage: ~unset <id>"
		}
		for i, r := range t.Pending {
			if r.User == user && r.ID == id {
				t.Pending = slices.Delete(t.Pending, i, i+1)
				return fmt.Sprintf("Reminder #%d canceled.", id)
			}
		}
		return "No matching pending reminder."
	}
	return ""
}

func (t *timerState) clear(user string) {
	delete(t.Hold, user)
	delete(t.Incoming, user)
	t.Pending = slices.DeleteFunc(t.Pending, func(r localReminder) bool { return r.User == user || r.Sender == user })
}

func (t *timerState) sort() {
	slices.SortStableFunc(t.Pending, func(a, b localReminder) int {
		if a.OnChat != b.OnChat {
			if a.OnChat {
				return 1
			}
			return -1
		}
		return a.At.Compare(b.At)
	})
}

func (t *timerState) add(r localReminder) string {
	if len(t.Pending) >= remindersPerSession || t.Last == 1<<63-1 {
		return "Preview reminder capacity reached."
	}
	count := 0
	for _, item := range t.Pending {
		if item.User == r.User {
			count++
		}
	}
	if count >= remindersPerUser {
		return "Reminder limit reached. Cancel a pending reminder with ~unset <id>."
	}
	t.Last++
	r.ID = t.Last
	t.Pending = append(t.Pending, r)
	t.sort()
	if r.OnChat {
		return fmt.Sprintf("Reminder #%d queued for next chat.", r.ID)
	}
	if len(r.Future) > 0 {
		return fmt.Sprintf("Reminder #%d set for %d notices starting %s.", r.ID, 1+len(r.Future), r.At.Format("2006-01-02 15:04 MST"))
	}
	return fmt.Sprintf("Reminder #%d set for %s UTC.", r.ID, r.At.UTC().Format(time.DateTime))
}

func (t *timerState) due(user string, now time.Time) []string {
	var messages []string
	for _, r := range t.claim(user, now) {
		messages = append(messages, r.message())
	}
	return messages
}

func (r localReminder) message() string {
	from := ""
	if r.Sender != "" {
		from = " from @" + r.Sender
	}
	return fmt.Sprintf("Reminder #%d%s • %s", r.ID, from, r.Note)
}

// Collapse missed occurrences into one delivery. Keep the series ID for cancellation.
func (t *timerState) claim(user string, now time.Time) []localReminder {
	if t.Hold[user].After(now) {
		return nil
	}
	var ready []localReminder
	keep := t.Pending[:0]
	for _, r := range t.Pending {
		if r.User == user && !r.OnChat && !r.At.After(now) {
			ready = append(ready, r)
			for len(r.Future) > 0 && !r.Future[0].After(now) {
				r.Future = r.Future[1:]
			}
			if len(r.Future) == 0 {
				continue
			}
			r.At, r.Future = r.Future[0], r.Future[1:]
		}
		keep = append(keep, r)
	}
	clear(t.Pending[len(keep):])
	t.Pending = keep
	t.sort()
	return ready
}

func (t *timerState) list(user string, args []string, p personal, now time.Time) string {
	zone := time.UTC
	if p.Zone != "" {
		zone = p.local(now).Location()
	}
	layout := time.DateTime
	if p.Clock == "12h" {
		layout = "2006-01-02 03:04:05 PM"
	}
	page := 1
	if len(args) > 1 {
		return "Usage: ~reminders [page]"
	}
	if len(args) == 1 {
		n, err := strconv.Atoi(args[0])
		if err != nil || n < 1 || strings.HasPrefix(args[0], "+") {
			return "Usage: ~reminders [page]"
		}
		page = n
	}
	var mine []localReminder
	for _, r := range t.Pending {
		if r.User == user {
			mine = append(mine, r)
		}
	}
	if len(mine) == 0 {
		return "No pending reminders."
	}
	pages := (len(mine) + remindersPerPage - 1) / remindersPerPage
	if page > pages {
		return fmt.Sprintf("Choose a page from 1 to %d.", pages)
	}
	start := (page - 1) * remindersPerPage
	var entries []string
	for _, r := range mine[start:min(start+remindersPerPage, len(mine))] {
		when := r.At.In(zone).Format(layout)
		if r.OnChat {
			when = "next chat"
		}
		if len(r.Future) > 0 {
			when += fmt.Sprintf(" (%d left)", 1+len(r.Future))
		}
		entries = append(entries, fmt.Sprintf("#%d %s", r.ID, when))
	}
	return fmt.Sprintf("Reminders %d/%d (%s) • %s", page, pages, zone.String(), strings.Join(entries, " • "))
}
