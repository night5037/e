package preview

import (
	"strings"
	"testing"
	"time"
)

func TestLocalPolls(t *testing.T) {
	s, e := OpenSession("")
	if e != nil {
		t.Fatal(e)
	}
	now := time.Now()
	check := func(who, cmd, want string) {
		t.Helper()
		r, d := s.Try(t.Context(), who, cmd, true, true, now)
		if !strings.Contains(r+d, want) {
			t.Fatal(who, cmd, r, d, want)
		}
	}
	const start = `~poll "Next meetup?" Friday Saturday`
	check("you", start, "Unavailable")
	s.EnableDesktopPolls()
	check("guest", start, "Unavailable")
	check("you", "~poll test A a", "different")
	check("you", start, "5m")
	check("you", "~vote 1", "counted")
	check("guest", "~vote 1", "counted")
	check("guest", "~vote 2", "updated")
	check("guest", "~endpoll", "Unavailable")
	now = now.Add(5 * time.Minute)
	check("guest", "~vote 1", "No open")
	check("guest", "~pollresults", "Friday 1 • Saturday 1 • 2 votes")
	check("you", start, "5m")
	check("you", "~endpoll", "0 votes")
}
