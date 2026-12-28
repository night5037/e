package live

import (
	"context"
	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/preview"
	"reflect"
	"strings"
	"testing"
)

func TestProductionRoutes(t *testing.T) {
	c := &Chat{channel: "42"}
	liveHandlers := c.handlers()
	router, err := command.New(liveHandlers)
	if err != nil {
		t.Fatal(err)
	}
	examples := command.Examples()
	counts := map[string]int{}
	for _, s := range command.Specs() {
		_, implemented := command.Implementation(s.Name)
		if implemented != (s.Stage == "Preview") {
			t.Fatal("stage mismatch", s.Name)
		}
		for _, trigger := range append([]string{s.Name}, s.Aliases...) {
			counts["triggers"]++
			line := "?" + strings.ToUpper(trigger) + strings.TrimPrefix(examples[s.Number-1], "?"+s.Name)
			r, h, err := router.Resolve(command.Input{Text: line, UserID: "42"})
			if !reflect.DeepEqual(r.Command, s) {
				t.Fatalf("wrong spec %q", line)
			}
			if !allowed(s.Name) {
				if err != command.ErrPlanned || h != nil {
					t.Errorf("unapproved route %q", line)
				}
				continue
			}
			counts["live"]++
			if !implemented || (s.Mode != "Both" && s.Mode != "Offline") || (!contains(preview.PeopleNames, s.Name) && !contains(MusicNames, s.Name) && s.Access != "Anyone" && s.Name != "poll" && s.Name != "endpoll") || err != nil || h == nil {
				t.Fatal("unsafe registration", line)
			}
			if contains(preview.LookupNames, s.Name) || contains(preview.PeopleNames, s.Name) {
				ctx, cancel := context.WithCancel(t.Context())
				cancel()
				if _, err := h(ctx, r); err == nil {
					t.Error("ignored cancellation", line)
				}
				continue
			}
			answer, e := h(t.Context(), r)
			if e != nil || answer == "" || len([]rune(answer)) > 450 {
				t.Errorf("unusable live example %q", line)
			}
		}
	}
	if counts["triggers"] != 310 || counts["live"] != 254 || len(liveHandlers) != 210 {
		t.Fatal(counts, len(liveHandlers))
	}
}
