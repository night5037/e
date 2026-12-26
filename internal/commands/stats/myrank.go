package stats

import "github.com/night5037/e/internal/commands/api"

type MyRank struct{}

func (MyRank) Spec() api.Spec {
	return api.Spec{
		Number: 53, Category: api.CategoryStats,
		Name: "myrank", Aliases: []string{},
		Pattern: "[period]",
		Purpose: "Show your position among sharing participants.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 5, UserSeconds: 20,
	}
}

func (MyRank) Execute(c api.Context) (string, string) {
	return c.Stats(), ""
}
