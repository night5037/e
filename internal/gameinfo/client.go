// Package gameinfo caches manually requested Steam and PokéAPI metadata.
// No artwork, purchase links, account identifiers or API keys are required.
package gameinfo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	store    = "https://store.steampowered.com/api/"
	stats    = "https://api.steampowered.com/ISteamUserStats/GetNumberOfCurrentPlayers/v1/?appid="
	dex      = "https://pokeapi.co/api/v2/pokemon/"
	capacity = 32
	maxBytes = 1 << 20
)

var (
	invalid     = errors.New("enter an exact Steam game title, numeric AppID, or pokemon:name")
	busy        = errors.New("games refresh is rate limited")
	unavailable = errors.New("no verified game data available")
	number      = regexp.MustCompile(`^[0-9]+$`)
	slug        = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

type snapshot struct {
	at      time.Time
	ttl     time.Duration
	alias   string
	replies map[string]string
}

type Client struct {
	mu    sync.Mutex
	http  *http.Client
	data  map[string]snapshot
	retry time.Time
}

func New() *Client {
	return &Client{http: &http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, data: map[string]snapshot{}}
}

func valid(s string, n int) bool {
	return s != "" && len(s) <= n && utf8.ValidString(s) && strings.IndexFunc(s, func(r rune) bool { return !unicode.IsPrint(r) || strings.ContainsRune("@<>|", r) }) < 0
}

func title(s string) string {
	s = strings.ToLower(strings.Join(strings.Fields(strings.NewReplacer("™", "", "®", "", "©", "").Replace(s)), " "))
	if alias, ok := gameAliases[s]; ok {
		return alias
	}
	return s
}

func classify(raw string) (string, string) {
	raw = strings.TrimSpace(raw)
	if !valid(raw, 88) {
		return "", ""
	}
	key := strings.ToLower(raw)
	if value, ok := strings.CutPrefix(key, "pokemon:"); ok {
		value = pokemonKey(value)
		if slug.MatchString(value) {
			return "pokemon", value
		}
		return "", ""
	}
	kind := "game"
	if strings.HasPrefix(key, "players:") {
		kind = "steamplayers"
		key = strings.TrimSpace(strings.TrimPrefix(key, "players:"))
	} else if strings.HasPrefix(key, "game:") {
		key = strings.TrimSpace(strings.TrimPrefix(key, "game:"))
	} else if number.MatchString(key) {
		kind = "steamplayers"
	}
	if len(key) > 80 || titleKey(key) == "" {
		return "", ""
	}
	if number.MatchString(key) {
		id, err := strconv.ParseUint(key, 10, 32)
		if err != nil || id == 0 || key[0] == '0' {
			return "", ""
		}
		return kind, key
	}
	return kind, title(key)
}

func (c *Client) get(ctx context.Context, endpoint string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return unavailable
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "RageGPT/1 (public game metadata)")
	r, err := c.http.Do(req)
	if err != nil {
		return unavailable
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
		return busy
	}
	if r.StatusCode != http.StatusOK {
		return unavailable
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, maxBytes+1))
	if err != nil || len(b) > maxBytes || json.Unmarshal(b, out) != nil {
		return unavailable
	}
	return nil
}

func (s snapshot) fresh(now time.Time) bool { return !now.Before(s.at) && now.Before(s.at.Add(s.ttl)) }

func (c *Client) find(key string, now time.Time) (snapshot, bool) {
	for k, s := range c.data {
		if (k == key || s.alias == key) && s.fresh(now) {
			return s, true
		}
	}
	return snapshot{}, false
}

