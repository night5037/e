package aliases

import "github.com/night5037/e/internal/commands/api"

type Aliases struct{}

func (Aliases) Spec() api.Spec {
	return api.Spec{
		Number: 38, Category: api.CategoryAliases,
		Name: "aliases", Aliases: []string{},
		Pattern: "[page]",
		Purpose: "List your shortcut names only.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 3, UserSeconds: 10,
	}
}

func (Aliases) Execute(c api.Context) (string, string) {
	return c.Shortcut()
}
