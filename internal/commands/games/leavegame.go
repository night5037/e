package games

import "github.com/night5037/e/internal/commands/api"

type LeaveGame struct{}

func (LeaveGame) Spec() api.Spec {
	return api.Spec{
		Number: 239, Category: api.CategoryGames,
		Name: "leavegame", Aliases: []string{},
		Pattern: "",
		Purpose: "Leave the current match.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 0, UserSeconds: 2,
	}
}

func (LeaveGame) Execute(c api.Context) (string, string) {
	return c.Games(), ""
}
