package preview

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

type dayTotals struct {
	Lines, Offline int
	Commands       map[string]int
}
type activityState struct {
	Listed map[string]bool
	Days   map[string]map[string]dayTotals
	Blocks map[preferenceKey]bool
}

func (a *activityState) forget(user string) {
	delete(a.Days, user)
	delete(a.Listed, user)
	for k := range a.Blocks {
		if k.target == user {
			delete(a.Blocks, k)
		}
	}
}
func (a *activityState) preference(user, name string, args []string) (string, bool) {
	if len(args) == 0 {
		return "", false
	}
	group := strings.ToLower(args[len(args)-1])
	if group == "leaderboard" {
		if name == "optout" {
			delete(a.Listed, user)
			return "Removed from activity rankings and recaps. Your private stats were kept.", true
		}
		if name != "optin" {
			return "Use ~block @guest stats to restrict access.", true
		}
		if a.Days[user] == nil {
			return "Use ~optin stats first.", true
		}
		if a.Listed == nil {
			a.Listed = map[string]bool{}
		}
		a.Listed[user] = true
		return "Joined local activity rankings and recaps. Your counts are visible to unblocked participants.", true
	}
	if group != "stats" && group != "all" {
		return "", false
	}
	specific := group == "stats"
	switch name {
	case "optin":
		if !specific {
			return "", false
		}
		if a.Days == nil {
			a.Days = map[string]map[string]dayTotals{}
		}
		if a.Days[user] == nil {
			a.Days[user] = map[string]dayTotals{}
		}
		return "Stats enabled. Use ~optin leaderboard separately for rankings and recaps.", true
	case "optout":
		delete(a.Days, user)
		delete(a.Listed, user)
		return "Stats disabled and counts deleted.", specific
	case "block", "unblock":
		other := strings.ToLower(strings.TrimPrefix(args[0], "@"))
		if !validUser(other) || user == other {
			return "Choose the other test profile.", true
		}
		k := preferenceKey{user, other}
		if name == "block" {
			if a.Blocks == nil {
				a.Blocks = map[preferenceKey]bool{}
			}
			a.Blocks[k] = true
			return "Blocked for stats.", specific
		}
		delete(a.Blocks, k)
		return "Unblocked for stats.", specific
	}
	return "", false
}
func (a activityState) visible(user, other string) bool {
	return a.Days[other] != nil && !a.Blocks[preferenceKey{user, other}] && !a.Blocks[preferenceKey{other, user}]
}
func (s *Session) count(user, cmd string, now time.Time) {
	if s.data.Activity.Days[user] == nil || s.data.Controls.Disabled[s.data.Controls.mode()+"/stats"] {
		return
	}
	// Accounting is optional. A failed counter write must not prompt a retry
	// of a command whose primary action already committed.
	_ = s.update(func(d *channelData) {
		days := d.Activity.Days[user]
		key := now.UTC().Format(time.DateOnly)
		cutoff := now.UTC().AddDate(0, 0, -365).Format(time.DateOnly)
		for date := range days {
			if date < cutoff {
				delete(days, date)
			}
		}
		row := days[key]
		if cmd == "" {
			row.Lines++
			if !d.Controls.Online {
				row.Offline++
			}
		} else {
			if row.Commands == nil {
				row.Commands = map[string]int{}
			}
			row.Commands[cmd]++
		}
		days[key] = row
	})
}

type totals struct {
	first, last                         string
	commandCount                        int
	lines, offline, active, offlineDays int
	commands                            map[string]int
}

func (a activityState) sum(user, from, to string) totals {
	t := totals{commands: map[string]int{}}
	for day, row := range a.Days[user] {
		if day < from || day > to {
			continue
		}
		if row.Lines > 0 || len(row.Commands) > 0 {
			if t.first == "" || day < t.first {
				t.first = day
			}
			t.last = max(t.last, day)
		}
		t.lines += row.Lines
		t.offline += row.Offline
		if row.Lines > 0 {
			t.active++
		}
		if row.Offline > 0 {
			t.offlineDays++
		}
		for k, n := range row.Commands {
			t.commands[k] += n
			t.commandCount += n
		}
	}
	return t
}
func rankCounts(counts map[string]int, limit int) []string {
	var keys []string
	for k, n := range counts {
		if n > 0 {
			keys = append(keys, k)
		}
	}
	slices.SortFunc(keys, func(a, b string) int {
		if counts[a] == counts[b] {
			return strings.Compare(a, b)
		}
		return counts[b] - counts[a]
	})
	return keys[:min(limit, len(keys))]
}

