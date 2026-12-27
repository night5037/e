// Package nba reads a public ESPN scoreboard only when the operator refreshes a day.
// Cached results contain team identifiers, start times, game states and scores.
package nba

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"
)

const (
	endpoint  = "https://site.api.espn.com/apis/site/v2/sports/basketball/nba/scoreboard?dates="
	maxBody   = 3 << 20
	maxDays   = 8
	freshness = 5 * time.Minute
)

var (
	errDate        = errors.New("choose a date in MM-DD-YYYY format")
	errBusy        = errors.New("NBA refresh busy or rate limited")
	errUnavailable = errors.New("NBA scoreboard unavailable")
	abbreviation   = regexp.MustCompile("^[A-Z0-9]{2,5}$")
	score          = regexp.MustCompile("^[0-9]{1,3}$")
	eastern, _     = time.LoadLocation("America/New_York")
)

type team struct{ Abbreviation, DisplayName, Name, Location string }

func (t team) matches(filter string) bool {
	for _, field := range []string{t.Abbreviation, t.DisplayName, t.Name, t.Location} {
		if key := teamKey(filter); key != "" && teamKey(field) == key {
			return true
		}
	}
	return false
}

type game struct {
	away, home team
	text       string
}
type snapshot struct {
	at    time.Time
	games []game
}
type Client struct {
	mu    sync.Mutex
	http  *http.Client
	cache map[string]snapshot
	busy  bool
	retry time.Time
}

func New() *Client {
	return &Client{http: &http.Client{
		Timeout:       4 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}, cache: make(map[string]snapshot)}
}

func day(key string, now time.Time) (string, error) {
	switch strings.ToLower(key) {
	case "", "today":
		return now.In(eastern).Format(time.DateOnly), nil
	case "tomorrow":
		return now.In(eastern).AddDate(0, 0, 1).Format(time.DateOnly), nil
	case "yesterday":
		return now.In(eastern).AddDate(0, 0, -1).Format(time.DateOnly), nil
	}
	if d, e := time.Parse("01-02-2006", key); e == nil {
		key = d.Format(time.DateOnly)
	}
	d, err := time.Parse(time.DateOnly, key)
	if err != nil || d.Year() < 1946 {
		return "", errDate
	}
	return key, nil
}

// Refresh caches a single US Eastern date. No team or user text is sent.
func (c *Client) Refresh(ctx context.Context, key string) (time.Time, error) {
	now := time.Now().UTC()
	key, err := day(key, now)
	if err != nil {
		return time.Time{}, err
	}
	c.mu.Lock()
	if old, ok := c.cache[key]; ok && now.Sub(old.at) < 30*time.Second && !now.Before(old.at) {
		c.mu.Unlock()
		return old.at, nil
	}
	if c.busy || now.Before(c.retry) {
		c.mu.Unlock()
		return time.Time{}, errBusy
	}
	c.busy = true
	c.mu.Unlock()
	games, delay, err := c.get(ctx, key)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.busy = false
	c.retry = time.Now().Add(delay)
	if err != nil {
		return time.Time{}, err
	}
	at := time.Now().UTC()
	c.cache[key] = snapshot{at, games}
	if len(c.cache) > maxDays {
		oldest := key
		for k, s := range c.cache {
			if s.at.Before(c.cache[oldest].at) {
				oldest = k
			}
		}
		delete(c.cache, oldest)
	}
	return at, nil
}

