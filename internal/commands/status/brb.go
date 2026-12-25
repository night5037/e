package status

import (
	"github.com/night5037/e/internal/commands/api"
)

type BRB struct{}

func (BRB) Spec() api.Spec {
	return api.Spec{
		Number: 13, Category: api.CategoryStatus,
		Name: "brb", Aliases: []string{},
		Pattern: "[reason]",
		Purpose: "Set a short break with automatic expiry after 15 minutes.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 3, UserSeconds: 5,
	}
}

func (BRB) Execute(c api.Context) (string, string) {
	return c.Away.BRB(c.User, c.Arg(0), c.Now), ""
}
