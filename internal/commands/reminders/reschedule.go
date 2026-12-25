package reminders

import (
	"github.com/night5037/e/internal/commands/api"
)

type Reschedule struct{}

func (Reschedule) Spec() api.Spec {
	return api.Spec{
		Number: 21, Category: api.CategoryReminders,
		Name: "reschedule", Aliases: []string{},
		Pattern: "<id> <duration>",
		Purpose: "Move a pending reminder relative to now.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 1, UserSeconds: 5,
	}
}

func (Reschedule) Execute(c api.Context) (string, string) {
	return c.Timer(true)
}
