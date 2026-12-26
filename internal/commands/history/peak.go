package history

import "github.com/night5037/e/internal/commands/api"

type Peak struct{}

func (Peak) Spec() api.Spec {
	return api.Spec{
		Number: 98, Category: api.CategoryStreamHistory,
		Name: "peak", Aliases: []string{},
		Pattern: "[period]",
		Purpose: "Return the highest recorded concurrent viewer count.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (Peak) Execute(c api.Context) (string, string) {
	return c.Aggregate(), ""
}
