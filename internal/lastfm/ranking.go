package lastfm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type songKey struct{ artist, title string }
type playSample struct {
	at    time.Time
	plays int64
}
type position struct {
	label string
	plays int64
}

// Fit all ranks and counts before spending the remaining space on names.
func ranked(header string, rows []position) string { return rankedWithLinks(header, rows, "") }
func rankedWithLinks(header string, rows []position, suffix string) string {
	rows = rows[:min(15, len(rows))]
	format := func(width int) string {
		var b strings.Builder
		b.WriteString(header)
		for i, row := range rows {
			label := []rune(row.label)
			if len(label) > width {
				label = append(label[:width-1:width-1], '…')
			}
			fmt.Fprintf(&b, " %d. %s (%d)", i+1, string(label), row.plays)
		}
		return b.String()
	}
	for width := 65; width >= 2; width-- {
		if s := format(width) + suffix; utf8.RuneCountInString(s) <= 450 {
			return s
		}
	}
	return "Play totals are too long to display."
}

func (c *Client) topList(ctx context.Context, id string, p *profile, name, value string) string {
	per := period(value)
	if value == "" {
		per = "overall"
	}
	if per == "" {
		return "Choose overall, 7d, 30d or 90d."
	}
	var rows []position
	kind := "songs"
	if name == "topartists" {
		kind = "artists"
		if msg, _ := c.artists(ctx, id, p, per); !strings.HasPrefix(msg, "Loaded") {
			return "Could not load the Last.fm artist chart."
		}
		c.mu.Lock()
		chart := p.charts[per]
		c.mu.Unlock()
		for _, a := range chart.rows {
			n, _ := a.Playcount.Int64()
			if n > 0 {
				rows = append(rows, position{short(a.Name), n})
			}
		}
	} else {
		var data response
		if !c.request(ctx, "user.getTopTracks", url.Values{"user": {p.name}, "period": {per}, "limit": {"15"}}, false, &data) || data.Toptracks.Track == nil {
			return "Could not load the Last.fm song chart."
		}
		for _, t := range data.Toptracks.Track {
			n, e := t.Playcount.Int64()
			if e == nil && n > 0 && short(t.Name) != "" {
				rows = append(rows, position{short(t.Name) + " — " + short(t.Artist.Name), n})
			}
		}
	}
	c.mu.Lock()
	same := c.users[id] == p
	c.mu.Unlock()
	if !same {
		return "Last.fm selection changed. Retry."
	}
	if len(rows) == 0 {
		return "No recorded " + kind + " for this period."
	}
	if per == "overall" {
		per = "all time"
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].plays > rows[j].plays })
	return ranked(p.name+" • Top "+kind+" • "+per, rows)
}

func (c *Client) selection(ctx context.Context, p *profile, q string) (songKey, string) {
	var k songKey
	if q == "" {
		if p == nil {
			return k, "Link with ?linkfm username or use ?wk artist name."
		}
		var recent response
		if !c.request(ctx, "user.getRecentTracks", url.Values{"user": {p.name}, "limit": {"1"}}, false, &recent) || len(recent.Recenttracks.Track) == 0 {
			return k, "No recent song found. Try ?wk artist / song."
		}
		t := recent.Recenttracks.Track[0]
		k = songKey{t.Artist.Text, t.Name}
		if k.artist == "" {
			k.artist = t.Artist.Name
		}
	} else {
		k.artist = q
		for _, sep := range []string{" / ", " by ", " — ", " - "} {
			if i := strings.Index(q, sep); i > 0 && i+len(sep) < len(q) {
				k.artist, k.title = q[:i], q[i+len(sep):]
				if sep == " by " {
					k.artist, k.title = k.title, k.artist
				}
				break
			}
		}
	}
	if strings.TrimSpace(k.artist) == "" || q == "" && k.title == "" || len(k.artist)+len(k.title) > 360 || strings.ContainsAny(q, "@|") {
		return songKey{}, "Try ?wk artist or ?wk artist / song."
	}
	return k, ""
}

func (c *Client) count(ctx context.Context, p *profile, k songKey) (int64, bool) {
	method := "artist.getInfo"
	q := url.Values{"artist": {k.artist}, "username": {p.name}, "autocorrect": {"0"}}
	if k.title != "" {
		method = "track.getInfo"
		q.Set("track", k.title)
	}
	// Ignore unrelated biography, tag and similar-artist fields. Those can be
	// absent or have a different shape depending on the requested artist.
	var data struct {
		Artist struct {
			Name          string
			Userplaycount json.Number
			Stats         struct{ Userplaycount json.Number }
		}
		Track struct {
			Name          string
			Userplaycount json.Number
			Artist        struct{ Name string }
		}
	}
	if !c.request(ctx, method, q, false, &data) {
		return 0, false
	}
	var count json.Number
	if k.title != "" {
		if !strings.EqualFold(data.Track.Artist.Name, k.artist) || !strings.EqualFold(data.Track.Name, k.title) {
			return 0, false
		}
		count = data.Track.Userplaycount
	} else {
		if !strings.EqualFold(data.Artist.Name, k.artist) {
			return 0, false
		}
		count = data.Artist.Stats.Userplaycount
		if count == "" {
			count = data.Artist.Userplaycount
		}
	}
	n, e := count.Int64()
	return n, e == nil && n >= 0
}

