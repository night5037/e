// Package translation talks only to an operator-enabled local LibreTranslate.
package translation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"
)

type Client struct {
	mu        sync.Mutex
	http      *http.Client
	key, text string
	at        time.Time
	busy      bool
}

func New() *Client {
	return &Client{http: &http.Client{Transport: &http.Transport{Proxy: nil}, Timeout: 3500 * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

var lang = regexp.MustCompile("^[a-z]{2,3}$")
var unavailable = errors.New("local translation unavailable")

func (c *Client) Refresh(ctx context.Context, key string) (time.Time, error) {
	target, phrase, ok := strings.Cut(key, " ")
	if !ok || !lang.MatchString(target) || strings.TrimSpace(phrase) == "" || len(key) > 80 || os.Getenv("RAGEGPT_LOCAL_TRANSLATE") != "1" {
		return time.Time{}, unavailable
	}
	c.mu.Lock()
	if c.busy {
		c.mu.Unlock()
		return time.Time{}, unavailable
	}
	c.busy = true
	c.mu.Unlock()
	defer func() { c.mu.Lock(); c.busy = false; c.mu.Unlock() }()
	data, _ := json.Marshal(map[string]string{"q": phrase, "source": "auto", "target": target, "format": "text"})
	req, err := http.NewRequestWithContext(ctx, "POST", "http://127.0.0.1:5000/translate", bytes.NewReader(data))
	if err != nil {
		return time.Time{}, unavailable
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return time.Time{}, unavailable
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4097))
	var value struct{ TranslatedText string }
	if resp.StatusCode != 200 || err != nil || len(raw) > 4096 || json.Unmarshal(raw, &value) != nil {
		return time.Time{}, unavailable
	}
	text := strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '@' || unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return ' '
		}
		return r
	}, value.TranslatedText))
	if text == "" || len([]rune(text)) > 320 {
		return time.Time{}, unavailable
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.key = key
	c.text = text
	c.at = time.Now().UTC()
	return c.at, nil
}
func (c *Client) Lookup(name string, args []string, now time.Time) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if name == "translate" && len(args) == 2 && c.key == strings.Join(args, " ") && !now.Before(c.at) && now.Sub(c.at) < 5*time.Minute {
		return "Local translation • " + c.text
	}
	return "Use Local translation in the dashboard with a target code and public text, e.g. es Hello."
}
