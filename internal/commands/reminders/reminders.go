package reminders

import (
	"github.com/night5037/e/internal/commands/api"
)

type Reminders struct{}

func (Reminders) Spec() api.Spec {
	return api.Spec{
		Number: 7, Category: api.CategoryReminders,
		Name: "reminders", Aliases: []string{"myreminders"},
		Pattern: "[page]",
		Purpose: "List your pending IDs and due times.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 1, UserSeconds: 5,
	}
}

func (Reminders) Execute(c api.Context) (string, string) {
	return c.Timer(false)
}
