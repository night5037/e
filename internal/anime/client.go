// Package anime caches exact public AniList metadata on explicit refresh.
// https://anilist.gitbook.io/anilist-apiv2-docs/docs/reference/object/media
package anime

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	endpoint = "https://graphql.anilist.co"
	ttl      = 15 * time.Minute
	limit    = 64 << 10
	query    = `query RageGPT($name:String!,$kind:MediaType!) {
 Page(page:1,perPage:10) {
 media(search:$name,type:$kind,isAdult:false,genre_not_in:["Hentai","Ecchi"]) {
 id type isAdult genres title { english romaji native } format status startDate { year }
 episodes volumes studios(isMain:true) { nodes { name } }
 nextAiringEpisode { episode airingAt }
 }
 }
 }`
)

var (
	invalid     = errors.New("enter an anime title or manga:title")
	busy        = errors.New("AniList refresh temporarily limited")
	unavailable = errors.New("no verified AniList result")
)

type media struct {
	ID                   int
	Type, Format, Status string
	IsAdult              *bool
	Genres               []string
	Title                struct{ English, Romaji, Native string }
	StartDate            struct{ Year int }
	Episodes, Volumes    int
	Studios              struct{ Nodes []struct{ Name string } }
	NextAiringEpisode    struct {
		Episode  int
		AiringAt int64
	}
}
type entry struct {
	at              time.Time
	summary, studio string
	episode         int
	next            time.Time
}

type Client struct {
	mu    sync.Mutex
	http  *http.Client
	cache map[string]entry
	retry time.Time
}

