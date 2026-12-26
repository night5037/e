package preview

import (
	"strings"
	"testing"
	"time"
)

func TestOfflineRounds(t *testing.T) {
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
	check("you", "~daily", "Daily")
	check("guest", "~daily", "In progress")
	check("you", "~ttt", "lobby")
	check("guest", "~play", "you")
	check("you", "~place B2", "guest")
	check("guest", "~gameboard", "X")
	if e := s.Configure("mode", "", "", "Live"); e != nil {
		t.Fatal(e)
	}
	check("you", "~daily", "Unavailable")
	check("guest", "~drop 2", "Unavailable")
}
