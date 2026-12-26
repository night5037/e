package games

import "github.com/night5037/e/internal/commands/api"

type GameBoard struct{}

func (GameBoard) Spec() api.Spec {
	return api.Spec{
		Number: 238, Category: api.CategoryGames,
		Name: "gameboard", Aliases: []string{},
		Pattern: "",
		Purpose: "Show current board and turn.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 12,
	}
}

func (GameBoard) Execute(c api.Context) (string, string) {
	return c.Games(), ""
}
