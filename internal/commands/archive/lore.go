package archive

import "github.com/night5037/e/internal/commands/api"

type Lore struct{}

func (Lore) Spec() api.Spec {
	return api.Spec{
		Number: 201, Category: api.CategoryYRG,
		Name: "lore", Aliases: []string{},
		Pattern: "<topic>",
		Purpose: "Explain a sourced community reference.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Lore) Execute(c api.Context) (string, string) {
	return c.Archive(), ""
}
