package aliases

import "github.com/night5037/e/internal/commands/api"

type Unalias struct{}

func (Unalias) Spec() api.Spec {
	return api.Spec{
		Number: 39, Category: api.CategoryAliases,
		Name: "unalias", Aliases: []string{},
		Pattern: "<shortcut>",
		Purpose: "Remove one of your shortcuts.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 1, UserSeconds: 5,
	}
}

func (Unalias) Execute(c api.Context) (string, string) {
	return c.Shortcut()
}
