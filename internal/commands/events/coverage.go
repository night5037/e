package events

import "github.com/night5037/e/internal/commands/api"

type Coverage struct{}

func (Coverage) Spec() api.Spec {
	return api.Spec{
		Number: 110, Category: api.CategoryEvents,
		Name: "coverage", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Show the indexed date range and source availability.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 12, UserSeconds: 40,
	}
}

func (Coverage) Execute(c api.Context) (string, string) {
	return c.Events(), ""
}
