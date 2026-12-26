// Package history reads public Twitch stream metadata from Lurkology on demand.
// It has no access to credentials or chat messages. Lookups are memory-only.
package history

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	home        = "yourragegaming"
	endpoint    = "https://api.lurkology.com/v1/channels/"
	maxBody     = 2 << 20
	maxAge      = 15 * time.Minute
	maxChannels = 8
)

var (
	login          = regexp.MustCompile("^[A-Za-z0-9_]{1,25}$")
	numeric        = regexp.MustCompile("^[0-9]{1,32}$")
	ErrChannel     = errors.New("choose a Twitch login without @ or a URL")
	ErrUnavailable = errors.New("stream history unavailable")
	ErrBusy        = errors.New("stream history refresh in progress or rate limited")
)

type Client struct {
	mu    sync.Mutex
	http  *http.Client
	busy  bool
	retry time.Time
	cache map[string]snapshot
}

func New() *Client {
	return &Client{http: &http.Client{Timeout: 3200 * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, cache: make(map[string]snapshot)}
}

type category struct{ Name string }
type channelRef struct{ Platform, Login string }

func (r channelRef) matches(key string) bool {
	return r.Platform == "twitch" && strings.EqualFold(r.Login, key)
}

type stream struct {
	ID, Title       string
	StartedAt       time.Time
	EndedAt         *time.Time
	DurationSeconds *int64
	PeakViewers     *int64
	Category        *category
}
type page struct {
	Streams    []stream
	NextOffset *int
}
type segment struct {
	From, To   time.Time
	CategoryID string
}
type titleChange struct {
	At          time.Time
	Kind, Title string
	Data        json.RawMessage
}
type detail struct {
	Title      string
	Events     []titleChange
	ID         string
	Channel    channelRef
	Segments   []segment
	Categories map[string]category
}
type vod struct {
	ID, Kind  string
	Live      *bool
	CreatedAt time.Time
	Channel   channelRef
}
type snapshot struct {
	fetched time.Time
	page
	vodID  string
	latest detail
}

func (c *Client) get(ctx context.Context, path string, v any) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+path, nil)
	if err != nil {
		return false
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "RageGPT/1 (public Twitch history)")
	res, err := c.http.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusTooManyRequests {
		seconds, err := strconv.ParseInt(res.Header.Get("Retry-After"), 10, 32)
		if err != nil || seconds < 1 {
			seconds = 60
		}
		c.mu.Lock()
		if until := time.Now().Add(time.Duration(seconds) * time.Second); until.After(c.retry) {
			c.retry = until
		}
		c.mu.Unlock()
	}
	if res.StatusCode != http.StatusOK {
		return false
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	return err == nil && len(raw) <= maxBody && json.Unmarshal(raw, v) == nil
}

func (s *snapshot) valid() bool {
	if s.Streams == nil || len(s.Streams) > 100 {
		return false
	}
	seen := map[string]bool{}
	prev := s.fetched.Add(time.Minute)
	for i, r := range s.Streams {
		if !numeric.MatchString(r.ID) || seen[r.ID] || r.StartedAt.IsZero() || r.StartedAt.After(prev) {
			return false
		}
		if r.EndedAt == nil {
			if i != 0 {
				return false
			}
		} else if r.EndedAt.Before(r.StartedAt) || r.EndedAt.After(s.fetched.Add(time.Minute)) {
			return false
		}
		if r.DurationSeconds != nil && (*r.DurationSeconds < 0 || *r.DurationSeconds > 365*86400) {
			return false
		}
		seen[r.ID] = true
		prev = r.StartedAt
	}
	return true
}

// Refresh fetches one stream page, one VOD page and at most one timeline.
// The shared deadline covers all three. Secondary failures do not hide history.
func (c *Client) Refresh(ctx context.Context, channel string) (time.Time, error) {
	if channel == "" {
		channel = home
	}
	if !login.MatchString(channel) {
		return time.Time{}, ErrChannel
	}
	key := strings.ToLower(channel)
	now := time.Now().UTC()
	c.mu.Lock()
	if old, ok := c.cache[key]; ok && now.Sub(old.fetched) < 2*time.Minute {
		c.mu.Unlock()
		return old.fetched, nil
	}
	if c.busy || now.Before(c.retry) {
		c.mu.Unlock()
		return time.Time{}, ErrBusy
	}
	c.busy = true
	c.retry = now.Add(5 * time.Second)
	c.mu.Unlock()
	defer func() { c.mu.Lock(); c.busy = false; c.mu.Unlock() }()
	ctx, cancel := context.WithTimeout(ctx, 3500*time.Millisecond)
	defer cancel()
	s := snapshot{fetched: now}
	if !c.get(ctx, key+"/streams?limit=100", &s.page) || !s.valid() {
		return time.Time{}, ErrUnavailable
	}
	var wg sync.WaitGroup
	wg.Go(func() {
		var result struct{ VODs []vod }
		if !c.get(ctx, key+"/vods", &result) {
			return
		}
		for _, v := range result.VODs {
			if v.Channel.matches(key) && v.Kind == "archive" && v.Live != nil && !*v.Live && numeric.MatchString(v.ID) && !v.CreatedAt.IsZero() && !v.CreatedAt.After(now) {
				s.vodID = v.ID
				return
			}
		}
	})
	if len(s.Streams) > 0 {
		id := s.Streams[0].ID
		wg.Go(func() {
			var result detail
			if c.get(ctx, key+"/streams/"+id, &result) && result.ID == id && result.Channel.matches(key) {
				changes := result.Events
				result.Events = nil
				for _, e := range changes {
					if e.Kind != "title" {
						continue
					}
					var change struct{ To string }
					if json.Unmarshal(e.Data, &change) == nil && change.To != "" {
						result.Events = append(result.Events, titleChange{At: e.At, Title: clean(change.To, 70)})
					}
				}
				s.latest = result
			}
		})
	}
	wg.Wait()
	if ctx.Err() != nil && errors.Is(ctx.Err(), context.Canceled) {
		return time.Time{}, ErrUnavailable
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.cache[key]; !exists && len(c.cache) >= maxChannels {
		var oldest string
		for k, v := range c.cache {
			if oldest == "" || v.fetched.Before(c.cache[oldest].fetched) {
				oldest = k
			}
		}
		delete(c.cache, oldest)
	}
	c.cache[key] = s
	return now, nil
}

func (c *Client) read(key string, now time.Time) (snapshot, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, ok := c.cache[key]
	return s, ok && !now.Before(s.fetched) && now.Sub(s.fetched) <= maxAge
}
