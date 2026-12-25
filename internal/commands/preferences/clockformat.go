package preferences

import "github.com/night5037/e/internal/commands/api"

type ClockFormat struct{}

func (ClockFormat) Spec() api.Spec {
	return api.Spec{
		Number: 29, Category: api.CategoryPreferences,
		Name: "clockformat", Aliases: []string{},
		Pattern: "<format>",
		Purpose: "Choose 12h or 24h reminder times.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 1, UserSeconds: 5,
	}
}

func (ClockFormat) Execute(c api.Context) (string, string) {
	return c.Settings()
}
