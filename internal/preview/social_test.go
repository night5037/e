package preview

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestSocialConsentAndErase(t *testing.T) {
	var s socialState
	now := time.Date(2027, 2, 3, 10, 0, 0, 0, time.UTC)
	check := func(user, cmd, arg, want string) {
		t.Helper()
		if got := s.command(user, cmd, []string{arg}, now); !strings.Contains(got, want) {
			t.Fatalf("%s %s: got %q, want %q", cmd, arg, got, want)
		}
	}
	s.preference("you", "optin", []string{"all"}, now)
	check("you", "profile", "", "~optin profile")
	check("you", "cookie", "@guest", "~optin cookies")
	for _, user := range []string{"you", "guest"} {
		s.preference(user, "optin", []string{"profile"}, now)
		s.preference(user, "optin", []string{"cookies"}, now)
	}
	check("guest", "bio", "@you", "plain")
	check("guest", "bio", strings.Repeat("a", 101), "plain")
	check("guest", "bio", "offline crew", "updated")
	check("guest", "profilecolor", "#abc", "Use")
	check("guest", "profilecolor", "#cc1122", "updated")
	check("you", "profile", "@guest", "No shared")
	check("guest", "profile", "", "private")
	for _, id := range []string{"you", "guest"} {
		s.preference(id, "optin", []string{"sharing"}, now)
	}
	check("you", "profile", "@GUEST", "#CC1122")
	check("you", "profile", "@guest", "offline crew")
	check("you", "joindate", "", "2027-02-03")
	check("you", "titlebadge", "Cookie Giver", "earn")
	check("you", "cookie", "@you", "other")
	check("you", "cookie", "@guest", "Gave")
	check("you", "cookie", "@guest", "Wait")
	check("you", "titlebadge", "Cookie Giver", "updated")
	check("guest", "profile", "@you", "Cookie Giver")
	check("guest", "cookies", "", "received 1")
	check("you", "cookiestats", "", "sent 1")
	s.preference("guest", "block", []string{"@you", "all"}, now)
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	s = socialState{}
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Hour)
	check("you", "profile", "@guest", "No shared")
	check("you", "cookie", "@guest", "unavailable")
	check("you", "cookies", "@guest", "unavailable")
	check("you", "gifters", "all", "No visible")
	s.preference("guest", "unblock", []string{"@you", "profile"}, now)
	check("you", "profile", "@guest", "offline crew")
	check("you", "cookie", "@guest", "unavailable")
	data, err = json.Marshal(s.export("you"))
	if err != nil || strings.Contains(string(data), "guest") || strings.Contains(string(data), "offline crew") {
		t.Fatalf("leaked profile %s", data)
	}
	s.forget("you")
	if len(s.Gifts) != 0 || s.Cookies["you"] || len(s.Profiles) != 1 || len(s.Blocks) != 1 {
		t.Fatal("deletion bypassed another profile's block or retained data")
	}
	s.preference("guest", "optout", []string{"all"}, now)
	if len(s.Profiles) != 0 || len(s.Cookies) != 0 {
		t.Fatal("opt-out failure")
	}
}

func TestSocialPeriodsAndBoundedState(t *testing.T) {
	var s socialState
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	s.preference("you", "optin", []string{"cookies"}, now)
	if got := s.command("you", "cookie", []string{"@guest"}, now); !strings.Contains(got, "unavailable") {
		t.Fatal(got)
	}
	s.preference("guest", "optin", []string{"cookies"}, now)
	for i := 0; i < 90; i++ {
		now = now.AddDate(0, 0, 1)
		if got := s.command("you", "cookie", []string{"@guest"}, now); !strings.Contains(got, "Gave") {
			t.Fatal(got)
		}
	}
	for _, g := range s.Gifts {
		if len(g.Days) != 30 {
			t.Fatal(len(g.Days))
		}
	}
	for period, want := range map[string]string{"1d": "1 gifts", "7d": "7 gifts", "30d": "30 gifts", "all": "90 gifts", "bad": "Choose"} {
		if got := s.command("guest", "cookiejar", []string{period}, now); !strings.Contains(got, want) {
			t.Fatal(got)
		}
	}
	if got := s.command("guest", "gifters", []string{"7d"}, now); !strings.Contains(got, "you 7") {
		t.Fatal(got)
	}
	s.preference("guest", "optout", []string{"cookies"}, now)
	if len(s.Gifts) != 0 {
		t.Fatal("cookie consent revoked with remaining exchanges")
	}
}

func TestCardPrivateDefaultAndExplicitSharing(t *testing.T) {
	s, _ := OpenSession("")
	now := time.Now()
	check := func(user, line, want string) {
		t.Helper()
		r, d := s.Try(t.Context(), user, line, true, true, now)
		if !strings.Contains(r+d, want) {
			t.Fatal(line, r, d, want)
		}
	}
	for _, u := range []string{"you", "guest"} {
		check(u, "~optin profile", "Private")
	}
	check("you", "~bio crew", "updated")
	check("guest", "~profile @you", "No shared")
	check("you", "~optin sharing", "shared")
	check("guest", "~profile @you", "crew")
	check("you", "~optout sharing", "private")
	check("you", "~profile", "crew")
	check("guest", "~profile @you", "No shared")
	check("you", "~optout profile", "removed")
	check("you", "~optin profile", "Private")
	if s.data.Social.Profiles["you"].Bio != "" {
		t.Fatal("bio retained")
	}
}
