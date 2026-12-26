package games

import "github.com/night5037/e/internal/commands/api"

type Riddle struct{}

func (Riddle) Spec() api.Spec {
	return api.Spec{
		Number: 229, Category: api.CategoryGames,
		Name: "riddle", Aliases: []string{},
		Pattern: "",
		Purpose: "Start a riddle round.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 12,
	}
}

func (Riddle) Execute(c api.Context) (string, string) {
	return c.Quiz(), ""
}
