package reminders

import (
	"github.com/night5037/e/internal/commands/api"
)

type NextReminder struct{}

func (NextReminder) Spec() api.Spec {
	return api.Spec{
		Number: 25, Category: api.CategoryReminders,
		Name: "nextreminder", Aliases: []string{},
		Pattern: "",
		Purpose: "Show time remaining on your nearest scheduled notice.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 2, UserSeconds: 5,
	}
}

func (NextReminder) Execute(c api.Context) (string, string) {
	return c.Timer(false)
}
