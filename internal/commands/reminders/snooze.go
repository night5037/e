package reminders

import (
	"github.com/night5037/e/internal/commands/api"
)

type Snooze struct{}

func (Snooze) Spec() api.Spec {
	return api.Spec{
		Number: 20, Category: api.CategoryReminders,
		Name: "snooze", Aliases: []string{},
		Pattern: "<id> <duration>",
		Purpose: "Delay your recent reminder from now.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 1, UserSeconds: 5,
	}
}

func (Snooze) Execute(c api.Context) (string, string) {
	return c.Timer(true)
}
