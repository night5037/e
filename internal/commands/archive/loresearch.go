package archive

import "github.com/night5037/e/internal/commands/api"

type LoreSearch struct{}

func (LoreSearch) Spec() api.Spec {
	return api.Spec{
		Number: 213, Category: api.CategoryYRG,
		Name: "loresearch", Aliases: []string{},
		Pattern: "<words>",
		Purpose: "Find matching knowledge keys.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (LoreSearch) Execute(c api.Context) (string, string) {
	return c.Archive(), ""
}
