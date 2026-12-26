package stats

import "github.com/night5037/e/internal/commands/api"

type Streak struct{}

func (Streak) Spec() api.Spec {
	return api.Spec{
		Number: 50, Category: api.CategoryStats,
		Name: "streak", Aliases: []string{},
		Pattern: "",
		Purpose: "Show consecutive active UTC days.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 3, UserSeconds: 15,
	}
}

func (Streak) Execute(c api.Context) (string, string) {
	return c.Stats(), ""
}
