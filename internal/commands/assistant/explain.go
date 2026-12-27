package assistant

import "github.com/night5037/e/internal/commands/api"

type Explain struct{}

func (Explain) Spec() api.Spec {
	return api.Spec{
		Number: 245, Category: api.CategoryAI,
		Name: "explain", Aliases: []string{},
		Pattern: "<phrase>",
		Purpose: "Explain supplied wording.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 8, UserSeconds: 30,
	}
}

func (Explain) Execute(c api.Context) (string, string) {
	return c.Assistant(), ""
}
