package yrg

import (
	"strings"
	"testing"
)

func TestConversationalArchive(t *testing.T) {
	for _, q := range []string{"can you tell me the story behind chair bounce?", "when did rage first show his face cam?", "what are the names of his pit bulls?"} {
		if len(Find(q)) == 0 {
			t.Error(q)
		}
	}
	var r Rotation
	for _, name := range []string{"lore", "throwback", "dictionary", "thisday"} {
		seen := map[string]bool{}
		q := ""
		if name == "thisday" {
			q = "12-27"
		}
		for range 8 {
			s := r.Browse(name, q)
			if seen[s] || !strings.Contains(s, "https://") {
				t.Errorf("%s repeated or missing source %s", name, s)
				break
			}
			seen[s] = true
		}
	}
}
