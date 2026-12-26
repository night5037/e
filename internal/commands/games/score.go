package games

import "github.com/night5037/e/internal/commands/api"

type Score struct{}

func (Score) Spec() api.Spec {
	return api.Spec{
		Number: 220, Category: api.CategoryGames,
		Name: "score", Aliases: []string{},
		Pattern: "",
		Purpose: "Show current round scores.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 12,
	}
}

func (Score) Execute(c api.Context) (string, string) {
	return c.Quiz(), ""
}
