package utility

import "github.com/night5037/e/internal/commands/api"

type Calculate struct{}

func (Calculate) Spec() api.Spec {
	return api.Spec{
		Number: 200, Category: api.CategoryUtilities,
		Name: "calculate", Aliases: []string{"calc"},
		Pattern: "<expression>",
		Purpose: "Evaluate a bounded arithmetic expression.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 3, UserSeconds: 8,
	}
}

func (Calculate) Execute(c api.Context) (string, string) {
	return c.Utility(), ""
}
