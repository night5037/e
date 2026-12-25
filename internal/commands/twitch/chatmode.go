package twitch

import "github.com/night5037/e/internal/commands/api"

type ChatMode struct{}

func (ChatMode) Spec() api.Spec {
	return api.Spec{
		Number: 81, Category: api.CategoryTwitch,
		Name: "chatmode", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Summarize public chat restrictions.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (ChatMode) Execute(c api.Context) (string, string) {
	return c.Twitch()
}
