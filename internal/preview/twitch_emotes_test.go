package preview

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/night5037/e/internal/config"
)

func TestTwitchEmoteSnapshot(t *testing.T) {
	dir := t.TempDir()
	s := &Session{path: filepath.Join(dir, "channel.json")}
	file := filepath.Join(dir, TwitchEmotesFile)
	now := time.Now().UTC()
	if s.twitchEntries(now) != nil {
		t.Fatal("absent file treated as empty channel")
	}
	write := func(snapshot TwitchEmoteSnapshot) {
		t.Helper()
		if err := config.WriteLocal(file, snapshot); err != nil {
			t.Fatal(err)
		}
	}
	snap := TwitchEmoteSnapshot{BroadcasterID: BroadcasterID, Fetched: now, Entries: []TwitchEmoteEntry{}}
	write(snap)
	if got := s.twitchEmotes(nil, now); !strings.Contains(got, "0 Twitch") {
		t.Fatal(got)
	}
	for i, kind := range []string{"follower", "subscriptions", "subscriptions"} {
		e := TwitchEmoteEntry{ID: []string{"11", "22", "33"}[i], Name: []string{"wave", "cool", "jump"}[i], Type: kind, Animated: i == 1}
		e.URL = e.CDN()
		snap.Entries = append(snap.Entries, e)
	}
	write(snap)
	if got := s.twitchEmotes([]string{"YourRageGaming"}, now); !strings.Contains(got, "3 Twitch") || !strings.Contains(got, "subscriptions 2 • follower 1") {
		t.Fatal(got)
	}
	if got := s.twitchEmotes([]string{"other"}, now); !strings.Contains(got, "Usage") {
		t.Fatal(got)
	}
	for _, at := range []time.Time{now.Add(-time.Second), now.Add(15 * time.Minute)} {
		if s.twitchEntries(at) != nil {
			t.Fatal("invalid time")
		}
	}
	for _, alter := range []func(*TwitchEmoteSnapshot){
		func(s *TwitchEmoteSnapshot) { s.BroadcasterID = "1" },
		func(s *TwitchEmoteSnapshot) { s.Entries[0].URL = "https://example.org/" },
		func(s *TwitchEmoteSnapshot) { s.Entries[0].Name = "bad @name" },
		func(s *TwitchEmoteSnapshot) { s.Entries[0].Type = "junk" },
		func(s *TwitchEmoteSnapshot) { s.Entries[0] = s.Entries[1] },
		func(s *TwitchEmoteSnapshot) { s.Entries = nil },
	} {
		invalid := snap
		invalid.Entries = append([]TwitchEmoteEntry{}, snap.Entries...)
		alter(&invalid)
		write(invalid)
		if s.twitchEntries(now) != nil {
			t.Fatal("accepted invalid emote snapshot")
		}
	}
	if err := os.WriteFile(file, make([]byte, 513<<10), 0600); err != nil {
		t.Fatal(err)
	}
	if s.twitchEntries(now) != nil {
		t.Fatal("accepted oversized file")
	}
}
