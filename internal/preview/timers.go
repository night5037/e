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
	ID   int64
	User string
	At   time.Time
	Note string
}

// timerState is owned by a locked local preview session. IDs are never reused.
type timerState struct {
	Last    int64
	Pending []localReminder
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
		if len(t.Pending) >= remindersPerSession || t.Last == 1<<63-1 {
			return "Preview reminder capacity reached."
		}
		count := 0
		for _, r := range t.Pending {
			if r.User == user {
				count++
			}
		}
		if count >= remindersPerUser {
			return "Reminder limit reached. Cancel a pending reminder with ~unset <id>."
		}
		t.Last++
		r := localReminder{t.Last, user, now.Add(d), strings.Clone(note)}
		i := len(t.Pending)
		for i > 0 && r.At.Before(t.Pending[i-1].At) {
			i--
		}
		t.Pending = slices.Insert(t.Pending, i, r)
		return fmt.Sprintf("Reminder #%d set for %s UTC.", r.ID, r.At.UTC().Format(time.DateTime))
	case "reminders":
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
			entries = append(entries, fmt.Sprintf("#%d %s", r.ID, r.At.UTC().Format(time.DateTime)))
		}
		return fmt.Sprintf("Reminders %d/%d (UTC) • %s", page, pages, strings.Join(entries, " • "))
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
	t.Pending = slices.DeleteFunc(t.Pending, func(r localReminder) bool { return r.User == user })
}

func (t *timerState) due(user string, now time.Time) []string {
	var out []string
	t.Pending = slices.DeleteFunc(t.Pending, func(r localReminder) bool {
		if r.User != user || r.At.After(now) {
			return false
		}
		out = append(out, fmt.Sprintf("Reminder #%d • %s", r.ID, r.Note))
		return true
	})
	return out
}
