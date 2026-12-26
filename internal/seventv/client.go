// Package seventv reads only the public YourRAGE and global 7TV sets.
// Observed changes describe two snapshots and are not an event log.
package seventv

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
	channel     = "yourragegaming"
	twitchID    = "36926489"
	profileURL  = "https://api.7tv.app/v3/users/twitch/" + twitchID
	globalURL   = "https://api.7tv.app/v3/emote-sets/global"
	maxBody     = 8 << 20
	maxEntries  = 5000
	maxAge      = 15 * time.Minute
	cachePeriod = time.Minute
)

var (
	ErrChannel     = errors.New("7TV is configured for yourragegaming only")
	ErrBusy        = errors.New("7TV refresh in progress or rate limited")
	ErrUnavailable = errors.New("7TV channel set unavailable")
	validID        = regexp.MustCompile(`^([0-9A-Fa-f]{24}|[0-9A-HJKMNP-TV-Z]{26})$`)
)

// Entry.Name is the active set alias, which may differ from the asset name.
type Entry struct {
	Name, ID, URL string
	Animated      bool
}

type active struct {
	ID, Name string
	Data     struct {
		ID       string
		Animated bool
	}
}
type emoteSet struct {
	ID, Name string
	Emotes   []active
	Count    *int `json:"emote_count"`
}
type profile struct {
	ID, Platform, Username string
	SetID                  string   `json:"emote_set_id"`
	Set                    emoteSet `json:"emote_set"`
	User                   struct{ ID string }
}

type snapshot struct {
	at               time.Time
	id, name, userID string
	entries          []Entry
}

func (s snapshot) fresh(now time.Time) bool {
	return !s.at.IsZero() && !now.Before(s.at) && now.Sub(s.at) <= maxAge
}

// Reject missing or partial arrays before a diff to avoid false removals.
func (set emoteSet) decode(now time.Time) (snapshot, bool) {
	if !validID.MatchString(set.ID) || set.Emotes == nil || len(set.Emotes) > maxEntries || set.Count != nil && *set.Count != len(set.Emotes) {
		return snapshot{}, false
	}
	name := strings.Join(strings.Fields(set.Name), " ")
	if name == "" || unsafeText(name) || utf8.RuneCountInString(name) > 80 {
		name = "Unnamed set"
	}
	entries := make([]Entry, 0, len(set.Emotes))
	seen := make(map[string]bool, len(set.Emotes))
	for _, em := range set.Emotes {
		if !validID.MatchString(em.ID) || em.Data.ID != em.ID || em.Name == "" || unsafeText(em.Name) || utf8.RuneCountInString(em.Name) > 128 || strings.IndexFunc(em.Name, unicode.IsSpace) >= 0 || seen[em.Name] {
			return snapshot{}, false
		}
		seen[em.Name] = true
		entries = append(entries, Entry{Name: em.Name, ID: em.ID, URL: "https://7tv.app/emotes/" + em.ID, Animated: em.Data.Animated})
	}
	return snapshot{at: now, id: set.ID, name: name, entries: entries}, true
}

func unsafeText(text string) bool {
	return strings.ContainsAny(text, "@<>\uFFFD") || strings.IndexFunc(text, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) >= 0
}

type Client struct {
	mu                  sync.Mutex
	http                *http.Client
	busy, gap           bool
	retry               time.Time
	current, global     snapshot
	previous            time.Time
	additions, removals []string
}

