package games

import "github.com/night5037/e/internal/commands/api"

type Trivia struct{}

func (Trivia) Spec() api.Spec {
	return api.Spec{
		Number: 215, Category: api.CategoryGames,
		Name: "trivia", Aliases: []string{},
		Pattern: "[topic]",
		Purpose: "Start a general quiz.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 12,
	}
}

func (Trivia) Execute(c api.Context) (string, string) {
	return c.Quiz(), ""
}
