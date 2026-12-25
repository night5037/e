package twitch

import "github.com/night5037/e/internal/commands/api"

type Game struct{}

func (Game) Spec() api.Spec {
	return api.Spec{
		Number: 74, Category: api.CategoryTwitch,
		Name: "game", Aliases: []string{"category"},
		Pattern: "[channel]",
		Purpose: "Show the configured Twitch category.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Game) Execute(c api.Context) (string, string) {
	return c.Twitch()
}
