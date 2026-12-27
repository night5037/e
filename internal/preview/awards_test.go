package preview

import (
	"strings"
	"testing"
	"time"
)

func TestMilestoneRecords(t *testing.T) {
	var d channelData
	now := time.Date(2028, 2, 29, 20, 0, 0, 0, time.UTC)
	run := func(name, arg, want string) {
		t.Helper()
		var args []string
		if arg != "" {
			args = []string{arg}
		}
		if got := d.awards("you", name, args, now); !strings.Contains(got, want) {
			t.Fatalf("%s %s = %q, want %q", name, arg, got, want)
		}
	}
	run("milestones", "", "Cookie Giver")
	run("milestones", "2", "Regular")
	run("milestones", "99999999999999999999999", "Choose a page")
	run("achievements", "", "~optin profile")
	d.Social.preference("you", "optin", []string{"profile"}, now)
	run("achievements", "", "No achievements")
	run("progress", "regular", "~optin stats")
	run("progress", "COOKIE GIVER", "~optin cookies")
	run("progress", "unlisted", "~milestones")
	d.Activity.preference("you", "optin", []string{"stats"})
	days := d.Activity.Days["you"]
	for _, offset := range []int{-366, -365, -4, -2, -1, 1} {
		days[now.AddDate(0, 0, offset).Format(time.DateOnly)] = dayTotals{Lines: 20, Offline: 1}
	}
	days[now.Format(time.DateOnly)] = dayTotals{Commands: map[string]int{"ping": 9}}
	run("progress", "Regular", "4/5")
	run("achievements", "", "Offliner")
	run("progress", "Chatter", "80/100")
	if got := d.badge("you", "Regular", now); !strings.Contains(got, "earned") {
		t.Fatal(got)
	}
	days[now.Format(time.DateOnly)] = dayTotals{Lines: 20}
	run("progress", "Regular", "Unlocked")
	run("achievements", "2", "Chatter")
	d.badge("you", "reGular", now)
	d.badge("you", "Bogus", now)
	if got := d.Social.Profiles["you"].Badge; got != "Regular" {
		t.Fatal(got)
	}
	d.validateBadges(now.AddDate(0, 0, 367))
	if d.Social.Profiles["you"].Badge != "" {
		t.Fatal("stale title")
	}
	d.badge("you", "First Word", now)
	d.Activity.preference("you", "optout", []string{"stats"})
	d.validateBadges(now)
	if d.Social.Profiles["you"].Badge != "" {
		t.Fatal("title retained after stats opt-out")
	}
}

func TestCookieTitleRequiresGift(t *testing.T) {
	var d channelData
	now := time.Now()
	d.Social.preference("you", "optin", []string{"profile"}, now)
	for _, u := range []string{"you", "guest"} {
		d.Social.preference(u, "optin", []string{"cookies"}, now)
	}
	d.badge("you", "Cookie Giver", now)
	if d.Social.Profiles["you"].Badge != "" {
		t.Fatal("unearned badge")
	}
	d.Social.command("you", "cookie", []string{"@guest"}, now)
	for _, pair := range [][2]string{{"cookie giver", "Cookie Giver"}, {"clear", ""}, {"Cookie Giver", "Cookie Giver"}} {
		d.badge("you", pair[0], now)
		if d.Social.Profiles["you"].Badge != pair[1] {
			t.Fatal(pair)
		}
	}
	d.Social.forget("guest")
	d.validateBadges(now)
	if d.Social.Profiles["you"].Badge != "" {
		t.Fatal("retained gift badge")
	}
}
