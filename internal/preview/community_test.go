package preview

import (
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
	s.Try(t.Context(), "you", "~optin profile", true, true, now)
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
	r, _ := s.Try(t.Context(), "you", "~profile", true, true, now)
	for _, want := range []string{"#AC1234", "Midnight", "Kappa", "crew", "private"} {
		if !strings.Contains(r, want) {
			t.Fatal(r)
		}
	}
}
