// Package jaylen reads the public Twitch Events index on explicit request.
// Only date-bucket totals and public event times are retained, never user
// identities, messages, moderation records or links to logs.
package jaylen

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	channel = "yourragegaming"
	base    = "https://twitch-events.itsjaylen.com/api/channel/" + channel + "/"
	ttl     = 5 * time.Minute
)

var (
	ErrInvalid     = errors.New("Use YYYY, YYYY:page (1–100), or YYYY-MM-DD from 2024 through today.")
	ErrBusy        = errors.New("Jaylen refresh in progress or rate limited. Try later.")
	ErrUnavailable = errors.New("Jaylen index unavailable. No fresh data loaded.")
)

type selector struct {
	year, page int
	date       string
}

func parse(raw string, now time.Time) (selector, bool) {
	now = now.UTC()
	sel := selector{page: 1}
	if raw == "" {
		raw = strconv.Itoa(now.Year())
	}
	if len(raw) == 10 {
		d, err := time.Parse(time.DateOnly, raw)
		if err != nil || d.After(now) {
			return sel, false
		}
		sel.date = raw
		raw = raw[:4]
	}
	y, p, found := strings.Cut(raw, ":")
	if found {
		page, err := strconv.Atoi(p)
		if err != nil || page < 1 || page > 100 || p != strconv.Itoa(page) {
			return sel, false
		}
		sel.page = page
	}
	yr, err := strconv.Atoi(y)
	sel.year = yr
	return sel, err == nil && len(y) == 4 && yr >= 2024 && yr <= now.Year()
}

type Client struct {
	mu      sync.Mutex
	http    *http.Client
	current snapshot
	busy    bool
	retry   time.Time
}

func New() *Client {
	return &Client{http: &http.Client{Timeout: 3500 * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (c *Client) get(ctx context.Context, route string, query url.Values, out any) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+route+"?"+query.Encode(), nil)
	if err != nil {
		return false
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "RageGPT/1 (public channel aggregates)")
	resp, err := c.http.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		delay, err := strconv.ParseInt(resp.Header.Get("Retry-After"), 10, 32)
		if err != nil || delay < 1 {
			delay = 60
		}
		c.mu.Lock()
		if until := time.Now().Add(time.Duration(delay) * time.Second); until.After(c.retry) {
			c.retry = until
		}
		c.mu.Unlock()
	}
	if resp.StatusCode != http.StatusOK {
		return false
	}
	const limit = 512 << 10
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	return err == nil && len(b) <= limit && json.Unmarshal(b, out) == nil
}

func (c *Client) Refresh(ctx context.Context, year string) (time.Time, error) {
	now := time.Now().UTC()
	sel, ok := parse(year, now)
	if !ok {
		return time.Time{}, ErrInvalid
	}
	c.mu.Lock()
	if c.current.sel == sel && now.Sub(c.current.at) < ttl {
		at := c.current.at
		c.mu.Unlock()
		return at, nil
	}
	if c.busy || now.Before(c.retry) {
		c.mu.Unlock()
		return time.Time{}, ErrBusy
	}
	c.retry = now.Add(5 * time.Second)
	c.busy = true
	c.mu.Unlock()
	defer func() { c.mu.Lock(); c.busy = false; c.mu.Unlock() }()
	ctx, cancel := context.WithTimeout(ctx, 3500*time.Millisecond)
	defer cancel()
	var s summary
	var valid bool
	var wg sync.WaitGroup
	yr := strconv.Itoa(sel.year)
	wg.Go(func() { valid = c.get(ctx, "summary", url.Values{"year": {yr}}, &s) })
	result := snapshot{sel: sel, at: now}
	for i, kind := range []string{"", "raid", "announcement"} {
		wg.Go(func() {
			q := url.Values{"year": {yr}, "page": {strconv.Itoa(sel.page)}, "limit": {"3"}}
			if kind != "" {
				q.Set("type", kind)
			} else {
				q.Set("limit", "50")
			}
			if sel.date != "" && kind == "" {
				q.Del("year")
				q.Set("from", sel.date)
				q.Set("to", sel.date)
			}
			var p eventPage
			if c.get(ctx, "events", q, &p) {
				result.pages[i] = p.public(sel, kind)
			}
		})
	}
	wg.Wait()
	if !valid || s.Channel != channel || s.Year != sel.year || s.Days == nil || *s.Days < 0 || *s.Days > 366 {
		return time.Time{}, ErrUnavailable
	}
	result.collect(s)
	c.mu.Lock()
	c.current = result
	c.mu.Unlock()
	return now, nil
}

