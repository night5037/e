package community

import (
	"context"
	"github.com/night5037/e/internal/bttv"
	"github.com/night5037/e/internal/ffz"
	"github.com/night5037/e/internal/seventv"
	"github.com/night5037/e/internal/yrg"
	"net/http"
	"sync"
	"time"
)

type emote struct{ Name, Provider, URL string }
type catalog struct {
	Items   []emote
	Checked time.Time
	Sources map[string]string
}

func reviewed() []emote {
	var items []emote
	for _, c := range yrg.Cards {
		if c.Key == "yourra1YRG" || c.Key == "yourra1Huh" {
			items = append(items, emote{c.Key, "Twitch archive", c.URL})
		}
	}
	return items
}
func emotes(m *http.ServeMux) {
	var mu sync.Mutex
	var refreshing bool
	snapshot := catalog{Items: reviewed(), Sources: map[string]string{}}
	m.HandleFunc("GET /api/v1/emotes", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		if !refreshing && time.Since(snapshot.Checked) > 10*time.Minute {
			refreshing = true
			go func() {
				next := loadEmotes()
				mu.Lock()
				snapshot = next
				refreshing = false
				mu.Unlock()
			}()
		}
		current := snapshot
		if time.Since(current.Checked) > 15*time.Minute {
			current = catalog{Items: reviewed(), Sources: map[string]string{}}
		}
		mu.Unlock()
		jsonReply(w, current)
	})
}
func loadEmotes() catalog {
	s, b, f := seventv.New(), bttv.New(), ffz.New()
	out := catalog{Items: reviewed(), Sources: map[string]string{}}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	for _, refresh := range []func(context.Context, string) (time.Time, error){s.Refresh, b.Refresh, f.Refresh} {
		wg.Go(func() { refresh(ctx, "yourragegaming") })
	}
	wg.Wait()
	now := time.Now().UTC()
	out.Checked = now
	out.Sources = map[string]string{"7TV": "No snapshot", "BTTV": "No snapshot", "FFZ": "No snapshot"}
	add := func(name, provider, url string) {
		out.Items = append(out.Items, emote{name, provider, url})
		out.Sources[provider] = "Snapshot available"
	}
	for _, e := range s.Entries(now, false) {
		add(e.Name, "7TV", e.URL)
	}
	for _, e := range b.Entries(now, false) {
		add(e.Name, "BTTV", e.URL)
	}
	for _, e := range f.Entries(now, false) {
		add(e.Name, "FFZ", e.URL)
	}
	return out
}
