package twitch

import "github.com/night5037/e/internal/commands/api"

type StreamLanguage struct{}

func (StreamLanguage) Spec() api.Spec {
	return api.Spec{
		Number: 78, Category: api.CategoryTwitch,
		Name: "streamlanguage", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Show the channel broadcast language.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (StreamLanguage) Execute(c api.Context) (string, string) {
	return c.Twitch()
}
