// Package screen refreshes compact TV and movie metadata on operator request.
// Command lookups never fetch data. The cache excludes plots, media and URLs
// from provider responses. References: https://www.tvmaze.com/api and
// https://www.omdbapi.com/.
package screen

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	tvBase     = "https://api.tvmaze.com"
	filmBase   = "https://www.omdbapi.com/"
	maxBody    = 256 << 10
	maxEntries = 32
	freshness  = 15 * time.Minute
)

var (
	errInput       = errors.New("enter a series with optional S01E01, or film with optional year")
	errUnavailable = errors.New("metadata unavailable")
	errRejected    = errors.New("OMDb rejected the movie key")
	errKey         = errors.New("set RAGEGPT_OMDB_API_KEY to use movie lookups")
	errBusy        = errors.New("metadata refresh busy or rate limited")
	code           = regexp.MustCompile("(?i)^S([0-9]{2})E([0-9]{2})$")
	year           = regexp.MustCompile("^[0-9]{4}$")
	runtimePattern = regexp.MustCompile("^[0-9]{1,4} min$")
)

type query struct{ kind, title, detail string }
type entry struct {
	at                                            time.Time
	label, episode, next, runtime, cast, director string
	nextAt                                        time.Time
}
type Client struct {
	mu    sync.Mutex
	http  *http.Client
	key   string
	cache map[query]entry
	busy  bool
	retry map[string]time.Time
}

