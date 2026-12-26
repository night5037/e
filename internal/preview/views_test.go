package preview

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCalendarView(t *testing.T) {
	s, err := OpenSession(filepath.Join(t.TempDir(), "test.json"))
	if err != nil {
		t.Fatal(err)
	}
	for z, w := range map[string]string{"../zone": "Invalid", "America/New_York": "Refresh", "UTC": "Refresh"} {
		if got := s.HistoryView("calendar", "", "", "you", z, time.Now()); !strings.Contains(got, w) {
			t.Fatal(z, got)
		}
	}
}
