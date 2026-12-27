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

func (c *channelCache) watch(ctx context.Context, auth *twitchauth.Session) {
	for ctx.Err() == nil {
		check, cancel := context.WithTimeout(ctx, 10*time.Second)
		data, err := auth.LiveChannel(check)
		cancel()
		if err == nil && data.BroadcasterID == preview.BroadcasterID {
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
