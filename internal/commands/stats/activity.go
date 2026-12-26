package stats

import "github.com/night5037/e/internal/commands/api"

type Activity struct{}

func (Activity) Spec() api.Spec {
	return api.Spec{
		Number: 51, Category: api.CategoryStats,
		Name: "activity", Aliases: []string{},
		Pattern: "[period]",
		Purpose: "Show your active days and average messages per active day.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 4, UserSeconds: 20,
	}
}

func (Activity) Execute(c api.Context) (string, string) {
	return c.Stats(), ""
}
