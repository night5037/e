package lastfm

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestOverlap(t *testing.T) {
	c := New()
	c.key = "fixture"
	c.secret = "private"
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Query().Get("period") != "3month" {
			t.Fatal("period")
		}
		return fixture(`{"topartists":{"artist":[{"name":"ABC","playcount":"4"},{"name":"Other","playcount":"2"}]}}`)
	})
	c.users["you"] = &profile{name: "A"}
	c.Action(t.Context(), "you", "artists", "3month")
	now := time.Now()
	c.users["guest"] = &profile{name: "B", charts: map[string]chart{"3month": {now, []entry{{Name: "abc"}, {Name: "Third"}}}}}
	check := func(w string, b bool) {
		t.Helper()
		if got := c.Lookup("you", "compat", []string{"@guest"}, now, b); !strings.Contains(got, w) {
			t.Fatal(got)
		}
	}
	check("volunteer", false)
	for _, u := range []string{"you", "guest"} {
		c.Action(t.Context(), u, "share", "")
	}
	check("1 shared / 3 distinct • 33.3%", false)
	check("volunteer", true)
	now = now.Add(15 * time.Minute)
	check("Refresh", false)
	c.Action(t.Context(), "guest", "private", "")
	check("volunteer", false)
}
