package games

import "github.com/night5037/e/internal/commands/api"

type Place struct{}

func (Place) Spec() api.Spec {
	return api.Spec{
		Number: 236, Category: api.CategoryGames,
		Name: "place", Aliases: []string{},
		Pattern: "<square>",
		Purpose: "Place a mark on the grid.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 0, UserSeconds: 2,
	}
}

func (Place) Execute(c api.Context) (string, string) {
	return c.Games(), ""
}
