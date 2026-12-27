package archive

import "github.com/night5037/e/internal/commands/api"

type Source struct{}

func (Source) Spec() api.Spec {
	return api.Spec{
		Number: 211, Category: api.CategoryYRG,
		Name: "source", Aliases: []string{},
		Pattern: "<key>",
		Purpose: "Return evidence for a card.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Source) Execute(c api.Context) (string, string) {
	return c.Archive(), ""
}
