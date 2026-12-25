package preview

import (
	"github.com/night5037/e/internal/config"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/night5037/e/internal/command"
)

func TestOfflineTwitchUtilities(t *testing.T) {
	for _, tc := range []struct{ line, want string }{
		{"~channel", "https://www.twitch.tv/yourragegaming"},
		{"~CHANNEL Some_User42", "https://www.twitch.tv/some_user42"},
		{"~schedule", "https://www.twitch.tv/yourragegaming/schedule"},
		{"~schedule Some_User42", "https://www.twitch.tv/some_user42/schedule"},
		{"~vods", "https://www.twitch.tv/yourragegaming/videos?filter=archives&sort=time"},
		{"~vods Some_User42", "https://www.twitch.tv/some_user42/videos?filter=archives&sort=time"},
		{"~channelid", "yourragegaming • 36926489"},
		{"~channelid YourRageGaming", "yourragegaming • 36926489"},
		{"~channelid SomeoneElse", "Only the configured channel ID is available offline."},
	} {
		r, err := command.Parse(command.Input{Text: tc.line})
		if err != nil {
			t.Fatalf("parse %q: %v", tc.line, err)
		}
		got := twitchUtility("guest", r.Command.Name, r.Args, time.Time{})
		if got != tc.want {
			t.Errorf("%q got %q, want %q", tc.line, got, tc.want)
		}
	}
}

func TestOfflineTwitchRejectsNonLogins(t *testing.T) {
	for _, args := range [][]string{{""}, {"../directory"}, {"test?filter=clips"}, {"a#b"}, {"@user"}, {"https://example.com"}, {"first", "second"}, {"example\nuser"}, {strings.Repeat("a", 26)}, {"Kai"}} {
		if got := twitchUtility("you", "channel", args, time.Time{}); strings.Contains(got, "https://") {
			t.Errorf("made a URL from %q", args)
		}
	}
	if got := twitchUtility("you", "viewers", nil, time.Time{}); got != "" {
		t.Errorf("unexpected live data %q", got)
	}
}

func TestPublicSnapshot(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenSession(filepath.Join(dir, "channel.local.json"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	viewers, seconds, enabled := 123, 5, true
	d := ChannelSnapshot{Fetched: now, BroadcasterID: BroadcasterID, Title: "Holiday", Game: "Just Chatting", Language: "en", Tags: []string{"a", "b", "c", "d", "e", "f"}, Created: now.AddDate(-10, 0, 0), Stream: &StreamRecord{UserID: BroadcasterID, Started: now.Add(-2 * time.Hour), Viewers: &viewers}, Chat: &ChatRecord{ID: BroadcasterID, Slow: &enabled, Seconds: &seconds}}
	if err := config.WriteLocal(filepath.Join(dir, SnapshotFile), d); err != nil {
		t.Fatal(err)
	}
	for line, want := range map[string]string{"~si": "Holiday", "~uptime": "2h", "~viewers": "123", "~category": "Just Chatting", "~channelage": "2016", "~slowmode": "5s", "~followmode": "unknown", "~tags": "a, b, c, d, e", "~streamlanguage": "en", "~title guest": "only"} {
		got, _ := s.Try(t.Context(), "guest", line, true, true, now)
		if !strings.Contains(got, want) {
			t.Fatal(line, got)
		}
	}
	got, _ := s.Try(t.Context(), "guest", "~title", true, true, now.Add(16*time.Minute))
	if strings.Contains(got, "Holiday") || !strings.Contains(got, "Refresh") {
		t.Fatal("stale data", got)
	}
}
