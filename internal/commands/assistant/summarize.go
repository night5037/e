package assistant

import "github.com/night5037/e/internal/commands/api"

type Summarize struct{}

func (Summarize) Spec() api.Spec {
	return api.Spec{
		Number: 249, Category: api.CategoryAI,
		Name: "summarize", Aliases: []string{},
		Pattern: "<text>",
		Purpose: "Condense the requester\u2019s supplied text.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 8, UserSeconds: 30,
	}
}

func (Summarize) Execute(c api.Context) (string, string) {
	return c.Assistant(), ""
}
