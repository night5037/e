package lastfm

import (
	"context"
	"fmt"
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
	c.EnableCatalog()
	playing := call("song")
	if !strings.Contains(playing, " by ") || !strings.Contains(playing, "YouTube search:") || !strings.Contains(playing, "Artist") {
		return "Song links unavailable"
	}
	p := c.users["check"]
	first := p.charts["overall"].rows[0]
	// Compare the per-listener response against the independent lifetime chart.
	want := fmt.Sprintf(" 1. %s (%s)", p.name, first.Playcount)
	artist := call("whoknows", first.Name)
	song := call("whoknows")
	var failures []string
	if !strings.Contains(artist, want) {
		failures = append(failures, "artist "+checkReason(artist))
	}
	if !strings.Contains(song, " 1. "+p.name+" (") {
		failures = append(failures, "track "+checkReason(song))
	}
	if len(failures) > 0 {
		return strings.Join(failures, ", ")
	}
	if strings.Contains(playing, "Apple Music search:") {
		return "Passed (Apple Music search fallback)"
	}
	return "Passed"
}
func checkReason(s string) string {
	switch {
	case strings.Contains(s, "no verified"):
		return "counts unavailable"
	case strings.Contains(s, "No recent"):
		return "recent lookup unavailable"
	case strings.Contains(s, "No plays"):
		return "no recorded plays"
	case strings.Contains(s, " 1. "):
		return "chart mismatch"
	default:
		return "lookup unavailable"
	}
}