func (c *Client) whoKnows(ctx context.Context, user, q string) string {
	c.mu.Lock()
	if c.ranking {
		c.mu.Unlock()
		return "A Last.fm ranking is running. Try again shortly."
	}
	c.ranking = true
	me := c.users[user]
	spotify := me != nil && me.spotify
	c.mu.Unlock()
	defer func() { c.mu.Lock(); c.ranking = false; c.mu.Unlock() }()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	k, msg := c.selection(ctx, me, q)
	if msg != "" {
		return msg
	}
	var link links
	done := make(chan struct{})
	go func() { defer close(done); link = c.catalog.resolve(ctx, k, spotify) }()
	key := songKey{strings.ToLower(k.artist), strings.ToLower(k.title)}
	type listener struct {
		id     string
		p      *profile
		sample playSample
	}
	var all []listener
	c.mu.Lock()
	for id, p := range c.users {
		if p.share && p.name != "" {
			all = append(all, listener{id, p, p.counts[key]})
		}
	}
	c.mu.Unlock()
	visible := func(id string) bool { return c.Visible == nil || c.Visible(ctx, user, id) }
	// Pick one consistent Twitch login for each shared Last.fm profile before
	// sorting by cache age. A duplicate must not trigger additional requests.
	sort.Slice(all, func(i, j int) bool { return all[i].id < all[j].id })
	seen := map[string]bool{}
	unique := all[:0]
	for _, v := range all {
		account := strings.ToLower(v.p.name)
		if seen[account] || !visible(v.id) {
			continue
		}
		seen[account] = true
		unique = append(unique, v)
	}
	all = unique
	// Sort oldest first so additional runs fill gaps in large sessions.
	sort.Slice(all, func(i, j int) bool {
		if all[i].sample.at.Equal(all[j].sample.at) {
			return all[i].id < all[j].id
		}
		return all[i].sample.at.Before(all[j].sample.at)
	})
	tick := time.NewTicker(260 * time.Millisecond)
	defer tick.Stop()
	start := time.Now()

	calls := 0
	for _, v := range all {
		if calls >= 32 || ctx.Err() != nil || time.Since(start) > 7*time.Second {
			break
		}

		if fresh(v.sample.at, start) || !visible(v.id) {
			continue
		}

		if calls > 0 {
			select {
			case <-ctx.Done():
			case <-tick.C:
			}
		}
		calls++
		request, stop := context.WithTimeout(ctx, 2500*time.Millisecond)
		n, ok := c.count(request, v.p, k)
		stop()
		if !ok {
			continue
		}
		c.mu.Lock()
		if c.users[v.id] == v.p {
			if v.p.counts == nil {
				v.p.counts = map[songKey]playSample{}
			}
			if len(v.p.counts) >= 32 {
				for old := range v.p.counts {
					delete(v.p.counts, old)
					break
				}
			}
			v.p.counts[key] = playSample{time.Now(), n}
		}
		c.mu.Unlock()
	}
	var rows []position
	checked, total := 0, 0
	for _, v := range all {
		if !visible(v.id) {
			continue
		}
		c.mu.Lock()
		p := c.users[v.id]
		if p != v.p || !p.share {
			c.mu.Unlock()
			continue
		}
		sample := p.counts[key]
		c.mu.Unlock()
		total++
		if !fresh(sample.at, time.Now()) {
			continue
		}
		checked++
		if sample.plays > 0 {
			label := p.login
			if label == "" {
				label = p.name
			}
			rows = append(rows, position{label, sample.plays})
		}
	}
	if total == 0 {
		return "No participating Last.fm listeners yet. Use ?linkfm username."
	}
	if checked == 0 {
		return "Last.fm returned no verified counts. Check the spelling or retry."
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].plays == rows[j].plays {
			return rows[i].label < rows[j].label
		}
		return rows[i].plays > rows[j].plays
	})
	header := "Who knows " + short(k.artist)
	if k.title != "" {
		header = fmt.Sprintf("Who knows %q by %s", short(k.title), short(k.artist))
	}
	header += " • all time"
	if checked < total {
		header += " • partial " + strconv.Itoa(checked) + "/" + strconv.Itoa(total)
	}
	<-done
	suffix := link.render(k.title != "", false, "")
	base := ranked(header+" •", rows)
	if utf8.RuneCountInString(base+suffix) > 450 {
		suffix = link.render(k.title != "", true, "")
	}
	if k.title != "" && utf8.RuneCountInString(base+suffix) > 450 {
		suffix = " ● Song + artist: " + saveLink(link.song+"\n"+link.artist)
	}
	if len(rows) == 0 {
		return header + " • No plays recorded." + suffix
	}
	return rankedWithLinks(header+" •", rows, suffix)
}
