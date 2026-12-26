package stats

import "github.com/night5037/e/internal/commands/api"

type OfflinerScore struct{}

func (OfflinerScore) Spec() api.Spec {
	return api.Spec{
		Number: 48, Category: api.CategoryStats,
		Name: "offlinerscore", Aliases: []string{},
		Pattern: "[@user]",
		Purpose: "Show the percentage of recorded messages sent offline.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 4, UserSeconds: 20,
	}
}

func (OfflinerScore) Execute(c api.Context) (string, string) {
	return c.Stats(), ""
}