type summary struct {
	Channel string
	Year    int
	Days    *int            `json:"days_indexed"`
	Gifted  *int            `json:"total_gifted"`
	Counts  map[string]*int `json:"event_counts"`
	Sources map[string]int  `json:"source_counts"`
	Recent  []struct {
		Date   string
		Gifted *int `json:"total_gifted"`
		Subs   *int `json:"total_subs"`
	} `json:"recent_days"`
}
type eventPage struct {
	Channel, From, To string
	Year, Page        int
	Total             *int
	TotalPages        int `json:"total_pages"`
	Events            []struct {
		Channel, Date string
		Time          string `json:"time_utc"`
		Kind          string `json:"event_type"`
	}
}
type page struct {
	entries              []string
	number, pages, total int
	valid                bool
}

func allowed(kind string) bool {
	switch kind {
	case "raid", "announcement", "bits", "sub", "resub":
		return true
	}
	return false
}
func (p eventPage) public(sel selector, kind string) page {
	if p.Channel != channel || p.Page != sel.page || p.Total == nil || *p.Total < 0 || p.TotalPages < 0 || len(p.Events) > *p.Total {
		return page{}
	}
	day := ""
	if kind == "" {
		day = sel.date
	}
	if day != "" {
		if p.From != day || p.To != day {
			return page{}
		}
	} else if p.Year != sel.year {
		return page{}
	}
	out := page{valid: true, number: p.Page, pages: p.TotalPages, total: *p.Total}
	for _, e := range p.Events {
		if !allowed(e.Kind) || kind != "" && e.Kind != kind {
			continue
		}
		at, err := time.Parse(time.DateTime, e.Time)
		if err != nil || at.Year() != sel.year || e.Channel != channel || at.Format(time.DateOnly) != e.Date || day != "" && e.Date != day {
			continue
		}
		label := at.Format("Jan 02 15:04") + " " + e.Kind
		if kind != "" {
			label = at.Format("Jan 02 15:04")
		}
		out.entries = append(out.entries, label)
		if len(out.entries) == 3 {
			break
		}
	}
	return out
}

type snapshot struct {
	at                        time.Time
	sel                       selector
	pages                     [3]page
	counts                    map[string]string
	dates                     map[string]string
	gifted, coverage, through string
	days                      int
}

func num(n *int) string {
	if n == nil || *n < 0 {
		return "unavailable"
	}
	return strconv.Itoa(*n)
}
func (s *snapshot) collect(a summary) {
	s.days = *a.Days
	s.gifted = num(a.Gifted)
	s.counts = map[string]string{}
	for k, v := range a.Counts {
		if allowed(k) {
			s.counts[k] = num(v)
		}
	}
	s.dates = map[string]string{}
	first := ""
	for _, d := range a.Recent {
		t, err := time.Parse(time.DateOnly, d.Date)
		if err != nil || t.Year() != s.sel.year {
			continue
		}
		s.dates[d.Date] = fmt.Sprintf("subscriptions %s • gifted %s", num(d.Subs), num(d.Gifted))
		if first == "" || d.Date < first {
			first = d.Date
		}
		if d.Date > s.through {
			s.through = d.Date
		}
	}
	s.coverage = fmt.Sprintf("%d indexed days • %d reporting sources", s.days, len(a.Sources))
	if first != "" {
		s.coverage += " • recent rows " + first + " to " + s.through
	}
}
