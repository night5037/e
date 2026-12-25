package twitch

import "github.com/night5037/e/internal/commands/api"

type StreamInfo struct{}

func (StreamInfo) Spec() api.Spec {
	return api.Spec{
		Number: 71, Category: api.CategoryTwitch,
		Name: "streaminfo", Aliases: []string{"si"},
		Pattern: "[channel]",
		Purpose: "Summarize the stream in one line.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (StreamInfo) Execute(c api.Context) (string, string) {
	return c.Twitch()
}
