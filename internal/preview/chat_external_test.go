package preview

import (
	"github.com/night5037/e/internal/command"
	"strings"
	"testing"
	"time"
)

func testRealChatQueries(t *testing.T) {
	handler := NewPublicLookup(Channel)
	for _, tc := range []struct{ line, contains string }{{"-weather new york", "°F"}, {"-nba knicks", "ESPN snapshot"}, {"-anime jjk", "Jujutsu Kaisen"}, {"-steamplayers CS2", "concurrent players"}} {
		t.Run(tc.line, func(t *testing.T) {
			r, e := command.LiveParse(command.Input{Text: tc.line})
			if e != nil {
				t.Fatal(e)
			}
			got, e := handler(t.Context(), r)
			if e != nil || !strings.Contains(strings.ToLower(got), strings.ToLower(tc.contains)) {
				t.Errorf("public query did not return expected data for %s: %.150s", tc.line, got)
			}
		})
	}
	time.Sleep(3 * time.Second)
}

func TestMovieSetupFeedback(t *testing.T) {
	t.Setenv("RAGEGPT_OMDB_API_KEY", "")
	lookup := NewPublicLookup(Channel)
	for _, name := range []string{"movie", "cast", "director"} {
		r, err := command.LiveParse(command.Input{Text: "-" + name + " The Matrix"})
		if err != nil {
			t.Fatal(err)
		}
		got, err := lookup(t.Context(), r)
		if err != nil || !strings.Contains(got, "OMDb key") {
			t.Errorf("%s: %s %v", name, got, err)
		}
	}
}
