package history

import "github.com/night5037/e/internal/commands/api"

type GamesPlayed struct{}

func (GamesPlayed) Spec() api.Spec {
	return api.Spec{
		Number: 96, Category: api.CategoryStreamHistory,
		Name: "gamesplayed", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Show category changes in the latest recorded stream.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (GamesPlayed) Execute(c api.Context) (string, string) {
	return c.History(), ""
}
