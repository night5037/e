// Package potat caches active Twitch emotes on explicit dashboard refresh.
package potat

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"sync"
	"time"
)

const (
	endpoint   = "https://api.potat.app/twitch/emotes?id="
	ttl        = 15 * time.Minute
	maxEntries = 32
	maxBytes   = 64 << 10
)

var (
	validID        = regexp.MustCompile("^(?:[1-9][0-9]{0,19}|emotesv2_[a-fA-F0-9]{32})$")
	validCode      = regexp.MustCompile("^[a-zA-Z0-9_]{1,64}$")
	ErrInvalid     = errors.New("Enter a Twitch emote ID such as 25.")
	ErrBusy        = errors.New("Potat refresh rate limited. Try later.")
	ErrUnavailable = errors.New("No verified active Twitch emote loaded from Potat.")
)

type entry struct {
	code string
	at   time.Time
}

type Client struct {
	mu      sync.Mutex
	http    *http.Client
	entries map[string]entry
	retry   time.Time
}

func New() *Client {
	return &Client{entries: make(map[string]entry), http: &http.Client{
		Timeout:       3 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func cdn(id string) string {
	return "https://static-cdn.jtvnw.net/emoticons/v2/" + id + "/default/dark/3.0"
}

func (c *Client) Refresh(ctx context.Context, id string) (time.Time, error) {
	if !validID.MatchString(id) {
		return time.Time{}, ErrInvalid
	}
	now := time.Now().UTC()
	c.mu.Lock()
	if e, ok := c.entries[id]; ok && now.Before(e.at.Add(ttl)) {
		c.mu.Unlock()
		return e.at, nil
	}
	if now.Before(c.retry) {
		c.mu.Unlock()
		return time.Time{}, ErrBusy
	}
	c.retry = now.Add(7 * time.Second)
	c.mu.Unlock()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+id, nil)
	if err != nil {
		return time.Time{}, ErrUnavailable
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "RageGPT/1 (public Twitch emotes)")
	resp, err := c.http.Do(req)
	if err != nil {
		return time.Time{}, ErrUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		raw := resp.Header.Get("Retry-After")
		until, err := http.ParseTime(raw)
		if err != nil || !until.After(now) {
			sec, err := strconv.ParseInt(raw, 10, 32)
			if err != nil || sec < 1 {
				sec = 160
			}
			until = time.Now().Add(time.Duration(sec) * time.Second)
		}
		c.mu.Lock()
		if until.After(c.retry) {
			c.retry = until
		}
		c.mu.Unlock()
		return time.Time{}, ErrBusy
	}
	if resp.StatusCode != http.StatusOK {
		return time.Time{}, ErrUnavailable
	}
	var payload struct {
		StatusCode int
		Data       []struct{ EmoteID, EmoteCode, EmoteURL, EmoteState string }
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil || len(body) > maxBytes || json.Unmarshal(body, &payload) != nil || payload.StatusCode != 200 || len(payload.Data) != 1 {
		return time.Time{}, ErrUnavailable
	}
	e := payload.Data[0]
	if e.EmoteID != id || !validCode.MatchString(e.EmoteCode) || e.EmoteState != "ACTIVE" || e.EmoteURL != cdn(id) {
		return time.Time{}, ErrUnavailable
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	oldest := ""
	for key, val := range c.entries {
		if !now.Before(val.at.Add(ttl)) {
			delete(c.entries, key)
			continue
		}
		if oldest == "" || val.at.Before(c.entries[oldest].at) {
			oldest = key
		}
	}
	if len(c.entries) >= maxEntries {
		delete(c.entries, oldest)
	}
	c.entries[id] = entry{e.EmoteCode, now}
	return now, nil
}

// Lookup only reads local results. Chat input cannot trigger an HTTP request.
func (c *Client) Lookup(name string, args []string, now time.Time) string {
	switch name {
	case "emote", "emoteid", "emotelink":
	default:
		return ""
	}
	if len(args) != 1 || !validCode.MatchString(args[0]) {
		return "Usage ~" + name + " <code> (case-sensitive)"
	}
	code := args[0]
	c.mu.Lock()
	defer c.mu.Unlock()
	id := ""
	for key, e := range c.entries {
		if e.code == code && !now.Before(e.at) && now.Before(e.at.Add(ttl)) {
			if id != "" {
				return "Multiple cached Twitch IDs match this code."
			}
			id = key
		}
	}
	if id == "" {
		return "No fresh Twitch emote cached for that exact code."
	}
	switch name {
	case "emoteid":
		return code + " · Twitch ID " + id
	case "emotelink":
		return code + " · " + cdn(id)
	default:
		return code + " · Active Twitch emote via Potat (cached)"
	}
}
