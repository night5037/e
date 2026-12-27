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
func TestStoryCoverage(t *testing.T) {
	var r Rotation
	for _, year := range []string{"2017", "2018", "2019", "2020", "2021", "2022", "2023", "2024", "2025", "2026"} {
		urls := map[string]bool{}
		for _, c := range Archive {
			if strings.HasPrefix(c.Date, year) {
				urls[c.URL] = true
			}
		}
		if len(urls) < 10 {
			t.Errorf("%s: %d sources", year, len(urls))
		}
		seen := map[string]bool{}
		for i := 0; i < 5; i++ {
			line := r.Browse("era", year)
			if seen[line] || !strings.Contains(line, year) || !strings.Contains(line, "https://") || len([]rune(line)) > 450 {
				t.Error(year, line)
			}
			seen[line] = true
		}
	}
	for _, topic := range []string{"greg", "flight", "janix", "minecraft", "rdc", "idol", "fan art"} {
		if line := r.Browse("loresearch", topic); line == Missing || !strings.Contains(line, "https://") {
			t.Error(topic, line)
		}
	}
	t.Log(len(Archive))
}
