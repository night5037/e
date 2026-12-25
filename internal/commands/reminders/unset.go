package reminders

import (
	"github.com/night5037/e/internal/commands/api"
)

type Unset struct{}

func (Unset) Spec() api.Spec {
	return api.Spec{
		Number: 8, Category: api.CategoryReminders,
		Name: "unset", Aliases: []string{"cancel"},
		Pattern: "<id>",
		Purpose: "Cancel one of your pending reminders.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 1, UserSeconds: 3,
	}
}

func (Unset) Execute(c api.Context) (string, string) {
	return c.Timer(true)
}
