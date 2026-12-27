package preview

import (
	"fmt"
	"strings"
	"time"
)

// recap contains counts only. A chat day contributes once even if both
// profiles were active. A command-only day is recorded but is not a chat day.
type recap struct {
	first, last                 string
	messages, offline, commands int
	contributors                int
	byDay                       map[string]int
}

func (a activityState) recapFor(user string, community bool, start, end string) recap {
	r := recap{byDay: make(map[string]int)}
	for who, days := range a.Days {
		if community {
			if !validUser(who) || !a.Listed[who] || !a.visible(user, who) {
				continue
			}
		} else if user != who {
			continue
		}
		contributed := false
		for day, row := range days {
			if day < start || day > end {
				continue
			}
			if _, err := time.Parse(time.DateOnly, day); err != nil {
				continue
			}
			commands := 0
			for _, n := range row.Commands {
				commands += n
			}
			if commands == 0 && row.Lines == 0 {
				continue
			}
			contributed = true
			if r.first == "" || day < r.first {
				r.first = day
			}
			r.last = max(r.last, day)
			r.commands += commands
			r.messages += row.Lines
			r.offline += row.Offline
			r.byDay[day] += row.Lines
		}
		if contributed {
			r.contributors++
		}
	}
	return r
}

// Window bounds include today and the previous 365 UTC dates, even if
// dormant profiles still have older rows awaiting their next write.
func recapWindow(first, next, now time.Time) (string, string, string) {
	now = now.UTC()
	from := first.Format(time.DateOnly)
	to := next.AddDate(0, 0, -1).Format(time.DateOnly)
	start := max(from, now.AddDate(0, 0, -365).Format(time.DateOnly))
	end := min(to, now.Format(time.DateOnly))
	if start > end {
		return "", "", "Outside the retained 366 UTC days."
	}
	if start != from || end != to {
		return start, end, "partial window " + start + " to " + end
	}
	return start, end, ""
}

func (r recap) summary(label, coverage string, community bool) []string {
	parts := []string{label}
	if coverage != "" {
		parts = append(parts, coverage)
	}
	if r.contributors == 0 {
		return append(parts, "No recorded activity in this window.")
	}
	if community {
		parts = append(parts, fmt.Sprintf("participating profiles %d", r.contributors))
	}
	parts = append(parts,
		fmt.Sprintf("recorded %s to %s • dates with activity %d", r.first, r.last, len(r.byDay)),
		fmt.Sprintf("%d messages (%d offline) • %d commands", r.messages, r.offline, r.commands))
	return parts
}

func (a activityState) monthly(user, month string, now time.Time) string {
	if !validUser(user) || a.Days[user] == nil {
		return "Use -optin stats first."
	}
	if month == "" {
		month = now.UTC().Format("2006-01")
	}
	first, err := time.Parse("2006-01", month)
	if err != nil {
		return "Choose a month in YYYY-MM format."
	}
	start, end, coverage := recapWindow(first, first.AddDate(0, 1, 0), now)
	if start == "" {
		return coverage
	}
	r := a.recapFor(user, true, start, end)
	parts := r.summary("Local YRG recap • "+month+" UTC", coverage, true)
	if ranked := rankCounts(r.byDay, len(r.byDay)); len(ranked) > 0 {
		day := ranked[0]
		parts = append(parts, fmt.Sprintf("chat days %d • busiest day %s (%d messages)", len(ranked), day, r.byDay[day]))
	}
	return strings.Join(parts, " • ")
}
