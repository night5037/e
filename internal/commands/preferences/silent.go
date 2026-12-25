package preferences

import "github.com/night5037/e/internal/commands/api"

type Silent struct{}

func (Silent) Spec() api.Spec {
	return api.Spec{
		Number: 32, Category: api.CategoryPreferences,
		Name: "silent", Aliases: []string{},
		Pattern: "<on/off>",
		Purpose: "Suppress routine error replies to your commands.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 1, UserSeconds: 5,
	}
}

func (Silent) Execute(c api.Context) (string, string) {
	return c.Settings()
}
