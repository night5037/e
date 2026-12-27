package preview

import (
	"strings"
	"testing"
	"time"
)

func TestMonthlyVisibilityAndCoverage(t *testing.T) {
	now := time.Date(2026, 4, 1, 0, 30, 0, 0, time.FixedZone("plus2", 2*3600))
	a := activityState{
		Days: map[string]map[string]dayTotals{
			"you": {
				"2026-02-28": {Lines: 1000},
				"2026-03-02": {Lines: 3, Offline: 1},
				"2026-03-09": {Commands: map[string]int{"private": 4}},
				"2026-03-20": {Lines: 5},
				"2026-04-01": {Lines: 2000},
			},
			"guest":   {"2026-03-02": {Lines: 2, Offline: 2}},
			"unknown": {"2026-03-02": {Lines: 4000}},
		},
		Listed: map[string]bool{"you": true, "guest": true, "unknown": true},
	}
	got := a.monthly("you", "", now)
	for _, part := range []string{"2026-03 UTC", "participating profiles 2", "recorded 2026-03-02 to 2026-03-20", "dates with activity 3", "10 messages (3 offline)", "4 commands", "chat days 2", "busiest day 2026-03-02 (5 messages)"} {
		if !strings.Contains(got, part) {
			t.Error(part, got)
		}
	}
	for _, s := range []string{"private", "guest", "you", "partial"} {
		if strings.Contains(got, s) {
			t.Fatal("Unexpected disclosure or coverage", got)
		}
	}
	a.Listed["guest"] = false
	if got := a.monthly("you", "2026-03", now); !strings.Contains(got, "8 messages") {
		t.Fatal(got)
	}
	a.Listed["guest"] = true
	for _, key := range []preferenceKey{{"guest", "you"}, {"you", "guest"}} {
		a.Blocks = map[preferenceKey]bool{key: true}
		if got := a.monthly("you", "2026-03", now); !strings.Contains(got, "8 messages") {
			t.Fatal(got)
		}
	}
	delete(a.Days, "you")
	if got := a.monthly("you", "2026-03", now); !strings.Contains(got, "~optin stats") {
		t.Fatal(got)
	}
}

func TestMonthlyWindow(t *testing.T) {
	a := activityState{Days: map[string]map[string]dayTotals{"you": {
		"2025-01-15": {Lines: 99},
		"2025-01-16": {Lines: 5},
		"2026-01-17": {Lines: 99},
	}}, Listed: map[string]bool{"you": true}}
	now := time.Date(2026, 1, 16, 0, 0, 0, 0, time.UTC)
	for month, want := range map[string]string{"2025-01": "5 messages", "2026-01": "partial window 2026-01-01 to 2026-01-16", "2026-02": "Outside", "2024-12": "Outside", "2026-13": "YYYY-MM", "2025-07": "No recorded activity"} {
		if got := a.monthly("you", month, now); !strings.Contains(got, want) {
			t.Error(month, got)
		}
	}
}
