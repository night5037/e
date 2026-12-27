package member

import (
	"strings"
	"testing"
	"time"
)

func TestNotes(t *testing.T) {
	s := fixture()
	now := time.Now()
	deny := func(who string, c change) {
		if _, code := s.process(who, who, c, now); code != 400 {
			t.Fatal(who, c)
		}
	}
	deny("a", change{"notes.add", "oops", now.Unix()})
	deny("a", change{"notes.add", "oops", now.Add(24 * time.Hour).Unix()})
	s.process("a", "a", change{"notes.add", "private idea", now.Add(time.Hour).Unix()}, now)
	s.process("a", "a", change{Action: "list"}, now)
	deny("b", change{"notes.delete", "", 1})
	read := func(who string) bool {
		raw, _ := s.process(who, who, change{}, now)
		return strings.Contains(string(raw), "private idea")
	}
	if !read("a") || read("b") {
		t.Fatal("privacy")
	}
	s.process("a", "a", change{"notes.delete", "", 1}, now)
	if read("a") {
		t.Fatal("delete")
	}
	for range 16 {
		s.process("a", "a", change{"notes.add", "idea", 0}, now)
	}
	deny("a", change{"notes.add", "overflow", 0})
}
