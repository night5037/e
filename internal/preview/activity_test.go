package preview

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestActivityConsent(t *testing.T) {
	p := filepath.Join(t.TempDir(), "channel.json")
	s, e := OpenSession(p)
	if e != nil {
		t.Fatal(e)
	}
	now := time.Now().UTC()
	try := func(u, l, w string) {
		t.Helper()
		r, d := s.Try(t.Context(), u, l, true, true, now)
		if !strings.Contains(r+d, w) {
			t.Fatal(l, r, d, w)
		}
	}
	try("you", "before", "")
	try("you", "~optin stats", "enabled")
	try("you", "secret text", "")
	s.data.Controls.Online = true
	try("you", "second", "")
	try("you", "~offlinerscore", "50.0%")
	s, e = OpenSession(p)
	if e != nil {
		t.Fatal(e)
	}
	try("guest", "~linecount @you", "optin")
	try("guest", "~optin stats", "enabled")
	try("guest", "~linecount @you", "2 messages")
	try("you", "~block @guest stats", "Blocked")
	try("guest", "~linecount @you", "No shared")
	try("you", "~optout stats", "deleted")
	if s.data.Activity.Days["you"] != nil {
		t.Fatal("retained counts")
	}
	b, e := os.ReadFile(p)
	if e != nil || strings.Contains(string(b), "secret text") {
		t.Fatal("storage")
	}
}
