package aliases

import "github.com/night5037/e/internal/commands/api"

type Alias struct{}

func (Alias) Spec() api.Spec {
	return api.Spec{
		Number: 37, Category: api.CategoryAliases,
		Name: "alias", Aliases: []string{},
		Pattern: "<shortcut> <command> [args]",
		Purpose: "Save a private shortcut for an allowed command.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 2, UserSeconds: 10,
	}
}

func (Alias) Execute(c api.Context) (string, string) {
	return c.Shortcut()
}
