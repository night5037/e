package twitch

import "github.com/night5037/e/internal/commands/api"

type ChannelAge struct{}

func (ChannelAge) Spec() api.Spec {
	return api.Spec{
		Number: 90, Category: api.CategoryTwitch,
		Name: "channelage", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Show when the broadcaster account was created.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (ChannelAge) Execute(c api.Context) (string, string) {
	return c.Twitch()
}
