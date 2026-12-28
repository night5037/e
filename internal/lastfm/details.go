package lastfm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type detail struct {
	at                                 time.Time
	key, plays, current, tags, similar string
	rows                               []string
}
type recording struct {
	Name   string
	Artist struct {
		Name string
		Text string `json:"#text"`
	}
	Attr      struct{ NowPlaying string } `json:"@attr"`
	Date      struct{ UTS string }
	Playcount json.Number
}
type info struct {
	Name          string
	Userplaycount json.Number
	Stats         struct{ Userplaycount json.Number }
	Similar       struct{ Artist []entry }
	Tags          struct{ Tag []entry }
}
type response struct {
	Recenttracks struct {
		Track []recording
		Attr  struct{ Total json.Number } `json:"@attr"`
	}
	Toptracks     struct{ Track []recording }
	Topalbums     struct{ Album []recording }
	Artist, Track info
}

func names(rows []entry) string {
	var labels []string
	for _, v := range rows {
		if label := short(v.Name); label != "" {
			labels = append(labels, label)
		}
		if len(labels) == 3 {
			break
		}
	}
	if len(labels) == 0 {
		return "No results returned."
	}
	return strings.Join(labels, ", ")
}
func number(n json.Number) string {
	v, e := n.Int64()
	if e != nil || v < 0 {
		return ""
	}
	return strconv.FormatInt(v, 10)
}
func (c *Client) fetchDetail(ctx context.Context, user string, p *profile, action, value string) (string, string) {
	if p.name == "" {
		return "Link your profile first.", ""
	}
	q := url.Values{"user": {p.name}}
	method := "user.getRecentTracks"
	key := ""
	switch action {
	case "recent", "week":
		q.Set("limit", "5")
		if action == "week" {
			at := time.Now().UTC()
			q.Set("from", strconv.FormatInt(at.Add(-7*24*time.Hour).Unix(), 10))
			q.Set("to", strconv.FormatInt(at.Unix(), 10))
		}
	case "tracks", "albums":
		key = period(value)
		if key == "" {
			return "Choose a listening period.", ""
		}
		q.Set("period", key)
		q.Set("limit", "3")
		method = "user.getTopTracks"
		if action == "albums" {
			method = "user.getTopAlbums"
		}
	case "artist", "track":
		a := clean(value)
		if a == "" || len(a) > 300 {
			return "Enter an artist or artist / track.", ""
		}
		key = strings.ToLower(a)
		method = "artist.getInfo"
		q.Del("user")
		q.Set("username", p.name)
		if action == "track" {
			var track string
			var ok bool
			a, track, ok = strings.Cut(a, " / ")
			if !ok || a == "" || track == "" {
				return "Enter artist / track.", ""
			}
			method = "track.getInfo"
			q.Set("track", track)
		}
		q.Set("artist", a)
	}
	var result response
	if !c.request(ctx, method, q, false, &result) {
		return failed, ""
	}
	d := detail{at: time.Now(), key: key}
	switch action {
	case "recent", "week":
		d.plays = number(result.Recenttracks.Attr.Total)
		if d.plays == "" {
			return failed, ""
		}
		for _, v := range result.Recenttracks.Track {
			if v.Name == "" || v.Artist.Text == "" {
				continue
			}
			label := short(v.Artist.Text) + " — " + short(v.Name)
			if v.Attr.NowPlaying == "true" {
				d.current = label
			} else if v.Date.UTS != "" {
				d.rows = append(d.rows, label)
			}
		}
	case "tracks", "albums":
		rows := result.Toptracks.Track
		if action == "albums" {
			rows = result.Topalbums.Album
		}
		if rows == nil {
			return failed, ""
		}
		for _, v := range rows[:min(len(rows), 3)] {
			if v.Name != "" {
				d.rows = append(d.rows, short(v.Artist.Name)+" — "+short(v.Name))
			}
		}
	case "artist", "track":
		v := result.Artist
		if action == "track" {
			v = result.Track
		}
		if v.Name == "" {
			return failed, ""
		}
		d.plays = number(v.Userplaycount)
		if d.plays == "" && action == "artist" {
			d.plays = number(v.Stats.Userplaycount)
		}
		d.similar = names(v.Similar.Artist)
		d.tags = names(v.Tags.Tag)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.users[user] != p {
		return "Cancelled.", ""
	}
	if p.details == nil {
		p.details = map[string]detail{}
	}
	p.details[action] = d
	return "Refreshed " + action + " for @" + user + ".", ""
}
func (c *Client) detailLookup(user, target, name string, args []string, now time.Time, blocked bool) string {
	action := map[string]string{"song": "recent", "recenttracks": "recent", "scrobbles": "recent", "weekplays": "week", "toptracks": "tracks", "topalbums": "albums", "trackplays": "track", "plays": "artist", "whoknows": "artist", "similarartists": "artist", "artisttags": "artist"}[name]
	key := ""
	switch action {
	case "tracks", "albums":
		if len(args) > 0 {
			key = args[0]
		}
		key = period(key)
	case "track", "artist":
		key = strings.ToLower(clean(strings.Join(args, " / ")))
	}
	d := c.users[target].details[action]
	if !fresh(d.at, now) || d.key != key {
		return "Refresh " + action + " in Last.fm for this selection."
	}
	switch name {
	case "song":
		if d.current != "" {
			return "Playing at refresh • " + d.current
		}
		if len(d.rows) > 0 {
			return "Last played • " + d.rows[0]
		}
	case "recenttracks":
		n := 3
		if len(args) > 0 {
			n, _ = strconv.Atoi(args[0])
		}
		if n < 1 || n > 3 {
			return "Choose 1 to 3."
		}
		if len(d.rows) > 0 {
			return strings.Join(d.rows[:min(n, len(d.rows))], " • ")
		}
	case "scrobbles":
		return d.plays + " total scrobbles"
	case "weekplays":
		return d.plays + " scrobbles in 7 days at refresh"
	case "toptracks", "topalbums":
		if len(d.rows) > 0 {
			return key + " • " + strings.Join(d.rows, " • ")
		}
	case "plays", "trackplays":
		if d.plays != "" {
			return short(d.key) + " • " + d.plays + " plays"
		}
	case "similarartists":
		return d.similar
	case "artisttags":
		return d.tags
	case "whoknows":
		if blocked || !c.users[user].share {
			return "Enable music sharing to participate."
		}
		type score struct {
			who string
			n   int64
		}
		var scores []score
		for _, who := range []string{"guest", "you"} {
			other := c.users[who]
			if other == nil || !other.share {
				continue
			}
			a := other.details["artist"]
			if !fresh(a.at, now) || a.key != key || a.plays == "" {
				continue
			}
			v, e := strconv.ParseInt(a.plays, 10, 64)
			if e == nil {
				scores = append(scores, score{who, v})
			}
		}
		if len(scores) == 2 && scores[0].n < scores[1].n {
			scores[0], scores[1] = scores[1], scores[0]
		}
		var labels []string
		for i, row := range scores {
			rank := i + 1
			if row.n == scores[0].n {
				rank = 1
			}
			labels = append(labels, fmt.Sprintf("#%d %s %d", rank, row.who, row.n))
		}
		if len(labels) > 0 {
			return short(key) + " • refreshed volunteers • " + strings.Join(labels, ", ")
		}
	}
	return "No listening data returned."
}
