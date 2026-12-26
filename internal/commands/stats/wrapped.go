package stats

import "github.com/night5037/e/internal/commands/api"

type Wrapped struct{}

func (Wrapped) Spec() api.Spec {
	return api.Spec{
		Number: 52, Category: api.CategoryStats,
		Name: "wrapped", Aliases: []string{},
		Pattern: "[year]",
		Purpose: "Summarize your recorded year of community activity.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 10, UserSeconds: 60,
	}
}

func (Wrapped) Execute(c api.Context) (string, string) {
	return c.Stats(), ""
}
