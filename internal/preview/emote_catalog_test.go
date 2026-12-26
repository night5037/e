package preview

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMergedSets(t *testing.T) {
	idx := emoteIndex{"ABC": {{"7TV", "1", "a", true}, {"FFZ", "2", "b", false}}, "abc": {{"BTTV", "3", "c", false}}}
	now := time.Now().UTC()
	for name, want := range map[string]string{"emoteconflicts": "ABC (7TV, FFZ)", "emotesearch": "ABC (7TV, FFZ)", "animated": "ABC (7TV)", "ecount": "2 distinct channel codes", "emoteid": "ABC (7TV 1, FFZ 2)", "emotelink": "ABC (7TV a, FFZ b)"} {
		if got := idx.describe(name, "ABC", now); got != want {
			t.Fatal(name, got)
		}
	}
	if idx.describe("emoteoftheday", "", now) != idx.describe("emoteoftheday", "", now.In(time.FixedZone("other", 3600))) {
		t.Fatal("unstable")
	}
	s, e := OpenSession(filepath.Join(t.TempDir(), "test.json"))
	if e != nil {
		t.Fatal(e)
	}
	for _, cmd := range []string{"~emotes", "~ecount", "~animated", "~emoteconflicts", "~eotd", "~emotesearch ABC", "~globalemotes 7tv"} {
		r, d := s.Try(t.Context(), "you", cmd, true, true, now)
		if !strings.Contains(r, "Refresh") {
			t.Fatal(cmd, r, d)
		}
	}
}
