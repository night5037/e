package preferences

import "github.com/night5037/e/internal/commands/api"

type Timezone struct{}

func (Timezone) Spec() api.Spec {
	return api.Spec{
		Number: 28, Category: api.CategoryPreferences,
		Name: "timezone", Aliases: []string{"tz"},
		Pattern: "<zone>",
		Purpose: "Set your preferred IANA timezone.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 1, UserSeconds: 10,
	}
}

func (Timezone) Execute(c api.Context) (string, string) {
	return c.Settings()
}
