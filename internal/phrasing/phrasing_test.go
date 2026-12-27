package phrasing

import (
	"strings"
	"testing"
)

func TestRewrite(t *testing.T) {
	for input, want := range map[string]string{
		"In order to join, utilize the link before 8. KEKW": "To join, use the link before 8. KEKW",
		"USE  THIS  on a daily basis":                       "USE THIS daily",
		"DUE TO THE FACT THAT we lost":                      "BECAUSE we lost",
		"We did not commence prior to noon.":                "We did not start before noon.",
		"reutilized caféutilize utilize2 utilized_emoji":    "",
		"Nothing to change!":                                "",
		strings.Repeat("x", 240) + " utilize":               "",
	} {
		if got := Rewrite(input); got != want {
			t.Errorf("Rewrite(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestSummary(t *testing.T) {
	for input, want := range map[string]string{
		"One sentence.": "",
		"Dr. Lane ran 3.5 miles. The race ended.":                                   "Dr. Lane ran 3.5 miles.",
		"The stream starts soon! Hi there. The stream starts at six. Bring snacks.": "The stream starts soon! The stream starts at six.",
		"Update one\nUpdate two":                                                    "Update one",
		"It ended. It ended. It ended.":                                             "It ended.",
		strings.Repeat("界", 240) + ". Next.":                                        "",
		"":                                                                          "",
	} {
		if got := Summary(input); got != want {
			t.Errorf("Summary(%q) = %q, want %q", input, got, want)
		}
	}
}
