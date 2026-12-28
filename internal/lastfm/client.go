// Package lastfm verifies consent via Last.fm desktop auth. All links
// and snapshots are process-local. No session key is retained.
package lastfm

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

type profile struct {
	spotify       bool
	login         string
	counts        map[songKey]playSample
	details       map[string]detail
	charts        map[string]chart
	pending, name string
	expires       time.Time
	busy, share   bool
}
type Client struct {
	catalog     *catalog
	ranking     bool
	Visible     func(context.Context, string, string) bool
	mu          sync.Mutex
	users       map[string]*profile
	key, secret string
	http        *http.Client
}

func New() *Client {
	return &Client{users: map[string]*profile{}, key: os.Getenv("RAGEGPT_LASTFM_KEY"), secret: os.Getenv("RAGEGPT_LASTFM_SECRET"), http: &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func (c *Client) request(ctx context.Context, method string, q url.Values, signed bool, out any) bool {
	q.Set("method", method)
	q.Set("api_key", c.key)
	if signed {
		// Last.fm's required wire format excludes the response format field.
		var keys []string
		for k := range q {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		var b strings.Builder
		for _, k := range keys {
			b.WriteString(k)
			b.WriteString(q.Get(k))
		}
		b.WriteString(c.secret)
		q.Set("api_sig", fmt.Sprintf("%x", md5.Sum([]byte(b.String()))))
	}
	q.Set("format", "json")
	r, err := http.NewRequestWithContext(ctx, "GET", "https://ws.audioscrobbler.com/2.0/?"+q.Encode(), nil)
	if err != nil {
		return false
	}
	r.Header.Set("User-Agent", "RageGPT desktop preview (github.com/night5037/e)")
	resp, err := c.http.Do(r)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return false
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 524289))
	var status struct{ Error int }
	return err == nil && len(raw) <= 524288 && json.Unmarshal(raw, &status) == nil && status.Error == 0 && json.Unmarshal(raw, out) == nil
}
func (c *Client) Unlink(user string) { c.mu.Lock(); defer c.mu.Unlock(); delete(c.users, user) }
func (c *Client) Lookup(user, name string, args []string, now time.Time, blocked ...bool) string {
	if name == "unlinklastfm" {
		c.Unlink(user)
		return "Local Last.fm link and listening data cleared. Revoke app access separately on Last.fm."
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	p := c.users[user]
	if name == "linklastfm" {
		if p != nil && p.name != "" {
			return "Last.fm linked for this session. Use ?unlinkfm to disconnect."
		}
		return "Open Last.fm in desktop controls to authorize this test profile. Never paste credentials in chat."
	}
	return c.listen(user, name, args, now, len(blocked) > 0 && blocked[0])
}

var username = regexp.MustCompile("^[a-zA-Z0-9_-]{1,32}$")

const failed = "Last.fm unavailable or authorization incomplete. Check the account and retry."

func (c *Client) Action(ctx context.Context, user, action, value string) (string, string) {
	if user != "you" && user != "guest" {
		return "Choose a test profile.", ""
	}
	if action == "unlink" {
		c.Unlink(user)
		return "Local link cleared.", ""
	}
	if c.key == "" || c.secret == "" {
		return "Configure RAGEGPT_LASTFM_KEY and RAGEGPT_LASTFM_SECRET on the desktop and restart.", ""
	}
	c.mu.Lock()
	p := c.users[user]
	if p == nil {
		p = &profile{}
		c.users[user] = p
	}
	if action == "private" || action == "share" {
		defer c.mu.Unlock()
		if p.name == "" {
			return "Link first.", ""
		}
		p.share = action == "share"
		if p.share {
			return "Sharing enabled for the other test profile, including rankings.", ""
		}
		return "Sharing disabled.", ""
	}
	if p.busy {
		c.mu.Unlock()
		return "Already updating.", ""
	}
	p.busy = true
	token, expires := p.pending, p.expires
	c.mu.Unlock()
	defer func() { c.mu.Lock(); p.busy = false; c.mu.Unlock() }()
	switch action {
	case "recent", "week", "tracks", "albums", "artist", "track":
		return c.fetchDetail(ctx, user, p, action, value)
	case "artists":
		return c.artists(ctx, user, p, value)
	case "start":
		var result struct{ Token string }
		if !c.request(ctx, "auth.getToken", url.Values{}, true, &result) || result.Token == "" || len(result.Token) > 256 {
			return failed, ""
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.users[user] != p {
			return "Cancelled.", ""
		}
		p.pending = result.Token
		p.expires = time.Now().Add(10 * time.Minute)
		return "Approve on Last.fm, then confirm here for @" + user + ".", "https://www.last.fm/api/auth/?" + url.Values{"api_key": {c.key}, "token": {p.pending}}.Encode()
	case "confirm":
		if token == "" || !time.Now().Before(expires) {
			return "Start authorization again.", ""
		}
		var result struct{ Session struct{ Name, Key string } }
		if !c.request(ctx, "auth.getSession", url.Values{"token": {token}}, true, &result) || !username.MatchString(result.Session.Name) || result.Session.Key == "" {
			return failed, ""
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.users[user] != p {
			return "Cancelled.", ""
		}
		for id, other := range c.users {
			if id != user && strings.EqualFold(other.name, result.Session.Name) {
				return "Already linked to another test profile.", ""
			}
		}
		c.users[user] = &profile{name: result.Session.Name}
		return "Linked " + result.Session.Name + " to @" + user + " for this session. Sharing is off.", ""
	}
	return "Unknown Last.fm action.", ""
}
