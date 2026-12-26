package games

import "github.com/night5037/e/internal/commands/api"

type TicTacToe struct{}

func (TicTacToe) Spec() api.Spec {
	return api.Spec{
		Number: 233, Category: api.CategoryGames,
		Name: "tictactoe", Aliases: []string{"ttt"},
		Pattern: "",
		Purpose: "Open a two-player grid.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 12,
	}
}

func (TicTacToe) Execute(c api.Context) (string, string) {
	return c.Games(), ""
}
