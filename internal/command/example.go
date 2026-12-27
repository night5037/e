package command

import (
	_ "embed"
	"strings"
)

//go:embed testdata/examples.txt
var samples string

// Examples use the parser's fixtures with preview-specific inputs.
func Examples() []string {
	lines := strings.Split(strings.TrimSpace(samples), "\n")
	for i, s := range lines {
		lines[i] = strings.NewReplacer("@alex", "@guest", "@CB", "@you").Replace(s)
	}
	for n, v := range map[int]string{201: "~lore facecam", 202: "~dictionary gyatt", 203: "~pit", 208: "~thisday 01-11", 209: "~era 2023", 212: "~timeline flight", 244: "~ask What does YRG mean?", 245: "~explain AFK", 246: "~rewrite In order to join, utilize the link.", 249: "~summarize The stream starts soon. The stream starts at six. Bring snacks."} {
		lines[n-1] = v
	}
	return lines
}
