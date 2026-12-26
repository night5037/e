package emotes

import "github.com/night5037/e/internal/commands/api"

type RecentlyAdded struct{}

func (RecentlyAdded) Spec() api.Spec {
	return api.Spec{
		Number: 131, Category: api.CategoryEmotes,
		Name: "recentlyadded", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "List recent additions observed on the active 7TV set.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 20,
	}
}

func (RecentlyAdded) Execute(c api.Context) (string, string) {
	return c.SevenTV(), ""
}
