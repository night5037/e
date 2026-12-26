package emotes

import "github.com/night5037/e/internal/commands/api"

type TwitchEmotes struct{}

func (TwitchEmotes) Spec() api.Spec {
	return api.Spec{
		Number: 123, Category: api.CategoryEmotes,
		Name: "twitchemotes", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Count Twitch channel emotes by type.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 20,
	}
}

func (TwitchEmotes) Execute(c api.Context) (string, string) {
	return c.TwitchEmotes(), ""
}
