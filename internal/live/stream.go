package live

import (
	"context"
	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/preview"
	"github.com/night5037/e/internal/twitchauth"
	"strings"
	"sync/atomic"
	"time"
)

const StreamNames = "streaminfo uptime title game viewers tags streamlanguage chatmode slowmode followmode channelage"

type channelCache struct {
	latest atomic.Pointer[preview.ChannelSnapshot]
}

func (c *channelCache) watch(ctx context.Context, auth *twitchauth.Session, channel string) {
	for ctx.Err() == nil {
		check, cancel := context.WithTimeout(ctx, 10*time.Second)
		var data preview.ChannelSnapshot
		var err error
		if channel == senderID {
			data, err = auth.ChannelByLogin(check, "ragegpt")
		} else {
			data, err = auth.LiveChannel(check)
		}
		cancel()
		if err == nil && data.BroadcasterID == channel {
			c.latest.Store(&data)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(45 * time.Second):
		}
	}
}
func (c *channelCache) current() *preview.ChannelSnapshot {
	d := c.latest.Load()
	if d == nil || time.Since(d.Fetched) > 75*time.Second || d.Fetched.After(time.Now()) {
		return nil
	}
	return d
}
func (c *channelCache) mode() string {
	d := c.current()
	if d == nil {
		return ""
	}
	if d.Stream == nil {
		return "Offline"
	}
	return "Live"
}
func (c *channelCache) answer(ctx context.Context, r command.Request) (string, error) {
	if len(r.Args) > 0 && !strings.EqualFold(r.Args[0], preview.Channel) {
		return "Twitch data covers yourragegaming.", nil
	}
	d := c.current()
	if d == nil {
		return "Waiting for fresh YourRAGE data from Twitch.", nil
	}
	text := d.Describe(r.Command.Name)
	if text == "" {
		return "Twitch did not report that field.", nil
	}
	return "YourRAGE • " + text, nil
}
func (c *Chat) LoadCookies(path string) error {
	if e := c.people.LoadCookies(path); e != nil {
		return e
	}
	return c.people.LoadLedger(path + ".activity")
}
func (c *Chat) login() string {
	if c.channel == senderID {
		return "ragegpt"
	}
	return preview.Channel
}
func (c *Chat) streamAnswer(ctx context.Context, r command.Request) (string, error) {
	login := c.login()
	if len(r.Args) > 0 {
		login = strings.ToLower(strings.TrimPrefix(r.Args[0], "@"))
	}
	d := c.cache.current()
	if login != c.login() || d == nil {
		auth := c.auth.Load()
		if auth == nil {
			return "Waiting for Twitch channel data.", nil
		}
		check, cancel := context.WithTimeout(ctx, 7*time.Second)
		defer cancel()
		x, e := auth.ChannelByLogin(check, login)
		if e != nil {
			return "Twitch could not load that channel. Check the login and retry.", nil
		}
		d = &x
		if login == c.login() {
			c.cache.latest.Store(d)
		}
	}
	text := d.Describe(r.Command.Name)
	if r.Command.Name == "streaminfo" {
		if d.Stream == nil {
			text = "Offline • " + d.Title + " • " + d.Game
		} else if d.Stream.Viewers != nil {
			text += " • " + d.Describe("viewers")
		}
	}
	if text == "" {
		text = "Twitch did not report that field."
	}
	return login + " • " + text, nil
}
