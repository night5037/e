package assistant

import "github.com/night5037/e/internal/commands/api"

type FactCheck struct{}

func (FactCheck) Spec() api.Spec {
	return api.Spec{
		Number: 247, Category: api.CategoryAI,
		Name: "factcheck", Aliases: []string{},
		Pattern: "<claim>",
		Purpose: "Compare a claim with reviewed sources.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 8, UserSeconds: 30,
	}
}

func (FactCheck) Execute(c api.Context) (string, string) {
	return c.Assistant(), ""
}
