package twitch

import "github.com/night5037/e/internal/commands/api"

type Schedule struct{}

func (Schedule) Spec() api.Spec {
	return api.Spec{
		Number: 79, Category: api.CategoryTwitch,
		Name: "schedule", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Link to the broadcaster's public schedule.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Schedule) Execute(c api.Context) (string, string) {
	return c.Twitch()
}
