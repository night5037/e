package games

import "github.com/night5037/e/internal/commands/api"

type Guess struct{}

func (Guess) Spec() api.Spec {
	return api.Spec{
		Number: 222, Category: api.CategoryGames,
		Name: "guess", Aliases: []string{},
		Pattern: "<word>",
		Purpose: "Submit a puzzle word.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 0, UserSeconds: 2,
	}
}

func (Guess) Execute(c api.Context) (string, string) {
	return c.Games(), ""
}
