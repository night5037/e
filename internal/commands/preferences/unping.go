package preferences

import "github.com/night5037/e/internal/commands/api"

type Unping struct{}

func (Unping) Spec() api.Spec {
	return api.Spec{
		Number: 30, Category: api.CategoryPreferences,
		Name: "unping", Aliases: []string{},
		Pattern: "<on/off>",
		Purpose: "Suppress direct tags in replies to you.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 1, UserSeconds: 5,
	}
}

func (Unping) Execute(c api.Context) (string, string) {
	return c.Settings()
}
