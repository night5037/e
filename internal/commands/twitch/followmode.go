package twitch

import "github.com/night5037/e/internal/commands/api"

type FollowMode struct{}

func (FollowMode) Spec() api.Spec {
	return api.Spec{
		Number: 83, Category: api.CategoryTwitch,
		Name: "followmode", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Explain the channel's minimum follow duration for chat.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (FollowMode) Execute(c api.Context) (string, string) {
	return c.Twitch()
}
