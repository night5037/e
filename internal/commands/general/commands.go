package general

import (
	"github.com/night5037/e/internal/commands/api"
)

type Commands struct{}

func (Commands) Spec() api.Spec {
	return api.Spec{
		Number: 1, Category: api.CategoryGeneral,
		Name: "commands", Aliases: []string{"help"},
		Pattern: "[command]",
		Purpose: "Show syntax, aliases and cooldowns for one command.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 3,
	}
}

func (Commands) Execute(c api.Context) (string, string) {
	return c.Help(), ""
}
