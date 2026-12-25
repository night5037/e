package preferences

import "github.com/night5037/e/internal/commands/api"

type Language struct{}

func (Language) Spec() api.Spec {
	return api.Spec{
		Number: 33, Category: api.CategoryPreferences,
		Name: "language", Aliases: []string{"lang"},
		Pattern: "<code>",
		Purpose: "Choose an installed interface language.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 1, UserSeconds: 5,
	}
}

func (Language) Execute(c api.Context) (string, string) {
	return c.Settings()
}