func (c *Client) get(ctx context.Context, key string) ([]game, time.Duration, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+strings.ReplaceAll(key, "-", ""), nil)
	if err != nil {
		return nil, time.Minute, errUnavailable
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "RageGPT/1 (NBA scoreboard)")
	res, err := c.http.Do(req)
	if err != nil {
		return nil, 10 * time.Second, errUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusTooManyRequests {
		wait := time.Minute
		v := res.Header.Get("Retry-After")
		if n, e := strconv.ParseInt(v, 10, 32); e == nil && n > 0 {
			wait = time.Duration(n) * time.Second
		} else if when, e := http.ParseTime(v); e == nil {
			wait = max(wait, time.Until(when))
		}
		return nil, wait, errBusy
	}
	if res.StatusCode != http.StatusOK {
		return nil, 10 * time.Second, errUnavailable
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	if err != nil || len(body) > maxBody {
		return nil, 10 * time.Second, errUnavailable
	}
	games, err := decode(body, key)
	if err != nil {
		return nil, 10 * time.Second, err
	}
	return games, time.Second, nil
}

type competitor struct {
	HomeAway string
	Team     team
	Score    json.Number
}
type event struct {
	Date   string
	Status struct {
		Type struct {
			Name, State string
			Completed   bool
		}
	}
	Competitions []struct{ Competitors []competitor }
}

func decode(body []byte, key string) ([]game, error) {
	var board struct{ Events []event }
	if json.Unmarshal(body, &board) != nil || board.Events == nil || len(board.Events) > 32 {
		return nil, errUnavailable
	}
	games := make([]game, 0, len(board.Events))
	for _, e := range board.Events {
		when, err := time.Parse("2006-01-02T15:04Z07:00", e.Date)
		if err != nil {
			when, err = time.Parse(time.RFC3339, e.Date)
		}
		if err != nil || len(e.Competitions) != 1 || len(e.Competitions[0].Competitors) != 2 {
			return nil, errUnavailable
		}
		when = when.In(eastern)
		if when.Format(time.DateOnly) != key {
			return nil, errUnavailable
		}
		sides := e.Competitions[0].Competitors
		away, home := sides[0], sides[1]
		if away.HomeAway == "home" {
			home, away = away, home
		}
		a, b := away.Team.Abbreviation, home.Team.Abbreviation
		if away.HomeAway != "away" || home.HomeAway != "home" || a == b || !abbreviation.MatchString(a) || !abbreviation.MatchString(b) {
			return nil, errUnavailable
		}
		line := a + " at " + b + " "
		status := e.Status.Type
		switch status.Name {
		case "STATUS_POSTPONED":
			line += "postponed"
		case "STATUS_CANCELED", "STATUS_CANCELLED":
			line += "canceled"
		case "STATUS_DELAYED":
			line += "delayed"
		case "STATUS_SUSPENDED":
			line += "suspended"
		default:
			switch status.State {
			case "pre":
				line += when.Format("3:04 PM ET")
			case "in", "post":
				if !score.MatchString(away.Score.String()) || !score.MatchString(home.Score.String()) {
					return nil, errUnavailable
				}
				state := "in progress"
				if status.State == "post" {
					if !status.Completed {
						return nil, errUnavailable
					}
					state = "final"
				}
				line = fmt.Sprintf("%s %s–%s %s (%s)", a, away.Score, home.Score, b, state)
			default:
				return nil, errUnavailable
			}
		}
		games = append(games, game{away.Team, home.Team, line})
	}
	return games, nil
}

func (c *Client) Lookup(name string, args []string, now time.Time) string {
	if name != "nba" {
		return ""
	}
	const usage = "Use -nba [team] [MM-DD-YYYY]."
	key, parts, err := Query(args, now)
	if err != nil {
		return usage
	}
	filter := ""
	if len(parts) == 2 {
		filter = parts[0]
	}
	d, _ := time.Parse(time.DateOnly, key)
	display := d.Format("01-02-2006")
	c.mu.Lock()
	data, ok := c.cache[key]
	c.mu.Unlock()
	if !ok || now.Before(data.at) || now.Sub(data.at) >= freshness {
		return "Refresh NBA scores for " + display + " ET in the dashboard."
	}
	prefix := "NBA " + display + " • ESPN snapshot " + data.at.In(eastern).Format("15:04 ET") + " • "
	var lines []string
	for _, g := range data.games {
		if filter == "" || g.away.matches(filter) || g.home.matches(filter) {
			lines = append(lines, g.text)
		}
	}
	if len(lines) == 0 {
		if len(data.games) == 0 {
			return prefix + "No games listed."
		}
		return prefix + "No matching game listed for this day. Try -nba or -nba Knicks tomorrow."
	}
	if len(lines) > 6 {
		lines = append(lines[:6], fmt.Sprintf("+%d more, filter by team", len(lines)-6))
	}
	return prefix + strings.Join(lines, " • ")
}
