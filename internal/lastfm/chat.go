package lastfm

import (
	"context"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Chat stores a public profile selection for an authenticated Twitch ID.
// It never represents a selection as proof of Last.fm account ownership.
func (c *Client) Chat(ctx context.Context, user, target, name string, args []string) string {
	if name == "unlinklastfm" {
		c.Unlink(user)
		return "Last.fm selection cleared."
	}
	if c.key == "" {
		return "Last.fm is waiting for the bot operator to configure an API key."
	}
	if name == "linklastfm" {
		if len(args) != 1 || !username.MatchString(args[0]) {
			return "Use ?linkfm username with a public Last.fm name."
		}
		var result struct{ User struct{ Name string } }
		if !c.request(ctx, "user.getInfo", url.Values{"user": {args[0]}}, false, &result) || !username.MatchString(result.User.Name) || !strings.EqualFold(result.User.Name, args[0]) {
			return "Could not find that Last.fm profile. Check the name and retry."
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		if len(c.users) >= 4096 && c.users[user] == nil {
			return "Music session full."
		}
		c.users[user] = &profile{name: result.User.Name, share: true}
		return "Linked public Last.fm profile " + result.User.Name + " for this session. Try ?song or ?unlinkfm."
	}
	if target == "" {
		target = user
	}
	if n := len(args); n > 0 && strings.HasPrefix(args[n-1], "@") {
		args = args[:n-1]
	}
	c.mu.Lock()
	p := c.users[target]
	me := c.users[user]
	c.mu.Unlock()
	if p == nil {
		return "No Last.fm profile linked. Use ?linkfm username."
	}
	value := strings.Join(args, " / ")
	if name == "topartists" || name == "compat" || name == "topcompat" {
		if name == "compat" && (me == nil || user == target) {
			return "Link with ?linkfm and choose a different participant."
		}
		if period(value) == "" {
			return "Choose 7d, 30d, 90d or overall."
		}
		if msg, _ := c.artists(ctx, target, p, value); msg == failed {
			return "Last.fm could not load the artist chart."
		}
		if name == "compat" {
			if msg, _ := c.artists(ctx, user, me, value); msg == failed {
				return "Last.fm could not load your chart."
			}
		}
	} else {
		action := map[string]string{"song": "recent", "scrobbles": "recent", "recenttracks": "recent", "plays": "artist", "artisttags": "artist", "similarartists": "artist", "whoknows": "artist", "weekplays": "week", "topalbums": "albums", "toptracks": "tracks", "trackplays": "track"}[name]
		if action == "" {
			return "Unknown music command."
		}
		if msg, _ := c.fetchDetail(ctx, target, p, action, value); !strings.HasPrefix(msg, "Refreshed") {
			return "Last.fm could not load that selection. Check the name or period."
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.users[target] != p {
		return "Last.fm selection changed. Retry."
	}
	now := time.Now()
	if name == "topcompat" || name == "whoknows" {
		type rank struct {
			name  string
			value int64
		}
		var rows []rank
		for _, other := range c.users {
			if !other.share {
				continue
			}
			if name == "topcompat" {
				if p == other {
					continue
				}
				a, b := p.charts[period(value)], other.charts[period(value)]
				if !fresh(b.at, now) || len(b.rows) == 0 || len(a.rows) == 0 {
					continue
				}
				var count int64
				for _, x := range a.rows {
					for _, y := range b.rows {
						if strings.EqualFold(x.Name, y.Name) {
							count++
							break
						}
					}
				}
				rows = append(rows, rank{other.name, count})
			} else {
				d := other.details["artist"]
				if !fresh(d.at, now) || !strings.EqualFold(d.key, clean(value)) {
					continue
				}
				if v, e := strconv.ParseInt(d.plays, 10, 64); e == nil {
					rows = append(rows, rank{other.name, v})
				}
			}
		}
		sort.Slice(rows, func(i, j int) bool { return rows[i].value > rows[j].value })
		if len(rows) == 0 {
			return "No recent matches. Other listeners can run ?topartists for that period."
		}
		label := "Recent artist plays"
		if name == "topcompat" {
			label = "Shared top artists among recent charts"
		}
		for _, x := range rows[:min(5, len(rows))] {
			label += fmt.Sprintf(" • %s (%d)", x.name, x.value)
		}
		return label
	}
	if name == "compat" {
		return p.name + " • " + overlap(me.charts[period(value)].rows, p.charts[period(value)].rows)
	}
	return p.name + " • " + c.listen(target, name, args, now, false)
}
