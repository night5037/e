package yrg

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestAllArchiveSources(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range Archive {
		k := strings.ToLower(c.Key)
		u, e := url.Parse(c.URL)
		if e != nil || u.Scheme != "https" || u.Host == "" || seen[k] || len([]rune(Cite(c))) > 450 || !strings.Contains(Lookup("source", c.Key), c.URL) {
			t.Errorf("source %s", k)
		}
		seen[k] = true
		if len(c.Date) > 4 {
			if _, e := time.Parse(time.DateOnly, c.Date); e != nil {
				t.Error(c.Date)
			}
		}
	}
	t.Log(len(Archive), "entries")
}
func TestBrowse(t *testing.T) {
	r := new(Rotation)
	for _, pair := range [][2]string{{"lore", "chairbounce"}, {"lore", "flight"}, {"lore", "yrg"}, {"lore", ""}, {"throwback", ""}, {"thisday", "12-27"}, {"thisday", "01-11"}, {"iceberg", ""}, {"pit", "creed"}} {
		out := r.Browse(pair[0], pair[1])
		if len([]rune(out)) > 450 || strings.Count(out, "https://") < 2 {
			t.Errorf("%v %s", pair, out)
		}
		t.Log(pair, out)
	}
	for y := 2017; y <= 2026; y++ {
		q := fmt.Sprint(y)
		a, b := r.Browse("throwback", q), r.Browse("throwback", q)
		if a == b || strings.Count(a, q+"-") < 2 {
			t.Error(y, a, b)
		}
	}
	for i := 0; i < 366; i++ {
		q := time.Date(2024, 1, 1+i, 0, 0, 0, 0, time.UTC).Format("01-02")
		out := r.Browse("thisday", q)
		if len([]rune(out)) > 450 || !strings.Contains(out, q) || strings.Count(out, "https://") < 2 {
			t.Fatal(q, out)
		}
	}
}