func New() *Client {
	return &Client{cache: map[string]entry{}, http: &http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func valid(s string) bool {
	return s != "" && len(s) <= 80 && utf8.ValidString(s) && strings.IndexFunc(s, func(r rune) bool { return !unicode.IsPrint(r) || strings.ContainsRune("@<>|", r) }) < 0
}

var aliases = map[string]string{
	"jjk": "jujutsu kaisen", "aot": "attack on titan", "snk": "attack on titan", "mha": "my hero academia", "bnha": "my hero academia", "hxh": "hunter x hunter", "dbz": "dragon ball z", "dbs": "dragon ball super", "opm": "one-punch man", "fmab": "fullmetal alchemist: brotherhood", "fma": "fullmetal alchemist", "csm": "chainsaw man", "kny": "demon slayer: kimetsu no yaiba", "demon slayer": "demon slayer: kimetsu no yaiba", "sxf": "spy x family", "spy family": "spy x family", "sao": "sword art online", "nge": "neon genesis evangelion", "op": "one piece", "bl": "blue lock", "tpn": "the promised neverland", "tybw": "bleach: thousand-year blood war", "ds": "demon slayer: kimetsu no yaiba",
}

func searchTitle(s string) string {
	value := canonical(s)
	if title, ok := aliases[strings.ReplaceAll(value, ".", "")]; ok {
		return title
	}
	return value
}
func identity(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '×' {
			return 'x'
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}
func canonical(s string) string          { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }
func (e entry) fresh(now time.Time) bool { return !now.Before(e.at) && now.Before(e.at.Add(ttl)) }
func (c *Client) Refresh(ctx context.Context, key string) (time.Time, error) {
	kind := "ANIME"
	key = strings.TrimSpace(key)
	if !valid(key) {
		return time.Time{}, invalid
	}
	name := canonical(key)
	if strings.HasPrefix(name, "manga:") {
		kind = "MANGA"
		name = strings.TrimSpace(name[6:])
	} else {
		name = strings.TrimSpace(strings.TrimPrefix(name, "anime:"))
	}
	name = searchTitle(name)
	if identity(name) == "" {
		return time.Time{}, invalid
	}
	key = kind + ":" + name
	now := time.Now().UTC()
	c.mu.Lock()
	if e, ok := c.cache[key]; ok && e.fresh(now) {
		c.mu.Unlock()
		return e.at, nil
	}
	if now.Before(c.retry) {
		c.mu.Unlock()
		return time.Time{}, busy
	}
	c.retry = now.Add(3 * time.Second)
	c.mu.Unlock()

	// Always bind user input as variables. No search term enters the query text.
	body, err := json.Marshal(map[string]any{"query": query, "variables": map[string]string{"kind": kind, "name": name}})
	if err != nil {
		return time.Time{}, invalid
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return time.Time{}, unavailable
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "RageGPT/1 (metadata lookup)")
	r, err := c.http.Do(req)
	if err != nil {
		return time.Time{}, unavailable
	}
	defer r.Body.Close()
	if r.StatusCode == http.StatusTooManyRequests {
		delay, err := strconv.ParseInt(r.Header.Get("Retry-After"), 10, 32)
		until := time.Now().Add(2 * time.Minute)
		if err == nil && delay > 0 {
			until = time.Now().Add(time.Duration(delay) * time.Second)
		} else if d, e := http.ParseTime(r.Header.Get("Retry-After")); e == nil && d.After(until) {
			until = d
		}
		c.mu.Lock()
		if until.After(c.retry) {
			c.retry = until
		}
		c.mu.Unlock()
		return time.Time{}, busy
	}
	if r.StatusCode != http.StatusOK {
		return time.Time{}, unavailable
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	var response struct {
		Errors []json.RawMessage
		Data   struct{ Page struct{ Media []media } }
	}
	if err != nil || len(b) > limit || json.Unmarshal(b, &response) != nil || len(response.Errors) > 0 {
		return time.Time{}, unavailable
	}
	var selected entry
	best, matches := 0, 0
	for _, m := range response.Data.Page.Media {
		if m.ID <= 0 || m.Type != kind || m.IsAdult == nil || *m.IsAdult || m.Genres == nil {
			continue
		}
		allowed := true
		for _, g := range m.Genres {
			if strings.EqualFold(g, "Hentai") || strings.EqualFold(g, "Ecchi") {
				allowed = false
			}
		}
		if !allowed {
			continue
		}
		if kind == "MANGA" && m.Format != "MANGA" && m.Format != "ONE_SHOT" {
			continue
		}
		for _, n := range []string{m.Title.English, m.Title.Romaji, m.Title.Native} {
			if valid(n) && identity(n) == identity(name) {
				// Prefer a serialized manga over a same-title one-shot,
				// independent of how the service orders the results.
				priority := 1
				if kind == "MANGA" && m.Format == "MANGA" {
					priority = 2
				}
				if priority > best {
					best, matches = priority, 0
					selected = m.describe(n, now)
				}
				if priority == best {
					matches++
				}
				break
			}
		}
	}
	if matches != 1 {
		return time.Time{}, unavailable
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	oldest := ""
	for k, e := range c.cache {
		if !e.fresh(now) {
			delete(c.cache, k)
			continue
		}
		if oldest == "" || e.at.Before(c.cache[oldest].at) {
			oldest = k
		}
	}
	if len(c.cache) >= 16 {
		delete(c.cache, oldest)
	}
	c.cache[key] = selected
	return now, nil
}

func count(n int, unit string) string {
	if n <= 0 {
		return unit + " count unknown"
	}
	if n > 1 {
		unit += "s"
	}
	return fmt.Sprintf("%d %s", n, unit)
}
func (m media) describe(name string, now time.Time) entry {
	e := entry{at: now}
	prefix := "AniList • " + name + " • "
	if m.Type == "MANGA" {
		status := map[string]string{"FINISHED": "finished", "RELEASING": "publishing", "NOT_YET_RELEASED": "not yet released", "CANCELLED": "cancelled", "HIATUS": "on hiatus"}[m.Status]
		if status == "" {
			status = "status unavailable"
		}
		e.summary = prefix + status + " • " + count(m.Volumes, "volume")
		return e
	}
	format := map[string]string{"TV": "TV", "TV_SHORT": "TV short", "MOVIE": "movie", "SPECIAL": "special", "OVA": "OVA", "ONA": "ONA", "MUSIC": "music video"}[m.Format]
	if format == "" {
		format = "format unavailable"
	}
	year := "year unknown"
	if m.StartDate.Year >= 1800 && m.StartDate.Year <= 9999 {
		year = strconv.Itoa(m.StartDate.Year)
	}
	e.summary = prefix + format + " • " + year + " • " + count(m.Episodes, "episode")
	var studios []string
	for _, v := range m.Studios.Nodes {
		if valid(v.Name) && len(studios) < 3 {
			studios = append(studios, v.Name)
		}
	}
	e.studio = prefix + "main studio unavailable"
	if len(studios) > 0 {
		e.studio = prefix + strings.Join(studios, ", ")
	}
	e.episode = m.NextAiringEpisode.Episode
	e.next = time.Unix(m.NextAiringEpisode.AiringAt, 0).UTC()
	return e
}

// Lookup never requests remote data or returns images or streaming links.
func (c *Client) Lookup(name string, args []string, now time.Time) string {
	if len(args) != 1 || !valid(args[0]) {
		return "Check -help " + name + "."
	}
	kind := "ANIME"
	switch name {
	case "anime", "studio", "airing":
	case "manga":
		kind = "MANGA"
	default:
		return ""
	}
	c.mu.Lock()
	e, ok := c.cache[kind+":"+searchTitle(args[0])]
	c.mu.Unlock()
	if !ok || !e.fresh(now) {
		return "Refresh " + strings.ToLower(kind) + ":title in the AniList dashboard."
	}
	switch name {
	case "studio":
		return e.studio
	case "airing":
		if e.episode <= 0 || !e.next.After(now) || e.next.Year() > 9999 {
			return "AniList • No upcoming episode listed in this snapshot."
		}
		return fmt.Sprintf("AniList • Episode %d scheduled for %s UTC", e.episode, e.next.Format("2006-01-02 15:04"))
	default:
		return e.summary
	}
}
