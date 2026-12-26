package history

import "github.com/night5037/e/internal/commands/api"

type ChatVolume struct{}

func (ChatVolume) Spec() api.Spec {
	return api.Spec{
		Number: 104, Category: api.CategoryStreamHistory,
		Name: "chatvolume", Aliases: []string{},
		Pattern: "[period]",
		Purpose: "Show the channel's aggregate message volume.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (ChatVolume) Execute(c api.Context) (string, string) {
	return c.Aggregate(), ""
}
