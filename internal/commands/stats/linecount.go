package stats

import "github.com/night5037/e/internal/commands/api"

type LineCount struct{}

func (LineCount) Spec() api.Spec {
	return api.Spec{
		Number: 46, Category: api.CategoryStats,
		Name: "linecount", Aliases: []string{},
		Pattern: "[@user] [period]",
		Purpose: "Count eligible messages recorded during opt-in.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 4, UserSeconds: 15,
	}
}

func (LineCount) Execute(c api.Context) (string, string) {
	return c.Stats(), ""
}
