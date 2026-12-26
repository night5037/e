package games

import "github.com/night5037/e/internal/commands/api"

type Letter struct{}

func (Letter) Spec() api.Spec {
	return api.Spec{
		Number: 224, Category: api.CategoryGames,
		Name: "letter", Aliases: []string{},
		Pattern: "<letter>",
		Purpose: "Reveal all occurrences of a letter.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 0, UserSeconds: 2,
	}
}

func (Letter) Execute(c api.Context) (string, string) {
	return c.Games(), ""
}
