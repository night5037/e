package preview

import (
	"strings"
	"testing"
	"time"
)

func TestAnnualRecap(t *testing.T) {
	now := time.Date(2024, 12, 31, 23, 59, 0, 0, time.UTC)
	a := activityState{Days: map[string]map[string]dayTotals{
		"you": {
			"2023-12-31": {Lines: 99},
			"2024-01-01": {Lines: 1},
			"2024-02-28": {Lines: 2},
			"2024-02-29": {Lines: 3, Offline: 2},
			"2024-03-01": {Lines: 2},
			"2024-03-02": {Commands: map[string]int{"private": 3}},
			"2024-03-03": {Lines: 3},
			"2025-01-01": {Lines: 99},
		},
		"guest": {"2024-03-01": {Lines: 500}},
	}, Listed: map[string]bool{"guest": true}}
	got := a.annual("you", "", false, now)
	for _, s := range []string{"Personal YRG Wrapped", "2024 UTC", "recorded 2024-01-01 to 2024-03-03", "11 messages (2 offline)", "3 commands", "chat days 5", "longest streak 3 days", "busiest month 2024-02 (5 messages)"} {
		if !strings.Contains(got, s) {
			t.Error(s, got)
		}
	}
	for _, s := range []string{"partial", "guest", "private"} {
		if strings.Contains(got, s) {
			t.Fatal(got)
		}
	}
	got = a.annual("you", "2024", true, now)
	if !strings.Contains(got, "Community YRG Wrapped") || !strings.Contains(got, "500 messages") || strings.Contains(got, "guest") {
		t.Fatal(got)
	}
	a.Blocks = map[preferenceKey]bool{{"guest", "you"}: true}
	if got = a.annual("you", "2024", true, now); !strings.Contains(got, "No recorded activity") {
		t.Fatal(got)
	}
	for year, want := range map[string]string{"2023": "Outside", "2025": "Outside", "20a4": "four-digit"} {
		if got = a.annual("you", year, false, now); !strings.Contains(got, want) {
			t.Error(year, got)
		}
	}
	now = now.Add(24 * time.Hour)
	if got = a.annual("you", "2024", false, now); !strings.Contains(got, "partial window 2024-01-02 to 2024-12-31") || !strings.Contains(got, "10 messages") {
		t.Fatal(got)
	}
	delete(a.Days, "you")
	if got = a.annual("you", "2024", false, now); !strings.Contains(got, "~optin stats") {
		t.Fatal(got)
	}
}
