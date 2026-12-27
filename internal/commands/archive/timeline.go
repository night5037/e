package archive

import "github.com/night5037/e/internal/commands/api"

type Timeline struct{}

func (Timeline) Spec() api.Spec {
	return api.Spec{
		Number: 212, Category: api.CategoryYRG,
		Name: "timeline", Aliases: []string{},
		Pattern: "<topic>",
		Purpose: "Order related dated references.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Timeline) Execute(c api.Context) (string, string) {
	return c.Archive(), ""
}
