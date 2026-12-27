package preview

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCommunityCard(t *testing.T) {
	path := filepath.Join(t.TempDir(), "card.json")
	s, _ := OpenSession(path)
	now := time.Now()
	card := func(bio string) CommunityReply {
		return s.Community("you", "saveCard", bio, "Midnight", "#ac1234", "Kappa", now)
	}
	if card("hello").Card != nil {
		t.Fatal("missing consent")
	}
	s.Try(t.Context(), "you", "?optin profile", true, true, now)
	if c := card("crew"); c.Card == nil || c.Card.Shared {
		t.Fatal(c)
	}
	if card("@guest").Card != nil {
		t.Fatal("unsafe bio")
	}
	s, err := OpenSession(path)
	if err != nil {
		t.Fatal(err)
	}
	r, _ := s.Try(t.Context(), "you", "?profile", true, true, now)
	for _, want := range []string{"#AC1234", "Midnight", "Kappa", "crew", "private"} {
		if !strings.Contains(r, want) {
			t.Fatal(r)
		}
	}
}

func TestLegacyProfileDefaultsPrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "channel.local.json")
	const legacy = `{"Version":4,"Social":{"Profiles":{"you":{"Bio":"Legacy"},"guest":{}}},"Activity":{"Days":{"you":{"2026-12-01":{"Lines":5}},"guest":{}}}}`
	if err := os.WriteFile(path, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 1, 5, 0, 0, 0, time.UTC)
	for range 2 {
		s, err := OpenSession(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range [][3]string{{"you", "?profile", "Legacy"}, {"guest", "?profile @you", "No shared"}, {"guest", "?linecount @you", "No shared"}, {"you", "?linecount", "5 messages"}, {"you", "?profilecolor #118833", "updated"}} {
			r, d := s.Try(t.Context(), tc[0], tc[1], true, true, now)
			if !strings.Contains(r, tc[2]) {
				t.Fatal(tc, r, d)
			}
		}
		if s.data.Version != 5 {
			t.Fatal("expected schema 5")
		}
	}
}
