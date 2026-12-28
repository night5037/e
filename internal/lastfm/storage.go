package lastfm

import (
	"encoding/json"
	"errors"
	"os"
	"regexp"

	"github.com/night5037/e/internal/config"
)

// Only public selections belong here. The chat ledger owns ?wk privacy.
// Never serialize profile itself: it also holds auth state and listening caches.
type chatLink struct {
	Login   string
	Name    string
	Spotify bool
}
type linkFile struct {
	Version int
	Links   map[string]chatLink
}

var twitchID = regexp.MustCompile("^[1-9][0-9]{0,19}$")
var twitchLogin = regexp.MustCompile("^[a-z0-9_]{1,25}$")
var errStorage = errors.New("Last.fm link storage unavailable")

const storageMessage = "Last.fm storage unavailable. Please retry later."

func (l chatLink) valid(id string) bool {
	return twitchID.MatchString(id) && twitchLogin.MatchString(l.Login) && username.MatchString(l.Name)
}

// LoadLinks runs once before the live sender starts. A corrupt file disables
// music only, without replacing any saved links or affecting other commands.
func (c *Client) LoadLinks(path string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.storageFailed = true
	if path == "" || len(c.users) != 0 {
		return errStorage
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if config.WriteLocal(path, linkFile{Version: 1, Links: map[string]chatLink{}}) != nil {
			return errStorage
		}
		c.path = path
		c.storageFailed = false
		return nil
	}
	var f linkFile
	if err != nil || json.Unmarshal(data, &f) != nil || f.Version != 1 || f.Links == nil || len(f.Links) > 4096 {
		return errStorage
	}
	users := make(map[string]*profile, len(f.Links))
	for id, v := range f.Links {
		if !v.valid(id) {
			return errStorage
		}
		users[id] = &profile{name: v.Name, login: v.Login, spotify: v.Spotify, share: true}
	}
	c.users = users
	c.path = path
	c.storageFailed = false
	return nil
}

// Caller holds c.mu. Write the full replacement before acknowledging a change.
func (c *Client) saveLocked() error {
	if c.storageFailed {
		return errStorage
	}
	if c.path == "" {
		return nil
	}
	f := linkFile{Version: 1, Links: make(map[string]chatLink, len(c.users))}
	for id, p := range c.users {
		v := chatLink{Login: p.login, Name: p.name, Spotify: p.spotify}
		if !v.valid(id) {
			return errStorage
		}
		f.Links[id] = v
	}
	return config.WriteLocal(c.path, f)
}

func (c *Client) replaceLocked(id string, next *profile) error {
	old := c.users[id]
	if next == nil {
		delete(c.users, id)
	} else {
		c.users[id] = next
	}
	if err := c.saveLocked(); err != nil {
		if old == nil {
			delete(c.users, id)
		} else {
			c.users[id] = old
		}
		return err
	}
	return nil
}

func (c *Client) Unlink(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.storageFailed {
		return errStorage
	}
	if c.users[id] == nil {
		return nil
	}
	return c.replaceLocked(id, nil)
}
