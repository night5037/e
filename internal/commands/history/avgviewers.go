package history

import "github.com/night5037/e/internal/commands/api"

type AvgViewers struct{}

func (AvgViewers) Spec() api.Spec {
	return api.Spec{
		Number: 100, Category: api.CategoryStreamHistory,
		Name: "avgviewers", Aliases: []string{},
		Pattern: "[period]",
		Purpose: "Show mean concurrent viewers over a streaming window.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (AvgViewers) Execute(c api.Context) (string, string) {
	return c.Aggregate(), ""
}
