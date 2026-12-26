package history

import "github.com/night5037/e/internal/commands/api"

type UniqueChatters struct{}

func (UniqueChatters) Spec() api.Spec {
	return api.Spec{
		Number: 103, Category: api.CategoryStreamHistory,
		Name: "uniquechatters", Aliases: []string{},
		Pattern: "[period]",
		Purpose: "Report distinct chatters from an aggregated channel window.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (UniqueChatters) Execute(c api.Context) (string, string) {
	return c.Aggregate(), ""
}
