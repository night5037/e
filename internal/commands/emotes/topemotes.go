package emotes

import "github.com/night5037/e/internal/commands/api"

type TopEmotes struct{}

func (TopEmotes) Spec() api.Spec {
	return api.Spec{
		Number: 133, Category: api.CategoryEmotes,
		Name: "topemotes", Aliases: []string{},
		Pattern: "[period]",
		Purpose: "Rank the most used channel emotes in a supported time window.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 20,
	}
}

func (TopEmotes) Execute(c api.Context) (string, string) {
	return c.Aggregate(), ""
}
