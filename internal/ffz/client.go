// Package ffz caches public FrankerFaceZ metadata for the configured Twitch channel.
package ffz

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	channelURL = "https://api.frankerfacez.com/v1/room/id/36926489"
	globalURL  = "https://api.frankerfacez.com/v1/set/global"
	ttl        = 15 * time.Minute
)

var (
	ErrInvalid     = errors.New("FrankerFaceZ supports yourragegaming and global only.")
	ErrBusy        = errors.New("FrankerFaceZ refresh in progress or rate limited. Try later.")
	ErrUnavailable = errors.New("FrankerFaceZ metadata unavailable.")
)

type Entry struct {
	Name, ID, URL string
	Animated      bool
}

type snapshot struct {
	at      time.Time
	entries []Entry
	missing bool
}
type Client struct {
	mu              sync.Mutex
	http            *http.Client
	channel, global snapshot
	retry           time.Time
	busy            bool
}

func New() *Client {
	return &Client{http: &http.Client{Timeout: 3500 * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

type emote struct {
	ID             int64
	Name           string
	Hidden         bool
	Status         *int
	URLs, Animated map[string]string
}

// Accept only a documented static or animated image from the FFZ CDN.
// Never follow provider-supplied destinations or fetch the image itself.
func (m emote) entry() (Entry, bool) {
	if m.ID <= 0 || !validName(m.Name) {
		return Entry{}, false
	}
	id := strconv.FormatInt(m.ID, 10)
	for _, animated := range []bool{true, false} {
		images := m.URLs
		root := "https://cdn.frankerfacez.com/emote/" + id + "/"
		if animated {
			images = m.Animated
			root += "animated/"
		}
		for _, size := range []string{"4", "2", "1"} {
			uri := images[size]
			if strings.HasPrefix(uri, "//") {
				uri = "https:" + uri
			}
			if uri == root+size {
				return Entry{Name: m.Name, ID: id, URL: uri, Animated: animated}, true
			}
		}
	}
	return Entry{}, false
}

func validName(v string) bool {
	return v != "" && utf8.ValidString(v) && utf8.RuneCountInString(v) <= 100 && !strings.ContainsAny(v, "<>@") && strings.IndexFunc(v, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) < 0
}

// Extra sets can be limited to particular users. Only default sets or
// the channel's own primary set are eligible.
func decode(raw []byte, global bool) (snapshot, bool) {
	var data struct {
		Room struct {
			Set      int64
			TwitchID json.Number `json:"twitch_id"`
			ID       string
		}
		Default []int64 `json:"default_sets"`
		Sets    map[string]struct{ Emoticons []emote }
	}
	if json.Unmarshal(raw, &data) != nil || data.Sets == nil {
		return snapshot{}, false
	}
	ids := data.Default
	if !global {
		if string(data.Room.TwitchID) != "36926489" || data.Room.ID != "" && !strings.EqualFold(data.Room.ID, "yourragegaming") {
			return snapshot{}, false
		}
		ids = []int64{data.Room.Set}
	}
	if len(ids) == 0 {
		return snapshot{}, false
	}
	seen := map[int64]bool{}
	result := snapshot{entries: []Entry{}}
	for _, id := range ids {
		set, ok := data.Sets[strconv.FormatInt(id, 10)]
		if !ok || id <= 0 || set.Emoticons == nil {
			return snapshot{}, false
		}
		for _, m := range set.Emoticons {
			if m.Hidden || m.Status != nil && *m.Status != 1 || seen[m.ID] {
				continue
			}
			e, ok := m.entry()
			if !ok {
				return snapshot{}, false
			}
			seen[m.ID] = true
			result.entries = append(result.entries, e)
		}
	}
	return result, true
}

func (c *Client) fetch(ctx context.Context, global bool, now time.Time) (snapshot, bool) {
	endpoint := channelURL
	if global {
		endpoint = globalURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return snapshot{}, false
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "RageGPT/1 (public emote metadata)")
	resp, err := c.http.Do(req)
	if err != nil {
		return snapshot{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		seconds, err := strconv.ParseInt(resp.Header.Get("Retry-After"), 10, 32)
		if err != nil || seconds < 1 {
			seconds = 60
		}
		c.mu.Lock()
		if until := now.Add(time.Duration(seconds) * time.Second); until.After(c.retry) {
			c.retry = until
		}
		c.mu.Unlock()
	}
	if !global && resp.StatusCode == http.StatusNotFound {
		return snapshot{at: now, missing: true}, true
	}
	if resp.StatusCode != http.StatusOK {
		return snapshot{}, false
	}
	const limit = 2 << 20
	raw, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(raw) > limit {
		return snapshot{}, false
	}
	result, ok := decode(raw, global)
	result.at = now
	return result, ok
}

func (c *Client) Refresh(ctx context.Context, key string) (time.Time, error) {
	key = strings.ToLower(key)
	if key != "" && key != "yourragegaming" && key != "global" {
		return time.Time{}, ErrInvalid
	}
	onlyGlobal := key == "global"
	now := time.Now().UTC()
	c.mu.Lock()
	needChannel := !onlyGlobal && now.Sub(c.channel.at) >= 5*time.Minute
	needGlobal := now.Sub(c.global.at) >= 5*time.Minute
	if !needChannel && !needGlobal {
		at := c.channel.at
		if onlyGlobal {
			at = c.global.at
		}
		c.mu.Unlock()
		return at, nil
	}
	if c.busy || now.Before(c.retry) {
		c.mu.Unlock()
		return time.Time{}, ErrBusy
	}
	c.busy = true
	c.retry = now.Add(5 * time.Second)
	c.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 3500*time.Millisecond)
	defer cancel()
	var channel, global snapshot
	var gotChannel, gotGlobal bool
	var wg sync.WaitGroup
	if needChannel {
		wg.Go(func() { channel, gotChannel = c.fetch(ctx, false, now) })
	}
	if needGlobal {
		wg.Go(func() { global, gotGlobal = c.fetch(ctx, true, now) })
	}
	wg.Wait()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.busy = false
	if gotChannel {
		c.channel = channel
	}
	if gotGlobal {
		c.global = global
	}
	if onlyGlobal {
		if !gotGlobal {
			return time.Time{}, ErrUnavailable
		}
		return c.global.at, nil
	}
	if needChannel && !gotChannel {
		return time.Time{}, ErrUnavailable
	}
	return c.channel.at, nil
}

func (c *Client) read(now time.Time, global bool) (snapshot, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.channel
	if global {
		s = c.global
	}
	return s, !s.at.IsZero() && !now.Before(s.at) && now.Sub(s.at) <= ttl
}

func (c *Client) Entries(now time.Time, global bool) []Entry {
	s, ok := c.read(now, global)
	if !ok || s.missing {
		return nil
	}
	return slices.Clone(s.entries)
}

func (c *Client) Lookup(name string, args []string, now time.Time) string {
	if name != "ffz" || len(args) > 1 || len(args) == 1 && !strings.EqualFold(args[0], "yourragegaming") {
		return "FrankerFaceZ covers yourragegaming only."
	}
	s, ok := c.read(now, false)
	if !ok {
		return "Refresh FrankerFaceZ in the dashboard."
	}
	if s.missing {
		return "FrankerFaceZ has no channel record for yourragegaming."
	}
	if len(s.entries) == 0 {
		return "FrankerFaceZ • no visible primary emotes."
	}
	var names []string
	for _, e := range s.entries[:min(5, len(s.entries))] {
		names = append(names, e.Name)
	}
	return fmt.Sprintf("FrankerFaceZ • %d primary • %s • %s UTC", len(s.entries), strings.Join(names, ", "), s.at.Format("Jan 02 15:04"))
}
