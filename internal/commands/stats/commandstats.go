package stats

import "github.com/night5037/e/internal/commands/api"

type CommandStats struct{}

func (CommandStats) Spec() api.Spec {
	return api.Spec{
		Number: 54, Category: api.CategoryStats,
		Name: "commandstats", Aliases: []string{},
		Pattern: "[period]",
		Purpose: "List your three most frequently used commands.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 4, UserSeconds: 20,
	}
}

func (CommandStats) Execute(c api.Context) (string, string) {
	return c.Stats(), ""
}
