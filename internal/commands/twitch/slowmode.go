package twitch

import "github.com/night5037/e/internal/commands/api"

type SlowMode struct{}

func (SlowMode) Spec() api.Spec {
	return api.Spec{
		Number: 82, Category: api.CategoryTwitch,
		Name: "slowmode", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Check the channel's minimum interval between messages.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (SlowMode) Execute(c api.Context) (string, string) {
	return c.Twitch()
}