func (c *Client) Refresh(ctx context.Context, key string) (time.Time, error) {
	kind, term := classify(key)
	if term == "" {
		return time.Time{}, invalid
	}
	cacheKey := kind + ":" + term
	now := time.Now().UTC()
	c.mu.Lock()
	if s, ok := c.find(cacheKey, now); ok {
		c.mu.Unlock()
		return s.at, nil
	}
	if now.Before(c.retry) {
		c.mu.Unlock()
		return time.Time{}, busy
	}
	c.retry = now.Add(3 * time.Second)
	c.mu.Unlock()

	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	s := snapshot{at: now, ttl: time.Hour, replies: map[string]string{}}
	var err error
	switch kind {
	case "pokemon":
		err = c.pokemon(ctx, term, &s)
	case "steamplayers":
		var id string
		id, err = c.findApp(ctx, term)
		if err == nil {
			err = c.players(ctx, id, &s)
		}
	default:
		err = c.game(ctx, term, &s)
	}
	if err != nil {
		return time.Time{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	oldest := ""
	for k, e := range c.data {
		if !e.fresh(now) {
			delete(c.data, k)
			continue
		}
		if oldest == "" || e.at.Before(c.data[oldest].at) {
			oldest = k
		}
	}
	if len(c.data) >= capacity {
		delete(c.data, oldest)
	}
	c.data[cacheKey] = s
	return now, nil
}

// https://partner.steamgames.com/doc/webapi/ISteamUserStats#GetNumberOfCurrentPlayers
func (c *Client) players(ctx context.Context, id string, s *snapshot) error {
	var p struct {
		Response struct {
			Result int
			Count  *uint64 `json:"player_count"`
		}
	}
	if err := c.get(ctx, stats+id, &p); err != nil {
		return err
	}
	if p.Response.Result != 1 || p.Response.Count == nil {
		return unavailable
	}
	s.ttl = time.Minute
	s.replies["steamplayers"] = fmt.Sprintf("Steam AppID %s • %d concurrent players • %s UTC", id, *p.Response.Count, s.at.Format("15:04:05"))
	return nil
}

// https://pokeapi.co/docs/v2#pokemon
func (c *Client) pokemon(ctx context.Context, term string, s *snapshot) error {
	var p struct {
		ID    uint32
		Name  string
		Types []struct {
			Slot int
			Type struct{ Name string }
		}
	}
	if err := c.get(ctx, dex+term+"/", &p); err != nil {
		return err
	}
	id := fmt.Sprint(p.ID)
	if p.ID == 0 || !slug.MatchString(p.Name) || len(p.Name) > 64 || (term != id && term != p.Name) || len(p.Types) < 1 || len(p.Types) > 2 {
		return unavailable
	}
	types := make([]string, len(p.Types))
	for _, v := range p.Types {
		if v.Slot < 1 || v.Slot > len(types) || types[v.Slot-1] != "" || !slug.MatchString(v.Type.Name) || len(v.Type.Name) > 24 {
			return unavailable
		}
		types[v.Slot-1] = v.Type.Name
	}
	s.ttl = 24 * time.Hour
	s.alias = "pokemon:" + id
	if term == id {
		s.alias = "pokemon:" + p.Name
	}
	s.replies["pokemon"] = fmt.Sprintf("PokéAPI • #%d %s • %s", p.ID, p.Name, strings.Join(types, " / "))
	return nil
}

// Steam's storefront JSON is best-effort. Never assume the first search hit
// is the requested game. Check the identity again on the details response.
func (c *Client) findApp(ctx context.Context, term string) (string, error) {
	if number.MatchString(term) {
		return term, nil
	}

	var hits struct {
		Items []struct {
			Type, Name string
			ID         uint32
		}
	}
	if err := c.get(ctx, store+"storesearch/?term="+url.QueryEscape(term)+"&l=english&cc=US", &hits); err != nil {
		return "", err
	}
	var id uint32
	for _, item := range hits.Items {
		if item.Type != "app" || item.ID == 0 || !valid(item.Name, 100) || titleKey(title(item.Name)) != titleKey(term) {
			continue
		}
		if id != 0 && id != item.ID {
			return "", unavailable
		}
		id = item.ID
	}
	if id == 0 {
		return "", unavailable
	}
	return fmt.Sprint(id), nil
}
func (c *Client) game(ctx context.Context, term string, s *snapshot) error {
	key, err := c.findApp(ctx, term)
	if err != nil {
		return err
	}
	var result map[string]struct {
		Success bool
		Data    struct {
			Type, Name string
			AppID      uint32 `json:"steam_appid"`
			Genres     []struct{ Description string }
			Developers []string
			Platforms  struct{ Windows, Mac, Linux bool }
			Release    struct {
				Date string
				Soon bool `json:"coming_soon"`
			} `json:"release_date"`
		}
	}
	if err := c.get(ctx, store+"appdetails?appids="+key+"&l=english&cc=US", &result); err != nil {
		return err
	}
	row := result[key]
	d := row.Data
	if !row.Success || d.Type != "game" || fmt.Sprint(d.AppID) != key || !valid(d.Name, 100) || (!number.MatchString(term) && titleKey(title(d.Name)) != titleKey(term)) {
		return unavailable
	}
	prefix := d.Name + " • Steam • "
	var genres, developers, platforms []string
	for _, g := range d.Genres {
		if valid(g.Description, 40) && len(genres) < 4 {
			genres = append(genres, g.Description)
		}
	}
	for _, dev := range d.Developers {
		if valid(dev, 60) && len(developers) < 3 {
			developers = append(developers, dev)
		}
	}
	if d.Platforms.Windows {
		platforms = append(platforms, "Windows")
	}
	if d.Platforms.Mac {
		platforms = append(platforms, "macOS")
	}
	if d.Platforms.Linux {
		platforms = append(platforms, "Linux")
	}
	s.replies["gameinfo"] = prefix + "AppID " + key + " • " + list(genres, "genre")
	s.replies["developer"] = prefix + list(developers, "developer")
	s.replies["platforms"] = prefix + list(platforms, "platforms")
	date := d.Release.Date
	if !valid(date, 64) {
		date = "release date unavailable"
	} else if d.Release.Soon {
		date = "announced " + date
	}
	s.replies["release"] = prefix + "store listing • " + date
	return nil
}

func list(values []string, field string) string {
	if len(values) == 0 {
		return field + " unavailable"
	}
	return strings.Join(values, ", ")
}

// Lookup is read-only. Only a manual Refresh may contact a provider.
func (c *Client) Lookup(name string, args []string, now time.Time) string {
	if len(args) < 1 || len(args) > 2 || len(args) == 2 && name != "release" {
		return "Check -help " + name + "."
	}
	key := "game:" + title(args[0])
	hint := "the exact Steam title"
	switch name {
	case "steamplayers":
		key = "steamplayers:" + title(args[0])
		hint = "the numeric Steam AppID"
	case "pokemon":
		key = "pokemon:" + pokemonKey(args[0])
		hint = "pokemon:name or pokemon:number"
	case "release":
		if len(args) == 2 && !strings.EqualFold(args[1], "pc") {
			return "Steam lists a store release date only. Platform-specific dates are unavailable."
		}
	case "gameinfo", "platforms", "developer":
	default:
		return ""
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if s, ok := c.find(key, now); ok {
		return s.replies[name]
	}
	return "Refresh " + hint + " in the games dashboard."
}
