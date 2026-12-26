package games

import "github.com/night5037/e/internal/commands/api"

type Play struct{}

func (Play) Spec() api.Spec {
	return api.Spec{
		Number: 235, Category: api.CategoryGames,
		Name: "play", Aliases: []string{},
		Pattern: "",
		Purpose: "Join an open lobby.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 0, UserSeconds: 2,
	}
}

func (Play) Execute(c api.Context) (string, string) {
	return c.Games(), ""
}
