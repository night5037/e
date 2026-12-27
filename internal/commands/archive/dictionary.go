package archive

import "github.com/night5037/e/internal/commands/api"

type Dictionary struct{}

func (Dictionary) Spec() api.Spec {
	return api.Spec{
		Number: 202, Category: api.CategoryYRG,
		Name: "dictionary", Aliases: []string{"yrgdict"},
		Pattern: "<term>",
		Purpose: "Explain YRG usage.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Dictionary) Execute(c api.Context) (string, string) {
	return c.Archive(), ""
}
