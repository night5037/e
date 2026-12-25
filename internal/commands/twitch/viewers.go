package twitch

import "github.com/night5037/e/internal/commands/api"

type Viewers struct{}

func (Viewers) Spec() api.Spec {
	return api.Spec{
		Number: 75, Category: api.CategoryTwitch,
		Name: "viewers", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Show current concurrent viewers.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Viewers) Execute(c api.Context) (string, string) {
	return c.Twitch()
}
