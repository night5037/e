package reminders

import (
	"github.com/night5037/e/internal/commands/api"
)

type UnpauseAlerts struct{}

func (UnpauseAlerts) Spec() api.Spec {
	return api.Spec{
		Number: 27, Category: api.CategoryReminders,
		Name: "unpausealerts", Aliases: []string{},
		Pattern: "",
		Purpose: "Resume paused scheduled notices.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 2, UserSeconds: 10,
	}
}

func (UnpauseAlerts) Execute(c api.Context) (string, string) {
	return c.Timer(true)
}
