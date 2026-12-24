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
	entries map[string]*awayEntry
}

type awayEntry struct {
	label, note string
	returnedAt  time.Time
	notified    map[string]bool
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

func (a *awayState) expireReturns(now time.Time) {
	for user, e := range a.entries {
		if !e.returnedAt.IsZero() && now.Sub(e.returnedAt) > restoreWindow {
			a.clear(user)
		}
	}
}

func (a *awayState) set(user, kind, note string, now time.Time) string {
	a.expireReturns(now)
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
	if a.entries == nil {
		a.entries = make(map[string]*awayEntry)
	}
	a.entries[user] = &awayEntry{label: label, note: strings.TrimSpace(note), notified: make(map[string]bool)}
	return label + " status set."
}

// clear permanently forgets the status, including any pending restore.
func (a *awayState) clear(user string) {
	delete(a.entries, user)
}

func (a *awayState) chat(user, text string, now time.Time, allowed func(target string) bool) string {
	a.expireReturns(now)
	text = strings.TrimSpace(text)
	if user == "" || text == "" || strings.HasPrefix(text, Prefix) {
		return ""
	}
	if e := a.entries[user]; e != nil && e.returnedAt.IsZero() {
		e.returnedAt = now
		return "Welcome back, " + user + "!"
	}
	if allowed == nil {
		return ""
	}
	match := awayMention.FindStringSubmatch(text)
	if match == nil {
		return ""
	}
	target := strings.ToLower(match[1])
	e := a.entries[target]
	if target == user || e == nil || !e.returnedAt.IsZero() || e.notified[user] || !allowed(target) {
		return ""
	}
	e.notified[user] = true
	reply := target + " • " + e.label
	if e.note != "" {
		reply += " — " + e.note
	}
	return reply
}
