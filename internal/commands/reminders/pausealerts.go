package reminders

import (
	"github.com/night5037/e/internal/commands/api"
)

type PauseAlerts struct{}

func (PauseAlerts) Spec() api.Spec {
	return api.Spec{
		Number: 26, Category: api.CategoryReminders,
		Name: "pausealerts", Aliases: []string{},
		Pattern: "<duration>",
		Purpose: "Hold your scheduled notices temporarily.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 2, UserSeconds: 10,
	}
}

func (PauseAlerts) Execute(c api.Context) (string, string) {
	return c.Timer(true)
}
