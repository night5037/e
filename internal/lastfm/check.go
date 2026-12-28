package lastfm

import (
	"context"
	"strings"
	"time"
)

// Exercise public metadata on an isolated client. No Twitch account, chat
// message, provider response or API key is included in the status result.
func CheckCharts(ctx context.Context) string {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	c := New()
	call := func(name string, args ...string) string {
		select {
		case <-ctx.Done():
			return ""
		case <-time.After(350 * time.Millisecond):
		}
		return c.Chat(ctx, "check", "check", name, args)
	}
	if !strings.HasPrefix(call("linklastfm", "rj"), "Linked public") {
		return "Profile lookup unavailable"
	}
	if !strings.Contains(call("topartists"), " 15. ") {
		return "Artist chart unavailable"
	}
	if !strings.Contains(call("toptracks"), " 15. ") {
		return "Song chart unavailable"
	}
	artist := c.users["check"].charts["overall"].rows[0].Name
	if !strings.Contains(call("whoknows", artist), " 1. rj (") {
		return "Artist plays unavailable"
	}
	if !strings.Contains(call("whoknows"), " 1. rj (") {
		return "Recent track plays unavailable"
	}
	return "Passed"
}
