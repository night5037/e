package status

import (
	"github.com/night5037/e/internal/commands/api"
)

type AwayUntil struct{}

func (AwayUntil) Spec() api.Spec {
	return api.Spec{
		Number: 16, Category: api.CategoryStatus,
		Name: "awayuntil", Aliases: []string{},
		Pattern: "<time> [note]",
		Purpose: "Set an away status until the next specified local time.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 3, UserSeconds: 5,
	}
}

func (AwayUntil) Execute(c api.Context) (string, string) {
	return c.Away.Until(c.User, c.Arg(0), c.Arg(1), c.Now), ""
}
