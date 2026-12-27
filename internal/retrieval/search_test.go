package retrieval

import (
	"strings"
	"testing"
)

var sample = []Topic{{"alpha", "team 2023"}, {"beta", "team 2024"}, {"cat", "animals"}}

func exact(q string, topics []Topic) []int {
	for i, v := range topics {
		if strings.EqualFold(q, v.Key) {
			return []int{i}
		}
	}
	return nil
}
func TestModels(t *testing.T) {
	cases := map[string]int{"ALPHA": 0, "beta": 1, "Cat": 2, "team 2024": 1, "what is alpha?": 0, "tell me about animals": 2, "team 2025": -1, "catalog": -1, "unknown cat": -1, "": -1}
	for i, m := range []func(string, []Topic) []int{exact, Rank} {
		hits := 0
		for q, want := range cases {
			ids := m(q, sample)
			got := -1
			if len(ids) > 0 {
				got = ids[0]
			}
			if got == want {
				hits++
			} else if i == 1 {
				t.Errorf("%q got %d", q, got)
			}
		}
		t.Logf("model %d scored %d/%d", i, hits, len(cases))
	}
}
func BenchmarkModels(b *testing.B) {
	for name, m := range map[string]func(string, []Topic) []int{"exact": exact, "rank": Rank} {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				m("tell me about team 2024", sample)
			}
		})
	}
}
