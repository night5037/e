package lurkology

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const endpoint = "https://api.lurkology.com/v1/channels/" + Channel + "/"
const maxBody = 2 << 20

var (
	ErrBusy        = errors.New("Refresh in progress or rate limited. Try again later.")
	ErrUnavailable = errors.New("Lurkology unavailable. No new channel stats loaded.")
)

type Client struct {
	mu    sync.Mutex
	http  *http.Client
	busy  bool
	retry time.Time
	cache map[string]Snapshot
}

func New() *Client {
	return &Client{http: &http.Client{Timeout: 3500 * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, cache: make(map[string]Snapshot)}
}

func (c *Client) get(ctx context.Context, route string, out any) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+route, nil)
	if err != nil {
		return false
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "RageGPT/1 (public channel aggregates)")
	res, err := c.http.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	if res.StatusCode == 429 {
		now := time.Now()
		raw := res.Header.Get("Retry-After")
		until := now.Add(time.Minute)
		if seconds, err := strconv.ParseInt(raw, 10, 32); err == nil && seconds > 0 {
			until = now.Add(time.Duration(seconds) * time.Second)
		} else if d, err := http.ParseTime(raw); err == nil && d.After(now) {
			until = d
		}
		c.mu.Lock()
		if until.After(c.retry) {
			c.retry = until
		}
		c.mu.Unlock()
	}
	if res.StatusCode != 200 {
		return false
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	return err == nil && len(raw) <= maxBody && json.Unmarshal(raw, out) == nil
}

// Refresh is triggered only by the dashboard. Never hold the application or
// cache mutex during network I/O. No retries, credentials, or user-supplied URLs.
func (c *Client) Refresh(ctx context.Context, period string) (Snapshot, error) {
	if !Supported(period) {
		return Snapshot{}, ErrUnavailable
	}
	c.mu.Lock()
	now := time.Now().UTC()
	cached := c.cache[period]
	if !cached.Fetched.IsZero() && !now.Before(cached.Fetched) && now.Sub(cached.Fetched) < 2*time.Minute {
		c.mu.Unlock()
		return cached, nil
	}
	if c.busy || now.Before(c.retry) {
		c.mu.Unlock()
		return Snapshot{}, ErrBusy
	}
	c.busy = true
	c.retry = now.Add(5 * time.Second)
	c.mu.Unlock()
	defer func() { c.mu.Lock(); c.busy = false; c.mu.Unlock() }()

	var data stats
	var history streams
	var chat activity
	var wg sync.WaitGroup
	var valid, hasHistory, hasChat bool
	wg.Go(func() { valid = c.get(ctx, "stats?period="+period, &data) })
	wg.Go(func() { hasHistory = c.get(ctx, "streams?limit=100", &history) })
	wg.Go(func() { hasChat = c.get(ctx, "chat?period="+period, &chat) })
	wg.Wait()
	if !valid {
		return Snapshot{}, ErrUnavailable
	}
	if !hasHistory {
		history = streams{}
	}
	answers := data.summary(period, now, history)
	if answers == nil {
		return Snapshot{}, ErrUnavailable
	}
	answers["topemotes"] = "Emote ranking unavailable for " + period + "."
	if hasChat {
		answers["chatactivity"] = chat.latest(now)
		answers["topemotes"] = chat.top(period, now)
	}
	result := Snapshot{Fetched: now, Answers: answers}
	c.mu.Lock()
	c.cache[period] = result
	c.mu.Unlock()
	return result, nil
}

func (c *Client) Lookup(name string, args []string, now time.Time) string {
	key, problem := Query(name, args)
	if problem != "" {
		return problem
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	snap := c.cache[key]
	if key == "minute" {
		for _, item := range c.cache {
			if item.Fetched.After(snap.Fetched) {
				snap = item
			}
		}
		if snap.Reply(name, now) == "" {
			return "No recent chat rate. Refresh Lurkology or try again later."
		}
	}
	if result := snap.Reply(name, now); result != "" {
		return result
	}
	return "Refresh Lurkology for " + key + " in the dashboard."
}
