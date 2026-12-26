// Package bttv caches public BetterTTV metadata for the configured Twitch channel.
package bttv

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	channelURL = "https://api.betterttv.net/3/cached/users/twitch/36926489"
	globalURL  = "https://api.betterttv.net/3/cached/emotes/global"
	ttl        = 15 * time.Minute
)

var (
	ErrInvalid     = errors.New("BetterTTV supports yourragegaming and global only.")
	ErrBusy        = errors.New("BetterTTV refresh in progress or rate limited. Try later.")
	ErrUnavailable = errors.New("BetterTTV metadata unavailable.")
	emoteID        = regexp.MustCompile("^[0-9a-fA-F]{24}$")
)

type Entry struct {
	Name, ID, URL string
	Animated      bool
}

type snapshot struct {
	at      time.Time
	entries []Entry
	owned   int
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
	ID, Code string
	Animated bool
}

func validName(v string) bool {
	return v != "" && utf8.ValidString(v) && utf8.RuneCountInString(v) <= 100 && !strings.ContainsAny(v, "<>@") && strings.IndexFunc(v, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) < 0
}
func decode(raw []byte, global bool) (snapshot, bool) {
	var owned, shared []emote
	if global {
		if json.Unmarshal(raw, &owned) != nil || owned == nil {
			return snapshot{}, false
		}
	} else {
		var data struct{ ChannelEmotes, SharedEmotes []emote }
		if json.Unmarshal(raw, &data) != nil || data.ChannelEmotes == nil || data.SharedEmotes == nil {
			return snapshot{}, false
		}
		owned, shared = data.ChannelEmotes, data.SharedEmotes
	}
	result := snapshot{entries: make([]Entry, 0, len(owned)+len(shared))}
	seen := map[string]bool{}
	for index, list := range [][]emote{owned, shared} {
		for _, m := range list {
			if !emoteID.MatchString(m.ID) || !validName(m.Code) {
				return snapshot{}, false
			}
			if seen[m.ID] {
				continue
			}
			seen[m.ID] = true
			if index == 0 {
				result.owned++
			}
			result.entries = append(result.entries, Entry{Name: m.Code, ID: m.ID, Animated: m.Animated, URL: "https://cdn.betterttv.net/emote/" + m.ID + "/3x.webp"})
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
	if name != "bttv" || len(args) > 1 || len(args) == 1 && !strings.EqualFold(args[0], "yourragegaming") {
		return "BetterTTV covers yourragegaming only."
	}
	s, ok := c.read(now, false)
	if !ok {
		return "Refresh BetterTTV in the dashboard."
	}
	if s.missing {
		return "BetterTTV has no channel record for yourragegaming."
	}
	return fmt.Sprintf("BetterTTV • %d channel • %d shared • %s UTC", s.owned, len(s.entries)-s.owned, s.at.Format("Jan 02 15:04"))
}
