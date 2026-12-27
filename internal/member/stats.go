package member

import "time"

type totals struct {
	From, Through              time.Time
	Members, Bookmarks, Topics int
}

func statistics(_ *profile, members map[string]*profile, now time.Time) any {
	out := totals{From: now.Add(-24 * time.Hour), Through: now}
	topics := map[string]bool{}
	for _, p := range members {
		if !p.listed {
			continue
		}
		included := false
		for key, at := range p.saved {
			if at.Before(out.From) || at.After(now) {
				continue
			}
			out.Bookmarks++
			topics[key] = true
			included = true
		}
		if included {
			out.Members++
		}
	}
	out.Topics = len(topics)
	return out
}
func init() { features["stats"] = feature{view: statistics} }
