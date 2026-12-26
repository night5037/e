package games

import "github.com/night5037/e/internal/commands/api"

type Skip struct{}

func (Skip) Spec() api.Spec {
	return api.Spec{
		Number: 219, Category: api.CategoryGames,
		Name: "skip", Aliases: []string{},
		Pattern: "",
		Purpose: "Vote to skip a question.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 12,
	}
}

func (Skip) Execute(c api.Context) (string, string) {
	return c.Quiz(), ""
}
