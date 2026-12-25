// Command catalog writes the public directory from the runtime registry.
package main

import (
	"bytes"
	"encoding/json"
	"os"

	"github.com/night5037/e/internal/command"
)

func main() {
	var b bytes.Buffer
	b.WriteString("[\n")
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	for i, s := range command.Specs() {
		if i > 0 {
			b.WriteString(",\n")
		}
		b.WriteString("  ")
		if err := enc.Encode(s); err != nil {
			panic(err)
		}
		b.Truncate(b.Len() - 1)
	}
	b.WriteString("\n]\n")
	if err := os.WriteFile("catalog.json", b.Bytes(), 0644); err != nil {
		panic(err)
	}
}
