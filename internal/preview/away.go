package preview

import (
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// The local session serializes access. Returned statuses live only long
// enough to undo an accidental return.
type awayState struct {
	entries    map[string]*awayEntry
	quietUntil map[string]time.Time
}

type awayEntry struct {
	label, note           string
	returnedAt, expiresAt time.Time
	notified              map[string]bool
}

const restoreWindow = 60 * time.Second

var awayMention = regexp.MustCompile(`(?:^|[[:space:](,])@([a-zA-Z0-9_]{1,25})(?:$|[[:space:],.!?:;)])`)

func safeAwayNote(note string) bool {
	if !utf8.ValidString(note) || utf8.RuneCountInString(note) > 400 || strings.ContainsAny(note, "@<>") {
		return false
	}
	lower := strings.ToLower(note)
	if strings.Contains(lower, "://") || strings.Contains(lower, "www.") {
		return false
	}
	return strings.IndexFunc(note, func(r rune) bool {
		return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == '\u2028' || r == '\u2029'
	}) < 0
}

func (a *awayState) expire(now time.Time) {
	for user, e := range a.entries {
		if (!e.expiresAt.IsZero() && !now.Before(e.expiresAt)) ||
			(!e.returnedAt.IsZero() && now.Sub(e.returnedAt) > restoreWindow) {
			a.clear(user)
		}
	}
	for user, end := range a.quietUntil {
		if !now.Before(end) {
			delete(a.quietUntil, user)
		}
	}
}

func (a *awayState) Set(user, kind, note string, now time.Time) string {
	a.expire(now)
	if user == "" || !safeAwayNote(note) {
		return "Invalid away status."
	}
	var label string
	switch kind {
	case "afk":
		label = "AFK"
	case "gn":
		label = "Goodnight"
	case "rafk":
		e := a.entries[user]
		if note != "" || e == nil || e.returnedAt.IsZero() || now.Before(e.returnedAt) {
			return "No recent away status to restore."
		}
		e.returnedAt = time.Time{}
		return e.label + " status restored."
	default:
		return "Invalid away status."
	}
	a.share(user, label, note, time.Time{})
	return label + " status set."
}

func (a *awayState) share(user, label, note string, end time.Time) {
	if a.entries == nil {
		a.entries = make(map[string]*awayEntry)
	}
	a.entries[user] = &awayEntry{label: label, expiresAt: end, note: strings.TrimSpace(note), notified: make(map[string]bool)}
}

func (a *awayState) BRB(user, note string, now time.Time) string {
	a.expire(now)
	if user == "" || !safeAwayNote(note) {
		return "Invalid away status."
	}
	a.share(user, "BRB", note, now.Add(15*time.Minute))
	return "BRB status set for 15 minutes."
}

func (a *awayState) Back(user string, now time.Time) string {
	a.expire(now)
	if a.entries[user] == nil {
		return "No away status to clear."
	}
	a.clear(user)
	return "Away status cleared."
}

func (a *awayState) Status(user, target string, now time.Time, allowed bool) string {
	a.expire(now)
	if target == "" {
		target = user
	}
	target = strings.ToLower(strings.TrimPrefix(target, "@"))
	e := a.entries[target]
	if !allowed || e == nil || !e.returnedAt.IsZero() || (user != target && !a.quietUntil[target].IsZero()) {
		return "No shared away status."
	}
	return e.describe(target)
}

// Walk real minutes to handle both occurrences of a repeated wall time.
// If a forward clock jump skips the desired time, reject the request rather
// than silently changing it to an earlier or later hour.
func nextClock(now time.Time, clock string) (time.Time, bool) {
	t, err := time.Parse("15:04", clock)
	if err != nil || len(clock) != 5 {
		return time.Time{}, false
	}
	goal := t.Hour()*60 + t.Minute()
	lastDay := now.YearDay()
	if goal <= now.Hour()*60+now.Minute() {
		lastDay = time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC).YearDay()
	}
	start := now.Truncate(time.Minute)
	for i := 1; i <= 26*60; i++ {
		candidate := start.Add(time.Duration(i) * time.Minute)
		if candidate.YearDay() != now.YearDay() && candidate.YearDay() != lastDay {
			break
		}
		if candidate.Hour()*60+candidate.Minute() == goal {
			return candidate, true
		}
	}
	return time.Time{}, false
}

func (a *awayState) Until(user, clock, note string, now time.Time) string {
	a.expire(now)
	if user == "" || !safeAwayNote(note) {
		return "Invalid away status."
	}
	end, ok := nextClock(now, clock)
	if !ok {
		return "Choose a valid local time in HH:MM format."
	}
	label := "Away until " + end.Format("15:04 MST")
	a.share(user, label, note, end)
	return label + "."
}

func (a *awayState) Quiet(user, rawDuration string, now time.Time) string {
	a.expire(now)
	d, ok := reminderDelay(rawDuration)
	if user == "" || !ok {
		return "Usage: ~quiet <duration>"
	}
	if a.quietUntil == nil {
		a.quietUntil = make(map[string]time.Time)
	}
	a.quietUntil[user] = now.Add(d)
	return "Quiet mode enabled."
}

func (a *awayState) Resume(user string, now time.Time) string {
	a.expire(now)
	if a.quietUntil[user].IsZero() {
		return "Quiet mode is already off."
	}
	delete(a.quietUntil, user)
	return "Quiet mode ended."
}

// clear permanently forgets the status, including any pending restore.
func (a *awayState) clear(user string) {
	delete(a.entries, user)
}

func (a *awayState) chat(user, text string, now time.Time, allowed func(target string) bool) string {
	a.expire(now)
	text = strings.TrimSpace(text)
	if user == "" || text == "" || strings.HasPrefix(text, Prefix) {
		return ""
	}
	if e := a.entries[user]; e != nil && e.returnedAt.IsZero() {
		e.returnedAt = now
		if !a.quietUntil[user].IsZero() {
			return ""
		}
		return "Welcome back, " + user + "!"
	}
	if allowed == nil || !a.quietUntil[user].IsZero() {
		return ""
	}
	match := awayMention.FindStringSubmatch(text)
	if match == nil {
		return ""
	}
	target := strings.ToLower(match[1])
	e := a.entries[target]
	if target == user || e == nil || !e.returnedAt.IsZero() || e.notified[user] || !a.quietUntil[target].IsZero() || !allowed(target) {
		return ""
	}
	e.notified[user] = true
	return e.describe(target)
}

func (e *awayEntry) describe(target string) string {
	reply := target + " • " + e.label
	if e.note != "" {
		reply += " — " + e.note
	}
	return reply
}
