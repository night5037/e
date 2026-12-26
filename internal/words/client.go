// Package words caches short dictionary entries from https://dictionaryapi.dev/.
// An operator submits one English word per refresh. Lookups never send chat.
package words

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	endpoint    = "https://api.dictionaryapi.dev/api/v2/entries/en/"
	ttl         = 6 * time.Hour
	maxWords    = 64
	maxResponse = 256 << 10
)

var (
	ErrInvalid     = errors.New("Enter one English word.")
	ErrBusy        = errors.New("Dictionary refresh rate limited. Try later.")
	ErrMissing     = errors.New("No dictionary entry for this word.")
	ErrUnavailable = errors.New("Dictionary unavailable.")
	wordPattern    = regexp.MustCompile(`^[a-z]+(?:[-'][a-z]+)*$`)
	relatedPattern = regexp.MustCompile(`^[\pL][\pL\pM '’.-]{0,39}$`)
)

type Client struct {
	mu      sync.Mutex
	http    *http.Client
	entries map[string]entry
	retry   time.Time
}
type entry struct {
	at                 time.Time
	definition         string
	synonyms, antonyms []string
	credit             string
}
type related struct {
	Synonyms, Antonyms []string
}
type response struct {
	Word       string
	License    struct{ Name string }
	SourceURLs []string
	Meanings   []struct {
		related
		Definitions []struct {
			related
			Definition string
		}
	}
}

func New() *Client {
	return &Client{entries: make(map[string]entry), http: &http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func normalize(raw string) string {
	s := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(raw), "’", "'"))
	if len(s) > 48 || !wordPattern.MatchString(s) {
		return ""
	}
	return s
}
func clean(raw string) string {
	if strings.ContainsAny(raw, "@<>") || strings.IndexFunc(raw, func(r rune) bool { return unicode.Is(unicode.Cf, r) || unicode.IsControl(r) && !unicode.IsSpace(r) }) >= 0 {
		return ""
	}
	text := strings.Join(strings.Fields(raw), " ")
	if strings.Contains(text, "://") {
		return ""
	}
	if r := []rune(text); len(r) > 160 {
		return string(r[:159]) + "…"
	}
	return text
}
func appendTerms(out, terms []string, word string) []string {
	for _, term := range terms {
		if len(out) >= 3 {
			break
		}
		term = clean(term)
		if !relatedPattern.MatchString(term) || strings.EqualFold(term, word) {
			continue
		}
		duplicate := false
		for _, prev := range out {
			if strings.EqualFold(term, prev) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			out = append(out, term)
		}
	}
	return out
}
func (e *entry) add(r related, word string) {
	e.synonyms = appendTerms(e.synonyms, r.Synonyms, word)
	e.antonyms = appendTerms(e.antonyms, r.Antonyms, word)
}
func decode(raw []byte, word string, at time.Time) (entry, error) {
	var rows []response
	if json.Unmarshal(raw, &rows) != nil {
		return entry{}, ErrUnavailable
	}
	e := entry{at: at, credit: "dictionaryapi.dev"}
	for _, row := range rows {
		if normalize(row.Word) != word {
			continue
		}
		for _, source := range row.SourceURLs {
			if strings.HasPrefix(source, "https://en.wiktionary.org/wiki/") {
				e.credit = "dictionaryapi.dev • https://en.wiktionary.org/wiki/" + url.PathEscape(word)
				if row.License.Name == "CC BY-SA 3.0" || row.License.Name == "CC BY-SA 4.0" {
					e.credit += " • " + row.License.Name
				}
				break
			}
		}
		for _, m := range row.Meanings {
			e.add(m.related, word)
			for _, d := range m.Definitions {
				if e.definition == "" {
					e.definition = clean(d.Definition)
				}
				e.add(d.related, word)
			}
		}
	}
	if e.definition == "" && len(e.synonyms)+len(e.antonyms) == 0 {
		return entry{}, ErrMissing
	}
	return e, nil
}
func (c *Client) Refresh(ctx context.Context, key string) (time.Time, error) {
	word := normalize(key)
	if word == "" {
		return time.Time{}, ErrInvalid
	}
	now := time.Now().UTC()
	c.mu.Lock()
	if e, ok := c.entries[word]; ok && now.Before(e.at.Add(ttl)) {
		c.mu.Unlock()
		return e.at, nil
	}
	if now.Before(c.retry) {
		c.mu.Unlock()
		return time.Time{}, ErrBusy
	}
	c.retry = now.Add(7 * time.Second)
	c.mu.Unlock()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+url.PathEscape(word), nil)
	if err != nil {
		return time.Time{}, ErrUnavailable
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "RageGPT/1 (public dictionary preview)")
	res, err := c.http.Do(req)
	if err != nil {
		return time.Time{}, ErrUnavailable
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusNotFound:
		return time.Time{}, ErrMissing
	case http.StatusTooManyRequests:
		c.mu.Lock()
		c.retry = time.Now().Add(5 * time.Minute)
		c.mu.Unlock()
		return time.Time{}, ErrBusy
	case http.StatusOK:
	default:
		return time.Time{}, ErrUnavailable
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxResponse+1))
	if err != nil || len(body) > maxResponse {
		return time.Time{}, ErrUnavailable
	}
	e, err := decode(body, word, now)
	if err != nil {
		return time.Time{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	oldest := ""
	for k, v := range c.entries {
		if !now.Before(v.at.Add(ttl)) {
			delete(c.entries, k)
			continue
		}
		if oldest == "" || v.at.Before(c.entries[oldest].at) {
			oldest = k
		}
	}
	if len(c.entries) >= maxWords {
		delete(c.entries, oldest)
	}
	c.entries[word] = e
	return now, nil
}
func (c *Client) Lookup(name string, args []string, now time.Time) string {
	if len(args) != 1 || normalize(args[0]) == "" {
		return ErrInvalid.Error()
	}
	word := normalize(args[0])
	c.mu.Lock()
	e, ok := c.entries[word]
	c.mu.Unlock()
	if !ok || now.Before(e.at) || !now.Before(e.at.Add(ttl)) {
		return "Refresh this word in the dictionary dashboard."
	}
	var text string
	switch name {
	case "define":
		text = e.definition
		if text == "" {
			text = "No definition listed."
		}
	case "synonyms":
		text = strings.Join(e.synonyms, ", ")
		if text == "" {
			text = "No synonyms listed."
		}
	case "antonyms":
		text = strings.Join(e.antonyms, ", ")
		if text == "" {
			text = "No antonyms listed."
		}
	default:
		return ""
	}
	return word + " • " + text + " • " + e.credit
}
