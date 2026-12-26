package stats

import "github.com/night5037/e/internal/commands/api"

type TopChatters struct{}

func (TopChatters) Spec() api.Spec {
	return api.Spec{
		Number: 47, Category: api.CategoryStats,
		Name: "topchatters", Aliases: []string{},
		Pattern: "[period]",
		Purpose: "Rank consenting participants by recorded message totals.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (TopChatters) Execute(c api.Context) (string, string) {
	return c.Stats(), ""
}
