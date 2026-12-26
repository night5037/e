package games

import "github.com/night5037/e/internal/commands/api"

type Drop struct{}

func (Drop) Spec() api.Spec {
	return api.Spec{
		Number: 237, Category: api.CategoryGames,
		Name: "drop", Aliases: []string{},
		Pattern: "<column>",
		Purpose: "Drop a disc into a column.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 0, UserSeconds: 2,
	}
}

func (Drop) Execute(c api.Context) (string, string) {
	return c.Games(), ""
}
