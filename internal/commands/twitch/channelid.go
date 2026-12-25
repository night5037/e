package twitch

import "github.com/night5037/e/internal/commands/api"

type ChannelID struct{}

func (ChannelID) Spec() api.Spec {
	return api.Spec{
		Number: 87, Category: api.CategoryTwitch,
		Name: "channelid", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Resolve a broadcaster login to a Twitch channel ID.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (ChannelID) Execute(c api.Context) (string, string) {
	return c.Twitch()
}
