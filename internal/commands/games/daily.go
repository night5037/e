package games

import "github.com/night5037/e/internal/commands/api"

type Daily struct{}

func (Daily) Spec() api.Spec {
	return api.Spec{
		Number: 230, Category: api.CategoryGames,
		Name: "daily", Aliases: []string{},
		Pattern: "",
		Purpose: "Open today\u2019s challenge.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 12,
	}
}

func (Daily) Execute(c api.Context) (string, string) {
	return c.Quiz(), ""
}
