package preview

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

const TwitchEmotesFile = "twitch-emotes.local.json"

type TwitchEmoteEntry struct {
	Name, ID, URL, Type string
	Animated            bool
}

type TwitchEmoteSnapshot struct {
	BroadcasterID string
	Fetched       time.Time
	Entries       []TwitchEmoteEntry
}

// Use the Twitch CDN template with fixed host and path components. Never
// forward provider URLs or accept a different destination from local storage.
func (e TwitchEmoteEntry) CDN() string {
	format := "static"
	if e.Animated {
		format = "animated"
	}
	return "https://static-cdn.jtvnw.net/emoticons/v2/" + e.ID + "/" + format + "/dark/3.0"
}

var (
	twitchEmoteID    = regexp.MustCompile("^[A-Za-z0-9_-]{1,80}$")
	twitchEmoteName  = regexp.MustCompile("^[A-Za-z0-9_]{1,64}$")
	twitchEmoteTypes = []string{"subscriptions", "follower", "bitstier", "channelpoints", "rewards", "hypetrain", "prime", "turbo", "smilies", "globals", "owl2019", "twofactor", "limitedtime", "none"}
)

func (d TwitchEmoteSnapshot) Valid(now time.Time) bool {
	if d.BroadcasterID != BroadcasterID || d.Fetched.IsZero() || d.Fetched.After(now) || now.Sub(d.Fetched) >= 15*time.Minute || d.Entries == nil || len(d.Entries) > 1024 {
		return false
	}
	ids := make(map[string]bool, len(d.Entries))
	for _, e := range d.Entries {
		if !twitchEmoteID.MatchString(e.ID) || !twitchEmoteName.MatchString(e.Name) || e.URL != e.CDN() || !slices.Contains(twitchEmoteTypes, e.Type) || ids[e.ID] {
			return false
		}
		ids[e.ID] = true
	}
	return true
}

// A nil slice indicates unavailable data. A non-nil empty slice is a verified
// channel response with no custom emotes.
func (s *Session) twitchEntries(now time.Time) []TwitchEmoteEntry {
	if s.path == "" {
		return nil
	}
	f, err := os.Open(filepath.Join(filepath.Dir(s.path), TwitchEmotesFile))
	if err != nil {
		return nil
	}
	defer f.Close()
	const limit = 512 << 10
	body, err := io.ReadAll(io.LimitReader(f, limit+1))
	var snap TwitchEmoteSnapshot
	if err != nil || len(body) > limit || json.Unmarshal(body, &snap) != nil || !snap.Valid(now) {
		return nil
	}
	return snap.Entries
}

func (s *Session) twitchEmotes(args []string, now time.Time) string {
	if len(args) > 1 || len(args) == 1 && !strings.EqualFold(args[0], Channel) {
		return "Usage ~twitchemotes [yourragegaming]"
	}
	entries := s.twitchEntries(now)
	if entries == nil {
		return "No recent Twitch emote data. Use Refresh channel data in RageGPT Sign In on Windows."
	}
	counts := make(map[string]int)
	for _, e := range entries {
		counts[e.Type]++
	}
	parts := []string{fmt.Sprintf("%s • %d Twitch channel emotes (snapshot)", Channel, len(entries))}
	for _, kind := range twitchEmoteTypes {
		if n := counts[kind]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", kind, n))
		}
	}
	return strings.Join(parts, " • ")
}
