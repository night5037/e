package yrg

import (
	"net/url"
	"strings"
	"testing"
)

func TestEvidence(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range Cards {
		u, e := url.Parse(c.URL)
		if e != nil || u.Scheme != "https" || u.Host == "" || seen[c.Key] || c.Answer == "" || c.Question == "" || !strings.Contains(Lookup("source", c.Key), c.URL) {
			t.Errorf("invalid card %s", c.Key)
		}
		seen[c.Key] = true
	}
	if Lookup("source", "term") != Missing || Lookup("lore", "unknown 1798") != Missing {
		t.Fatal("unsupported result")
	}
}
func TestVoice(t *testing.T) {
	if !strings.Contains(Voice("Are you Rage?"), "fan-made") || !strings.Contains(Voice("When did Rage join FaZe?"), "2023-08-14") {
		t.Fatal("voice or evidence")
	}
}
