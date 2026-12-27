package yrg

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

// Rotation is scoped to one running channel. Keep no user IDs or queries.
// Index by card, so variations of a search cannot grow memory unboundedly.
type Rotation struct {
	mu      sync.Mutex
	cursors map[string]int
}

func (r *Rotation) Browse(name, q string) string {
	q = strings.TrimSpace(q)
	var hits []Card
	var header string
	switch name {
	case "era", "timeline", "collabs", "loresearch":
		hits = Find(q)
		if name == "era" {
			hits = nil
			for _, c := range Archive {
				if len(q) == 4 && strings.HasPrefix(c.Date, q) {
					hits = append(hits, c)
				}
			}
		}
		if name == "collabs" {
			hits = slices.DeleteFunc(hits, func(c Card) bool { return !strings.Contains(" "+c.Tags+" ", " collab ") })
		}
		if name == "timeline" || name == "era" {
			hits = slices.DeleteFunc(hits, func(c Card) bool { return c.Date == "" })
			slices.SortStableFunc(hits, func(a, b Card) int { return strings.Compare(a.Date, b.Date) })
		}
		header = fmt.Sprintf("YRG • %d matches", len(hits))
	case "iceberg", "vaulted":
		hits = Find(strings.TrimSpace(name + " " + q))
		if len(hits) == 0 {
			return "Try ?iceberg deep cuts, ?iceberg knees or ?vaulted on my soul."
		}
		header = "YRG " + name
	case "lore", "pit", "dictionary":
		if name == "pit" {
			q = "pit " + q
		}
		if q == "" {
			hits = append([]Card(nil), Archive...)
		} else {
			hits = Find(q)
		}
		if name == "dictionary" {
			hits = slices.DeleteFunc(hits, func(c Card) bool { return !strings.Contains(" "+c.Tags+" ", " term ") })
		}
		if len(hits) == 0 {
			return Lookup(name, q)
		}
		if strings.HasPrefix(hits[0].Key, "yourra1") && strings.EqualFold(q, hits[0].Key) && q != hits[0].Key {
			return Lookup(name, q)
		}
		header = "YRG"
	case "throwback", "thisday":
		header = "Throwback"
		if name == "thisday" {
			if q == "" {
				q = time.Now().UTC().Format("01-02")
			}
			if _, err := time.Parse("01-02", q); err != nil {
				return "Use ?thisday MM-DD."
			}
			header = "Uploads on " + q
		}
		var near []Card
		seen := map[string]bool{}
		for _, c := range Archive {
			if len(c.Date) != 10 || !strings.HasPrefix(c.URL, video) {
				continue
			}
			id, _, _ := strings.Cut(c.URL, "&")
			if seen[id] {
				continue
			}
			seen[id] = true
			if name == "throwback" {
				if q == "" || c.Date[:4] == q {
					hits = append(hits, c)
				}
			} else if c.Date[5:] == q {
				hits = append(hits, c)
			} else {
				near = append(near, c)
			}
		}
		if name == "thisday" {
			target, _ := time.Parse("01-02", q)
			distance := func(c Card) int {
				d, _ := time.Parse("01-02", c.Date[5:])
				days := int(d.Sub(target).Abs().Hours() / 24)
				return min(days, 366-days)
			}
			slices.SortStableFunc(near, func(a, b Card) int { return distance(a) - distance(b) })
			if len(hits) < 2 {
				if len(hits) == 0 {
					header = "No upload indexed for " + q + " • Nearby dates"
				} else {
					header = "On " + q
				}
				if len(near) > 0 {
					if len(hits) == 1 {
						for _, c := range near[:min(24, len(near))] {
							c.Text = "Nearby • " + c.Text
							hits = append(hits, c)
						}
					} else {
						hits = near[:min(24, len(near))]
					}
				}
			}
		} else if q == "" {
			// Interleave years instead of exhausting one era first.
			var mixed []Card
			for year := 2017; year <= time.Now().UTC().Year(); year++ {
				for _, c := range hits {
					if c.Date[:4] == fmt.Sprint(year) {
						mixed = append(mixed, c)
						break
					}
				}
			}
			for _, c := range hits {
				if !slices.Contains(mixed, c) {
					mixed = append(mixed, c)
				}
			}
			hits = mixed
		}
	default:
		return Lookup(name, q)
	}
	if len(hits) == 0 {
		return Missing
	}
	unique := map[string]bool{}
	hits = slices.DeleteFunc(hits, func(c Card) bool {
		id, _, _ := strings.Cut(c.URL, "&")
		if unique[id] {
			return true
		}
		unique[id] = true
		return false
	})
	if len(hits) == 1 {
		return Cite(hits[0])
	}
	key := name + "/" + hits[0].Key + fmt.Sprint(len(hits))
	r.mu.Lock()
	if r.cursors == nil {
		r.cursors = map[string]int{}
	}
	cycle := len(hits)
	if name == "thisday" && strings.HasPrefix(header, "On ") {
		cycle--
	}
	start := r.cursors[key] % cycle
	step := 2
	if name == "thisday" && strings.HasPrefix(header, "On ") {
		step = 1
	}
	if len(hits) < 4 {
		step = 1
	}
	r.cursors[key] = (start + step) % cycle
	r.mu.Unlock()
	if name == "thisday" && strings.HasPrefix(header, "On ") {
		hits = []Card{hits[0], hits[1+start%(len(hits)-1)]}
		start = 0
	}
	out := header
	for i := 0; i < 2; i++ {
		c := hits[(start+i)%len(hits)]
		date := ""
		if c.Date != "" {
			date = c.Date + " "
		}
		label := c.Text
		if i == 1 && len([]rune(label)) > 96 && len([]rune(out+date+label+c.URL)) > 438 {
			label = string([]rune(label)[:95]) + "…"
		}
		if i == 0 && len([]rune(label)) > 176 {
			label = string([]rune(label)[:175]) + "…"
		}
		segment := " • " + date + label + " " + c.URL
		if len([]rune(out+segment)) > 445 {
			segment = " • " + date + c.Key + " " + c.URL
		}
		if len([]rune(out+segment)) > 445 {
			segment = " • ?source " + c.Key
		}
		if len([]rune(out+segment)) <= 445 {
			out += segment
		}
	}
	return out
}
