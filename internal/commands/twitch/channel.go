package twitch

import "github.com/night5037/e/internal/commands/api"

type Channel struct{}

func (Channel) Spec() api.Spec {
	return api.Spec{
		Number: 76, Category: api.CategoryTwitch,
		Name: "channel", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Link to the official Twitch channel.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Channel) Execute(c api.Context) (string, string) {
	return c.Twitch()
}
