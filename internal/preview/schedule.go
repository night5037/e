package preview

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Construct calendar dates in the browser zone. Reject nonexistent local times.
// For a repeated hour choose its first occurrence.
func wall(date, clock string, zone *time.Location) (time.Time, bool) {
	raw := date + " " + clock
	const layout = "2006-01-02 15:04:05"
	at, err := time.ParseInLocation(layout, raw, zone)
	if err != nil || at.Format(layout) != raw {
		return time.Time{}, false
	}
	_, prev := at.Add(-24 * time.Hour).Zone()
	_, offset := at.Zone()
	if prev > offset {
		earlier := at.Add(-time.Duration(prev-offset) * time.Second)
		if earlier.Format(layout) == raw {
			at = earlier
		}
	}
	return at, true
}

func (t *timerState) schedule(user, name string, args []string, now time.Time) string {
	switch name {
	case "remindat":
		at, ok := wall(args[0], args[1]+":00", now.Location())
		if !ok || !at.After(now) {
			return "Choose a valid future local date and time."
		}
		return t.add(localReminder{User: user, At: at, Note: args[2]}) + " Local time " + at.Format("2006-01-02 15:04 MST") + "."
	case "repeatreminder":
		count, err := strconv.Atoi(args[1])
		if err != nil || count < 1 || count > 7 || (args[0] != "1d" && args[0] != "1w") {
			return "Use 1d or 1w and a count from 1 to 7."
		}
		days := 1
		if args[0] == "1w" {
			days = 7
		}
		base := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		var dates []time.Time
		for i := 1; i <= count; i++ {
			date := base.AddDate(0, 0, i*days).Format(time.DateOnly)
			at, ok := wall(date, now.Format(time.TimeOnly), now.Location())
			if !ok {
				return "A repeat falls in a skipped local hour. Choose another start time."
			}
			dates = append(dates, at.Add(time.Duration(now.Nanosecond())))
		}
		return t.add(localReminder{User: user, At: dates[0], Future: dates[1:], Note: args[2]})
	case "pausealerts":
		delay, ok := reminderDelay(args[0])
		if !ok {
			return "Choose a positive duration."
		}
		if t.Hold == nil {
			t.Hold = make(map[string]time.Time)
		}
		t.Hold[user] = now.Add(delay)
		return "Alerts paused until " + t.Hold[user].UTC().Format(time.DateTime) + " UTC."
	case "unpausealerts":
		delete(t.Hold, user)
		return "Alerts resumed."
	case "reschedule":
		id, _ := strconv.ParseInt(args[0], 10, 64)
		delay, ok := reminderDelay(args[1])
		if !ok {
			return "Choose a positive duration."
		}
		for i, r := range t.Pending {
			if r.ID != id || r.User != user {
				continue
			}
			if r.OnChat {
				return "Cancel a next-chat reminder with -unset."
			}
			at := now.Add(delay)
			if len(r.Future) > 0 && !at.Before(r.Future[0]) {
				return "Choose a time before the following repeat."
			}
			t.Pending[i].At = at
			t.sort()
			return fmt.Sprintf("Reminder #%d moved to %s UTC.", id, at.UTC().Format(time.DateTime))
		}
		return "No matching pending reminder."
	case "nextreminder":
		for _, r := range t.Pending {
			if r.User != user {
				continue
			}
			if r.OnChat {
				return fmt.Sprintf("Reminder #%d waits for your next chat.", r.ID)
			}
			at := r.At
			if t.Hold[user].After(at) {
				at = t.Hold[user]
			}
			if !at.After(now) {
				return fmt.Sprintf("Reminder #%d is due.", r.ID)
			}
			return fmt.Sprintf("Reminder #%d in %s.", r.ID, at.Sub(now).Round(time.Second))
		}
	}
	return "No pending reminders."
}

func (d *channelData) accepts(target, sender string) bool {
	return communityUser(target) && target != sender && d.Timers.Incoming[target] && d.Prefs.allowed(target, sender, "reminders") && d.Prefs.allowed(sender, sender, "reminders")
}

func (d *channelData) shared(user, name string, args []string, now time.Time) string {
	target := strings.ToLower(strings.TrimPrefix(args[0], "@"))
	if !d.accepts(target, user) {
		return "Unavailable. The other profile must allow reminders and use -optin incoming."
	}
	note := args[len(args)-1]
	if !safeAwayNote(note) {
		return "Use plain text without mentions or links."
	}
	r := localReminder{User: target, Sender: user, OnChat: name == "nextchat", Note: note}
	if !r.OnChat {
		delay, ok := reminderDelay(args[1])
		if !ok {
			return "Choose a positive duration."
		}
		r.At = now.Add(delay)
	}
	return d.Timers.add(r)
}
