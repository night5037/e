package member

import (
	"strings"
	"testing"
	"time"
)

func TestMutualMusic(t *testing.T) {
	s := fixture()
	act := func(who, action, artists string) string {
		body, code := s.process(who, who, change{action, artists, 0}, time.Now())
		if code != 200 {
			t.Fatal(code, action)
		}
		return string(body)
	}
	act("a", "music.set", "Band A, Band B, band a")
	act("b", "music.set", "Band C, BAND A")
	a := act("a", "music.share", "")
	if !strings.Contains(a, `"Shared":true`) || strings.Contains(a, `"Login":"b"`) {
		t.Fatal(a)
	}
	act("b", "music.share", "")
	a = act("a", "", "")
	if !strings.Contains(a, `"Common":["Band A"]`) || strings.Contains(a, "Band C") {
		t.Fatal(a)
	}
	act("b", "music.hide", "")
	if strings.Contains(act("a", "", ""), `"Login":"b"`) {
		t.Fatal("revocation")
	}
	act("b", "music.share", "")
	act("b", "music.set", "Band B")
	if strings.Contains(act("a", "", ""), `"Login":"b"`) {
		t.Fatal("changed picks must require consent")
	}
	if strings.Contains(act("b", "music.clear", ""), "Band B") {
		t.Fatal("clear")
	}
}
