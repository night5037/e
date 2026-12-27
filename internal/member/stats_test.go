package member

import (
	"testing"
	"time"
)

func TestStatistics(t *testing.T) {
	now := time.Now()
	m := map[string]*profile{
		"1": {listed: true, saved: map[string]time.Time{"yrg": now, "gta": now.Add(-25 * time.Hour)}},
		"2": {listed: true, saved: map[string]time.Time{"yrg": now.Add(-24 * time.Hour), "faze": now}},
		"3": {saved: map[string]time.Time{"yrg": now}},
	}
	out := statistics(nil, m, now).(totals)
	if out.Members != 2 || out.Bookmarks != 3 || out.Topics != 2 || out.Through.Sub(out.From) != 24*time.Hour {
		t.Fatal(out)
	}
}
