package lastfm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type entry struct {
	Name      string
	Playcount json.Number
}
type chart struct {
	at   time.Time
	rows []entry
}

func clean(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == '@' {
			return ' '
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}
func short(s string) string { r := []rune(clean(s)); return string(r[:min(len(r), 65)]) }
func period(key string) string {
	switch strings.ToLower(key) {
	case "7day", "7d":
		return "7day"
	case "1month", "30d":
		return "1month"
	case "", "3month", "90d":
		return "3month"
	case "6month", "12month", "overall":
		return strings.ToLower(key)
	}
	return ""
}
func (c *Client) artists(ctx context.Context, user string, p *profile, value string) (string, string) {
	per := period(value)
	if per == "" || p.name == "" {
		return "Link first and select a period.", ""
	}
	var result struct{ TopArtists struct{ Artist []entry } }
	if !c.request(ctx, "user.getTopArtists", url.Values{"user": {p.name}, "period": {per}, "limit": {"50"}}, false, &result) || result.TopArtists.Artist == nil || len(result.TopArtists.Artist) > 50 {
		return failed, ""
	}
	rows := result.TopArtists.Artist
	for i, r := range rows {
		n, e := strconv.ParseInt(string(r.Playcount), 10, 64)
		if e != nil || n < 0 || clean(r.Name) == "" {
			return failed, ""
		}
		rows[i].Name = clean(r.Name)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if p != c.users[user] {
		return "Cancelled.", ""
	}
	if p.charts == nil {
		p.charts = map[string]chart{}
	}
	p.charts[per] = chart{time.Now(), rows}
	return fmt.Sprintf("Loaded %d artists for @%s • %s.", len(rows), user, per), ""
}
func fresh(at, now time.Time) bool {
	return !at.IsZero() && !now.Before(at) && now.Sub(at) < 15*time.Minute
}
func overlap(a, b []entry) string {
	all := map[string]bool{}
	both := map[string]bool{}
	for _, e := range a {
		all[strings.ToLower(e.Name)] = true
	}
	for _, e := range b {
		k := strings.ToLower(e.Name)
		if all[k] {
			both[k] = true
		}
	}
	for _, e := range b {
		all[strings.ToLower(e.Name)] = true
	}
	if len(a) == 0 || len(b) == 0 {
		return "Insufficient listening history."
	}
	return fmt.Sprintf("%d shared / %d distinct • %.1f%%", len(both), len(all), 100*float64(len(both))/float64(len(all)))
}
func (c *Client) listen(user, name string, args []string, now time.Time, blocked bool) string {
	p := c.users[user]
	if p == nil || p.name == "" {
		return "Use ~linkfm first."
	}
	target := user
	if n := len(args); n > 0 && strings.HasPrefix(args[n-1], "@") {
		target = strings.ToLower(args[n-1][1:])
		args = args[:n-1]
	}
	if name == "topcompat" {
		target = "guest"
		if user == "guest" {
			target = "you"
		}
	}
	q := c.users[target]
	if target != user && (blocked || q == nil || !p.share || !q.share) {
		return "Both profiles must volunteer to share music."
	}
	if name != "topartists" && name != "compat" && name != "topcompat" {
		return c.detailLookup(user, target, name, args, now, blocked)
	}
	per := "3month"
	if len(args) > 0 {
		per = period(args[0])
	}
	if per == "" {
		return "Choose 7day, 1month, 3month, 6month, 12month or overall."
	}
	a, b := p.charts[per], q.charts[per]
	if !fresh(b.at, now) {
		return "Refresh top artists for @" + target + " • " + per
	}
	if name == "topartists" {
		var list []string
		for _, e := range b.rows[:min(3, len(b.rows))] {
			list = append(list, short(e.Name)+" ("+string(e.Playcount)+")")
		}
		if len(list) == 0 {
			return "No artists in this period."
		}
		return per + " • " + strings.Join(list, ", ")
	}
	if target == user {
		return "Choose the other profile."
	}
	if !fresh(a.at, now) {
		return "Refresh your top artists • " + per
	}
	if !slices.Contains([]string{"compat", "topcompat"}, name) {
		return "Unsupported comparison."
	}
	return target + " • Last.fm " + per + " • top 50 artist names • " + overlap(a.rows, b.rows)
}
