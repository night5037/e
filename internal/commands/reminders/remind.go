package reminders

import (
	"github.com/night5037/e/internal/commands/api"
)

type Remind struct{}

func (Remind) Spec() api.Spec {
	return api.Spec{
		Number: 6, Category: api.CategoryReminders,
		Name: "remind", Aliases: []string{"remindme"},
		Pattern: "<duration> <note>",
		Purpose: "Create a personal reminder with a persistent ID.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 1, UserSeconds: 5,
	}
}

func (Remind) Execute(c api.Context) (string, string) {
	return c.Timer(true)
}
