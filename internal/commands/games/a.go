package games

import "github.com/night5037/e/internal/commands/api"

type Answer struct{}

func (Answer) Spec() api.Spec {
	return api.Spec{
		Number: 217, Category: api.CategoryGames,
		Name: "a", Aliases: []string{"answer"},
		Pattern: "<guess>",
		Purpose: "Submit one quiz answer.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 0, UserSeconds: 1,
	}
}

func (Answer) Execute(c api.Context) (string, string) {
	return c.Quiz(), ""
}
