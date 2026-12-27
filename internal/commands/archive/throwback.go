package archive

import "github.com/night5037/e/internal/commands/api"

type Throwback struct{}

func (Throwback) Spec() api.Spec {
	return api.Spec{
		Number: 207, Category: api.CategoryYRG,
		Name: "throwback", Aliases: []string{},
		Pattern: "[year]",
		Purpose: "Return a dated archive pick.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Throwback) Execute(c api.Context) (string, string) {
	return c.Archive(), ""
}
