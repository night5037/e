package preview

import (
	"fmt"
	"strings"
	"time"
)

// annual reports only the requester's own totals unless a community recap
// was explicitly requested. A private profile can still read its own year.
func (a activityState) annual(user, year string, community bool, now time.Time) string {
	if !communityUser(user) || a.Days[user] == nil {
		return "Use -optin stats first."
	}
	if year == "" {
		year = now.UTC().Format("2006")
	}
	first, err := time.Parse("2006", year)
	if err != nil {
		return "Choose a four-digit year."
	}
	start, end, coverage := recapWindow(first, first.AddDate(1, 0, 0), now)
	if start == "" {
		return coverage
	}
	r := a.recapFor(user, community, start, end)
	label := "Personal YRG Wrapped"
	if community {
		label = "Community YRG Wrapped"
	}
	parts := r.summary(label+" • "+year+" UTC • local", coverage, community)
	if r.messages > 0 {
		byMonth := make(map[string]int)
		active, streak, longest := 0, 0, 0
		for d := first; d.Year() == first.Year(); d = d.AddDate(0, 0, 1) {
			n := r.byDay[d.Format(time.DateOnly)]
			if n == 0 {
				streak = 0
				continue
			}
			active++
			streak++
			longest = max(longest, streak)
			byMonth[d.Format("2006-01")] += n
		}
		if ranked := rankCounts(byMonth, 1); len(ranked) != 0 {
			month := ranked[0]
			parts = append(parts, fmt.Sprintf("chat days %d • longest streak %d days • busiest month %s (%d messages)", active, longest, month, byMonth[month]))
		}
	}
	return strings.Join(parts, " • ")
}
