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

func TestRelated(t *testing.T) {
	for name, pair := range map[string][2]string{"timeline": {"flight", "2017-02-21 flight-rage-compilation-part"}, "era": {"2023", "gta"}, "thisday": {"01-11", "2018-01-11 fortnite"}, "throwback": {"2018", "ImDontai"}, "collabs": {"kai", "kai-warzone"}} {
		if got := Lookup(name, pair[0]); !strings.Contains(got, pair[1]) {
			t.Errorf("%s %s", name, got)
		}
	}
	if got := Lookup("thisday", "08-14"); !strings.Contains(got, "026UlndjqaI") || strings.Contains(got, "prnewswire") {
		t.Fatal("announcement treated as upload")
	}
}

func TestCheckClaim(t *testing.T) {
	for q, w := range map[string]string{"YourRage invented gyatt": "Origin uncertain", "Rage joined FaZe in 2023": "Supported", "Rage joined FaZe in 2024": "Unverified", "YRG does not mean YourRAGE Gang": "Unverified"} {
		if !strings.HasPrefix(Check(q), w) {
			t.Error(q, Check(q))
		}
	}
}