func (a activityState) lookup(user, name string, args []string, now time.Time) string {
	if a.Days[user] == nil {
		return "Use ~optin stats to count local activity."
	}
	now = now.UTC()
	target := user
	if len(args) > 0 && strings.HasPrefix(args[0], "@") {
		target = strings.ToLower(args[0][1:])
		args = args[1:]
	}
	if !a.visible(user, target) || target != user && (!a.Listed[user] || !a.Listed[target]) {
		return "No shared stats."
	}
	period := "30d"
	if len(args) > 0 {
		period = strings.ToLower(args[0])
	}
	if name == "offlinerscore" {
		period = "all"
	}
	if name == "wrapped" {
		period = "all"
	}
	n := map[string]int{"1d": 1, "7d": 7, "30d": 30, "90d": 90, "all": 366}[period]
	if n == 0 {
		return "Choose 1d, 7d, 30d, 90d or all."
	}
	start := now.AddDate(0, 0, 1-n).Format(time.DateOnly)
	end := now.Format(time.DateOnly)
	if name == "wrapped" {
		year := now.Format("2006")
		if len(args) > 0 {
			year = args[0]
		}
		start = max(start, year+"-01-01")
		end = min(end, year+"-12-31")
		if start > end {
			return "Year outside retained history."
		}
	}
	t := a.sum(target, start, end)
	label := "Local • " + start + " to " + end + " UTC • "
	switch name {
	case "linecount":
		return label + fmt.Sprintf("%s • %d messages", target, t.lines)
	case "offlinerscore":
		if t.lines == 0 {
			return "No eligible local messages."
		}
		return label + fmt.Sprintf("%s • %.1f%% offline (%d/%d)", target, 100*float64(t.offline)/float64(t.lines), t.offline, t.lines)
	case "activity":
		if t.first == "" {
			return label + "No recorded activity."
		}
		return label + fmt.Sprintf("recorded %s to %s • %d messages • %d offline • %d live • %d chat days • %d commands", t.first, t.last, t.lines, t.offline, t.lines-t.offline, t.active, t.commandCount)
	case "wrapped":
		if t.active == 0 {
			return label + "No recorded activity."
		}
		return label + fmt.Sprintf("%d messages • %d offline • %d active days • %.1f messages/active day", t.lines, t.offline, t.active, float64(t.lines)/float64(t.active))
	case "streak":
		streak := 0
		for streak < 366 && a.Days[user][now.AddDate(0, 0, -streak).Format(time.DateOnly)].Lines > 0 {
			streak++
		}
		return fmt.Sprintf("Local streak • %d consecutive UTC days ending today", streak)
	case "commandstats":
		var top []string
		for _, key := range rankCounts(t.commands, 3) {
			top = append(top, fmt.Sprintf("~%s %d", key, t.commands[key]))
		}
		if len(top) == 0 {
			return label + "No recorded commands."
		}
		return label + strings.Join(top, " • ")
	}
	if !a.Listed[user] {
		return "Use ~optin leaderboard to participate in rankings."
	}
	counts := map[string]int{}
	unit := "messages"
	for who := range a.Days {
		if !a.Listed[who] || !a.visible(user, who) {
			continue
		}
		totals := a.sum(who, start, end)
		counts[who] = totals.lines
		if name == "offliners" {
			counts[who] = totals.offlineDays
			unit = "offline days"
		}
	}
	ranked := rankCounts(counts, 5)
	if len(ranked) == 0 || name == "myrank" && counts[user] == 0 {
		return label + "No ranked activity."
	}
	var top []string
	for i, who := range ranked {
		rank := 1
		for _, other := range ranked[:i] {
			if counts[other] > counts[who] {
				rank++
			}
		}
		if name == "myrank" && who != user {
			continue
		}
		top = append(top, fmt.Sprintf("#%d %s %d", rank, who, counts[who]))
	}
	return label + unit + " • " + strings.Join(top, " • ")
}
