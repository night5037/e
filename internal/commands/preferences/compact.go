package preferences

import "github.com/night5037/e/internal/commands/api"

type Compact struct{}

func (Compact) Spec() api.Spec {
	return api.Spec{
		Number: 31, Category: api.CategoryPreferences,
		Name: "compact", Aliases: []string{},
		Pattern: "<on/off>",
		Purpose: "Choose shorter replies for your requests.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 1, UserSeconds: 5,
	}
}

func (Compact) Execute(c api.Context) (string, string) {
	return c.Settings()
}
