package history

import (
	"strings"
	"testing"
	"time"
)

func TestPublicRecap(t *testing.T) {
	now := time.Date(2026, 10, 4, 18, 0, 0, 0, time.UTC)
	early, end := now.Add(-time.Hour), now.Add(-2*time.Minute)
	start := now.Add(-10 * time.Minute)
	s := snapshot{fetched: now.Add(-time.Minute), page: page{Streams: []stream{{ID: "84", StartedAt: early, EndedAt: &end, Title: "PRIVATE"}}}, latest: detail{
		ID: "84", Channel: channelRef{"twitch", home},
		Events:     []titleChange{{At: early, Title: "PRIVATE"}, {At: start, Title: "PRIVATE"}, {At: now}},
		Categories: map[string]category{"1": {Name: "PRIVATE"}},
		Segments:   []segment{{From: early, To: start, CategoryID: "1"}, {From: start, To: end, CategoryID: "1"}, {From: now, CategoryID: "1"}},
	}}
	c := New()
	c.http = nil // Any network attempt must fail this test.
	c.cache["guest"] = s
	check := func(minutes int, want ...string) {
		t.Helper()
		got := c.Recap(minutes, now)
		for _, part := range want {
			if !strings.Contains(got, part) {
				t.Errorf("expected %q in %q", part, got)
			}
		}
		if strings.Contains(got, "PRIVATE") || minutes > 0 && strings.Contains(got, "started ") {
			t.Error(got)
		}
	}
	check(10, "Refresh")
	c.cache[home] = s
	check(0, "started 2026-10-04 17:00 UTC", "58m0s", "title updates 2", "segments begun 2", endpoint+home+"/streams/84")
	check(10, "title updates 1", "segments begun 1", "ended 2026-10-04 17:58 UTC")
	check(1, "no indexed events")
	check(1441, "Use")
	check(-1, "Use")
	s.latest.Channel.Login = "guest"
	c.cache[home] = s
	if got := c.Recap(10, now); strings.Contains(got, "title updates") || strings.Contains(got, "/84") {
		t.Error(got)
	}
	s.fetched = now.Add(-5 * time.Minute)
	s.Streams[0].EndedAt = nil
	c.cache[home] = s
	check(3, "Refresh")
	check(0, "started")
	if got := c.Recap(0, now.Add(maxAge)); !strings.Contains(got, "Refresh") {
		t.Error(got)
	}
}
