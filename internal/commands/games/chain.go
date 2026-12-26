package games

import "github.com/night5037/e/internal/commands/api"

type Chain struct{}

func (Chain) Spec() api.Spec {
	return api.Spec{
		Number: 231, Category: api.CategoryGames,
		Name: "chain", Aliases: []string{},
		Pattern: "",
		Purpose: "Start word association.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 12,
	}
}

func (Chain) Execute(c api.Context) (string, string) {
	return c.Games(), ""
}
