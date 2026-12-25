package status

import (
	"strings"

	"github.com/night5037/e/internal/commands/api"
)

type Status struct{}

func (Status) Spec() api.Spec {
	return api.Spec{
		Number: 15, Category: api.CategoryStatus,
		Name: "status", Aliases: []string{},
		Pattern: "[@user]",
		Purpose: "Show a voluntarily shared status.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 3, UserSeconds: 10,
	}
}

func (Status) Execute(c api.Context) (string, string) {
	target := strings.ToLower(strings.TrimPrefix(c.Arg(0), "@"))
	if target == "" {
		target = c.User
	}
	return c.Away.Status(c.User, target, c.Now, c.CanView(target)), ""
}
