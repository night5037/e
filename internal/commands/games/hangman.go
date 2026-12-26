package games

import "github.com/night5037/e/internal/commands/api"

type Hangman struct{}

func (Hangman) Spec() api.Spec {
	return api.Spec{
		Number: 223, Category: api.CategoryGames,
		Name: "hangman", Aliases: []string{},
		Pattern: "",
		Purpose: "Start a letter puzzle.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 12,
	}
}

func (Hangman) Execute(c api.Context) (string, string) {
	return c.Games(), ""
}
