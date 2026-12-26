package games

import "github.com/night5037/e/internal/commands/api"

type WordGame struct{}

func (WordGame) Spec() api.Spec {
	return api.Spec{
		Number: 221, Category: api.CategoryGames,
		Name: "wordgame", Aliases: []string{"wordle"},
		Pattern: "[length]",
		Purpose: "Start a shared word puzzle.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 12,
	}
}

func (WordGame) Execute(c api.Context) (string, string) {
	return c.Games(), ""
}
