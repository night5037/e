package games

import "github.com/night5037/e/internal/commands/api"

type Associate struct{}

func (Associate) Spec() api.Spec {
	return api.Spec{
		Number: 232, Category: api.CategoryGames,
		Name: "associate", Aliases: []string{},
		Pattern: "<word>",
		Purpose: "Continue the active chain.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 0, UserSeconds: 2,
	}
}

func (Associate) Execute(c api.Context) (string, string) {
	return c.Games(), ""
}
