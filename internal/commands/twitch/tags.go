package twitch

import "github.com/night5037/e/internal/commands/api"

type Tags struct{}

func (Tags) Spec() api.Spec {
	return api.Spec{
		Number: 77, Category: api.CategoryTwitch,
		Name: "tags", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "List up to five channel tags.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Tags) Execute(c api.Context) (string, string) {
	return c.Twitch()
}
