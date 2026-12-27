package preview

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestMilestoneAlerts(t *testing.T) {
	var d channelData
	var c celebrations
	now := time.Date(2027, 1, 26, 10, 0, 0, 0, time.UTC)
	c.configure(&d, "you", true, now)
	if c.Enabled["you"] {
		t.Fatal("opt-in required")
	}
	for _, user := range []string{"you", "guest"} {
		d.Social.preference(user, "optin", []string{"profile"}, now)
		d.Activity.preference(user, "optin", []string{"stats"})
	}
	d.Activity.Days["you"][now.Format(time.DateOnly)] = dayTotals{Lines: 1}
	c.configure(&d, "you", true, now)
	if got := c.check(&d, "you", now); got != "" {
		t.Fatal("replayed historical title", got)
	}
	for i := range 5 {
		d.Activity.Days["you"][now.AddDate(0, 0, -i).Format(time.DateOnly)] = dayTotals{Lines: 20, Offline: 1}
	}
	got := c.check(&d, "you", now)
	if strings.Contains(got, "First Word") || !strings.Contains(got, "Regular") || !strings.Contains(got, "Chatter") || !strings.Contains(got, "Offliner") {
		t.Fatal(got)
	}
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	c = celebrations{}
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	if c.check(&d, "you", now) != "" || c.check(&d, "guest", now) != "" {
		t.Fatal("duplicate or cross-profile notification")
	}
	exported, _ := json.Marshal(c.export("guest"))
	if strings.Contains(string(exported), "Chatter") {
		t.Fatal("cross-profile export")
	}
	d.Activity.preference("you", "optout", []string{"stats"})
	if c.check(&d, "you", now) != "" || len(c.Seen["you"]) != 0 {
		t.Fatal("revoked titles")
	}
	d.Social.forget("you")
	if c.check(&d, "you", now) != "" || c.Enabled["you"] {
		t.Fatal("profile removed")
	}
}
func TestMutedMilestonesStayQuiet(t *testing.T) {
	var d channelData
	var c celebrations
	now := time.Now().UTC()
	d.Social.preference("you", "optin", []string{"profile"}, now)
	c.configure(&d, "you", true, now)
	d.Activity.preference("you", "optin", []string{"stats"})
	d.People = map[string]personal{"you": {Silent: true}}
	d.Activity.Days["you"][now.Format(time.DateOnly)] = dayTotals{Lines: 1}
	if c.check(&d, "you", now) != "" {
		t.Fatal("silent alert")
	}
	delete(d.People, "you")
	if c.check(&d, "you", now) != "" {
		t.Fatal("queued muted alert")
	}
	c.configure(&d, "you", false, now)
	if len(c.Enabled)+len(c.Seen) != 0 {
		t.Fatal("disabled alerts retained")
	}
}
func TestAlertCommandPath(t *testing.T) {
	s, _ := OpenSession("")
	now := time.Now()
	run := func(line string) string { r, d := s.Try(t.Context(), "you", line, true, true, now); return r + d }
	run("~optin profile")
	run("~optin stats")
	s.Community("you", "alertsOn", "", "", "", "", now)
	if !strings.Contains(run("hello"), "First Word") || strings.Contains(run("again"), "First Word") {
		t.Fatal("alert count")
	}
	if !strings.Contains(run("~titlebadge First Word"), "updated") {
		t.Fatal("earned title")
	}
	run("~optout stats")
	if s.data.Social.Profiles["you"].Badge != "" || len(s.data.Alerts.Seen["you"]) > 0 {
		t.Fatal("retained award")
	}
	run("~optout profile")
	if s.data.Alerts.Enabled["you"] {
		t.Fatal("retained alert preference")
	}
}
