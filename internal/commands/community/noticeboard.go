package community

import "github.com/night5037/e/internal/commands/api"

type Noticeboard struct{}

func (Noticeboard) Spec() api.Spec {
	return api.Spec{
		Number: 70, Category: api.CategoryCommunity,
		Name: "noticeboard", Aliases: []string{"board"},
		Pattern: "",
		Purpose: "Show the latest approved community notice.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (Noticeboard) Execute(c api.Context) (string, string) {
	return c.Ideas(), ""
}
