package twitch

import "github.com/night5037/e/internal/commands/api"

type Title struct{}

func (Title) Spec() api.Spec {
	return api.Spec{
		Number: 73, Category: api.CategoryTwitch,
		Name: "title", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Show the current channel title.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Title) Execute(c api.Context) (string, string) {
	return c.Twitch()
}
