package history

import "github.com/night5037/e/internal/commands/api"

type LastStream struct{}

func (LastStream) Spec() api.Spec {
	return api.Spec{
		Number: 92, Category: api.CategoryStreamHistory,
		Name: "laststream", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Summarize the most recent completed broadcast.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (LastStream) Execute(c api.Context) (string, string) {
	return c.History(), ""
}