func New() *Client {
	return &Client{key: strings.TrimSpace(os.Getenv("RAGEGPT_OMDB_API_KEY")), cache: map[query]entry{}, retry: map[string]time.Time{},
		http: &http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

// Source restricts a dashboard card to one command group.
type Source struct {
	client *Client
	kind   string
}

func (c *Client) TV() Source     { return Source{c, "tv"} }
func (c *Client) Movies() Source { return Source{c, "movie"} }
func (s Source) Refresh(ctx context.Context, key string) (time.Time, error) {
	return s.client.Refresh(ctx, s.kind+" "+key)
}

func validText(s string) bool {
	return utf8.ValidString(s) && strings.IndexFunc(s, func(r rune) bool {
		return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || strings.ContainsRune("<>@", r)
	}) < 0 && !strings.Contains(s, "://")
}
func parse(key string) (query, error) {
	kind, title, ok := strings.Cut(strings.TrimSpace(key), " ")
	if !ok || (kind != "tv" && kind != "movie") || len(title) > 80 || !validText(title) {
		return query{}, errInput
	}
	words := strings.Fields(title)
	if len(words) == 0 {
		return query{}, errInput
	}
	q := query{kind: kind}
	last := words[len(words)-1]
	if len(words) > 1 && (kind == "tv" && code.MatchString(last) || kind == "movie" && year.MatchString(last)) {
		q.detail = strings.ToUpper(last)
		words = words[:len(words)-1]
	}
	q.title = expand(kind, strings.ToLower(strings.Join(words, " ")))
	if titleKey(q.title) == "" {
		return query{}, errInput
	}
	return q, nil
}
func (c *Client) Refresh(ctx context.Context, key string) (time.Time, error) {
	q, err := parse(key)
	if err != nil {
		return time.Time{}, err
	}
	if q.kind == "movie" && c.key == "" {
		return time.Time{}, errKey
	}
	now := time.Now().UTC()
	c.mu.Lock()
	if e, ok := c.cache[q]; ok && !now.Before(e.at) && now.Sub(e.at) < time.Minute {
		c.mu.Unlock()
		return e.at, nil
	}
	if c.busy || now.Before(c.retry[q.kind]) {
		c.mu.Unlock()
		return time.Time{}, errBusy
	}
	c.busy = true
	c.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	var item entry
	if q.kind == "tv" {
		item, err = c.series(ctx, q)
	} else {
		item, err = c.movie(ctx, q)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.busy = false
	item.at = time.Now().UTC()
	if c.retry[q.kind].Before(item.at) {
		c.retry[q.kind] = item.at.Add(time.Second)
	}
	if err != nil {
		return time.Time{}, err
	}
	c.store(q, item)
	if q.kind == "tv" && q.detail != "" {
		q.detail = ""
		item.episode = ""
		c.store(q, item)
	}
	return item.at, nil
}

func (c *Client) store(q query, item entry) {
	if _, ok := c.cache[q]; !ok && len(c.cache) >= maxEntries {
		var oldest query
		for k, e := range c.cache {
			if oldest.kind == "" || e.at.Before(c.cache[oldest].at) {
				oldest = k
			}
		}
		delete(c.cache, oldest)
	}
	c.cache[q] = item
}

// Transport and provider errors can contain the full request URL. Return
// only fixed errors so the movie key stays out of diagnostics and chat.
func (c *Client) get(ctx context.Context, kind, endpoint string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return errUnavailable
	}
	req.Header.Set("User-Agent", "RageGPT desktop preview (github.com/night5037/e)")
	req.Header.Set("Accept", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return errUnavailable
	}
	defer res.Body.Close()
	if kind == "movie" && res.StatusCode == http.StatusUnauthorized {
		return errRejected
	}
	if res.StatusCode == http.StatusTooManyRequests {
		delay := time.Minute
		v := res.Header.Get("Retry-After")
		if n, err := strconv.ParseInt(v, 10, 32); err == nil && n > 0 {
			delay = time.Duration(n) * time.Second
		} else if at, err := http.ParseTime(v); err == nil {
			delay = max(delay, time.Until(at))
		}
		c.mu.Lock()
		c.retry[kind] = time.Now().Add(delay)
		c.mu.Unlock()
		return errBusy
	}
	if res.StatusCode != http.StatusOK {
		return errUnavailable
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	if err != nil || len(raw) > maxBody || json.Unmarshal(raw, out) != nil {
		return errUnavailable
	}
	return nil
}

type episode struct {
	Name, Airstamp string
	Season, Number int
}

func (c *Client) series(ctx context.Context, q query) (entry, error) {
	var show struct {
		ID              int
		Name, Premiered string
		Embedded        struct {
			Next episode `json:"nextepisode"`
		} `json:"_embedded"`
	}
	var item entry
	err := c.get(ctx, "tv", tvBase+"/singlesearch/shows?embed=nextepisode&q="+url.QueryEscape(q.title), &show)
	if err != nil {
		return item, err
	}
	if show.ID <= 0 || titleKey(show.Name) != titleKey(q.title) || !validText(show.Name) {
		return item, errUnavailable
	}
	item.label = show.Name
	if date, e := time.Parse(time.DateOnly, show.Premiered); e == nil {
		item.label += " (" + date.Format("2006") + ")"
	}
	item.label += fmt.Sprintf(" • https://www.tvmaze.com/shows/%d", show.ID)
	next := show.Embedded.Next
	if at, e := time.Parse(time.RFC3339, next.Airstamp); e == nil {
		item.nextAt = at.UTC()
		item.next = item.nextAt.Format("2006-01-02 15:04 UTC")
		if next.Season > 0 && next.Number > 0 {
			item.next = fmt.Sprintf("S%02dE%02d • ", next.Season, next.Number) + item.next
		}
	}
	if q.detail != "" {
		params := code.FindStringSubmatch(q.detail)
		season, _ := strconv.Atoi(params[1])
		number, _ := strconv.Atoi(params[2])
		endpoint := fmt.Sprintf("%s/shows/%d/episodebynumber?season=%d&number=%d", tvBase, show.ID, season, number)
		var ep episode
		if err := c.get(ctx, "tv", endpoint, &ep); err != nil {
			return item, err
		}
		if ep.Season != season || ep.Number != number || !validText(ep.Name) || len(ep.Name) > 160 || strings.TrimSpace(ep.Name) == "" {
			return item, errUnavailable
		}
		item.episode = q.detail + " • " + ep.Name
	}
	return item, nil
}

func names(s string, limit int) string {
	if s == "N/A" || !validText(s) || len(s) > 500 {
		return ""
	}
	var selected []string
	for part := range strings.SplitSeq(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" || len(part) > 75 {
			return ""
		}
		selected = append(selected, part)
		if len(selected) == limit {
			break
		}
	}
	return strings.Join(selected, ", ")
}
func (c *Client) movie(ctx context.Context, q query) (entry, error) {
	params := url.Values{"apikey": {c.key}, "type": {"movie"}, "t": {q.title}}
	if q.detail != "" {
		params.Set("y", q.detail)
	}
	var film struct{ Error, Response, Type, Title, Year, Rated, Runtime, Actors, Director string }
	var item entry
	err := c.get(ctx, "movie", filmBase+"?"+params.Encode(), &film)
	if err != nil {
		return item, err
	}
	if strings.Contains(strings.ToLower(film.Error), "invalid api key") {
		return item, errRejected
	}
	if strings.Contains(strings.ToLower(film.Error), "limit reached") {
		return item, errBusy
	}
	if film.Response != "True" || film.Type != "movie" || titleKey(film.Title) != titleKey(q.title) || !year.MatchString(film.Year) || q.detail != "" && q.detail != film.Year || film.Rated == "NC-17" || film.Rated == "X" || !validText(film.Title) {
		return item, errUnavailable
	}
	item.label = film.Title + " (" + film.Year + ") • OMDb"
	if runtimePattern.MatchString(film.Runtime) {
		item.runtime = film.Runtime
	}
	item.cast = names(film.Actors, 3)
	item.director = names(film.Director, 5)
	return item, nil
}

func (c *Client) Lookup(name string, args []string, now time.Time) string {
	var kind string
	switch name {
	case "show", "episode", "nextair":
		kind = "tv"
	case "movie", "cast", "director":
		kind = "movie"
	default:
		return ""
	}
	if len(args) < 1 || len(args) > 2 || name == "episode" && (len(args) != 2 || !code.MatchString(args[1])) || kind == "movie" && len(args) == 2 && !year.MatchString(args[1]) {
		return errInput.Error()
	}
	if kind == "movie" && c.key == "" {
		return errKey.Error()
	}
	q, err := parse(kind + " " + strings.Join(args, " "))
	if err != nil {
		return errInput.Error()
	}
	c.mu.Lock()
	item, ok := c.cache[q]
	c.mu.Unlock()
	if !ok || now.Before(item.at) || now.Sub(item.at) >= freshness {
		if kind == "movie" {
			return "Refresh the movie title with the same optional year in the dashboard."
		}
		if name == "episode" {
			return "Refresh TV with the series and SxxExx in the dashboard."
		}
		return "Refresh the TV series in the dashboard."
	}
	var detail string
	switch name {
	case "show":
		return item.label
	case "episode":
		detail = item.episode
	case "nextair":
		if item.nextAt.After(now) {
			detail = item.next
		} else {
			detail = "No upcoming airtime in this snapshot."
		}
	case "movie":
		detail = item.runtime
	case "cast":
		detail = item.cast
	case "director":
		detail = item.director
	}
	if detail == "" {
		detail = "No metadata listed."
	}
	return item.label + " • " + detail
}

// MovieConfigured reports whether the operator supplied a movie API key.
func (c *Client) MovieConfigured() bool { return c.key != "" }
