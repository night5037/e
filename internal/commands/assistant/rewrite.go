package assistant

import "github.com/night5037/e/internal/commands/api"

type Rewrite struct{}

func (Rewrite) Spec() api.Spec {
	return api.Spec{
		Number: 246, Category: api.CategoryAI,
		Name: "rewrite", Aliases: []string{},
		Pattern: "<text>",
		Purpose: "Rephrase the supplied text.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 8, UserSeconds: 30,
	}
}

func (Rewrite) Execute(c api.Context) (string, string) {
	return c.Assistant(), ""
}