func New() *Client {
	return &Client{http: &http.Client{Timeout: 3400 * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (c *Client) get(ctx context.Context, url string, out any) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "RageGPT/1 (public 7TV sets)")
	res, err := c.http.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusTooManyRequests {
		secs, err := strconv.ParseInt(res.Header.Get("Retry-After"), 10, 32)
		if err != nil || secs < 1 {
			secs = 60
		}
		c.mu.Lock()
		if until := time.Now().Add(time.Duration(secs) * time.Second); until.After(c.retry) {
			c.retry = until
		}
		c.mu.Unlock()
	}
	if res.StatusCode != http.StatusOK {
		return false
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	return err == nil && len(raw) <= maxBody && json.Unmarshal(raw, out) == nil
}

func (c *Client) Refresh(ctx context.Context, key string) (time.Time, error) {
	if key != "" && !strings.EqualFold(key, channel) {
		return time.Time{}, ErrChannel
	}
	now := time.Now().UTC()
	c.mu.Lock()
	if c.current.fresh(now) && now.Sub(c.current.at) < cachePeriod && !c.gap {
		at := c.current.at
		c.mu.Unlock()
		return at, nil
	}
	if c.busy || now.Before(c.retry) {
		c.mu.Unlock()
		return time.Time{}, ErrBusy
	}
	c.busy = true
	c.retry = now.Add(10 * time.Second)
	c.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 3500*time.Millisecond)
	defer cancel()

	var current, global snapshot
	var wg sync.WaitGroup
	wg.Go(func() {
		var p profile
		if !c.get(ctx, profileURL, &p) || p.ID != twitchID || p.Platform != "TWITCH" || !strings.EqualFold(p.Username, channel) || !validID.MatchString(p.User.ID) || p.Set.ID != p.SetID {
			return
		}
		if next, ok := p.Set.decode(now); ok {
			next.userID = p.User.ID
			current = next
		}
	})
	wg.Go(func() {
		var set emoteSet
		if c.get(ctx, globalURL, &set) {
			global, _ = set.decode(now)
		}
	})
	wg.Wait()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.busy = false
	if !global.at.IsZero() {
		c.global = global
	}
	if current.at.IsZero() {
		c.gap = true
		return time.Time{}, ErrUnavailable
	}
	c.observe(current)
	return current.at, nil
}

func (c *Client) observe(next snapshot) {
	c.previous = time.Time{}
	c.additions, c.removals = nil, nil
	old := c.current
	if !c.gap && old.fresh(next.at) && old.id == next.id && old.userID == next.userID {
		c.previous = old.at
		c.additions = changes(next.entries, old.entries)
		c.removals = changes(old.entries, next.entries)
	}
	c.current = next
	c.gap = false
}

func changes(a, b []Entry) []string {
	prior := make(map[string]string, len(b))
	for _, item := range b {
		prior[item.Name] = item.ID
	}
	var result []string
	for _, item := range a {
		if prior[item.Name] != item.ID {
			result = append(result, item.Name)
		}
	}
	slices.Sort(result)
	return result
}

// Entries returns a copy. Nil means unavailable, while an empty, non-nil slice
// represents a successfully fetched empty set.
func (c *Client) Entries(now time.Time, global bool) []Entry {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.current
	if global {
		s = c.global
	}
	if !s.fresh(now) {
		return nil
	}
	return slices.Clone(s.entries)
}

func (c *Client) Lookup(name string, args []string, now time.Time) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.current
	if len(args) > 1 {
		return ErrChannel.Error()
	}
	if len(args) == 1 {
		if name == "set" && strings.EqualFold(args[0], "global") {
			s = c.global
		} else if !strings.EqualFold(args[0], channel) {
			return ErrChannel.Error()
		}
	}
	if !s.fresh(now) {
		return "No recent 7TV set. Refresh emotes in the dashboard."
	}
	switch name {
	case "set":
		return fmt.Sprintf("7TV • %s • %d active entries • %s • %s", s.name, len(s.entries), s.id, s.at.Format("2006-01-02 15:04 UTC"))
	case "seventv":
		return "https://7tv.app/users/" + s.userID
	case "recentlyadded", "removedemotes":
		if c.gap {
			return "7TV refresh failed. A new baseline is required."
		}
		if c.previous.IsZero() {
			return "7TV baseline captured " + s.at.Format("2006-01-02 15:04 UTC") + ". Refresh again in a minute to compare."
		}
		label, list := "added", c.additions
		if name == "removedemotes" {
			label, list = "removed", c.removals
		}
		prefix := fmt.Sprintf("7TV • %s to %s • %d %s", c.previous.Format("2006-01-02 15:04"), s.at.Format("2006-01-02 15:04 UTC"), len(list), label)
		for i, code := range list {
			if i == 5 || utf8.RuneCountInString(prefix)+utf8.RuneCountInString(code) > 400 {
				prefix += " …"
				break
			}
			if i == 0 {
				prefix += " • "
			} else {
				prefix += ", "
			}
			prefix += code
		}
		return prefix
	}
	return "Unknown 7TV lookup."
}
