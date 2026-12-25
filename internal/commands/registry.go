// Package commands registers the executable local commands.
package commands

import (
	"github.com/night5037/e/internal/commands/api"
	"github.com/night5037/e/internal/commands/general"
	"github.com/night5037/e/internal/commands/privacy"
	"github.com/night5037/e/internal/commands/reminders"
	"github.com/night5037/e/internal/commands/status"
)

func Active() []api.Command {
	return []api.Command{
		general.Commands{},
		general.Ping{},
		status.AFK{},
		status.Goodnight{},
		status.RestoreAFK{},
		reminders.Remind{},
		reminders.Reminders{},
		reminders.Unset{},
		privacy.Block{},
		privacy.Unblock{},
		privacy.OptOut{},
		privacy.OptIn{},
		status.BRB{},
		status.Back{},
		status.Status{},
		status.AwayUntil{},
		status.Quiet{},
		status.Resume{},
		reminders.RemindAt{},
		reminders.Snooze{},
		reminders.Reschedule{},
		reminders.RepeatReminder{},
		reminders.RemindUser{},
		reminders.NextChat{},
		reminders.NextReminder{},
		reminders.PauseAlerts{},
		reminders.UnpauseAlerts{},
	}
}
