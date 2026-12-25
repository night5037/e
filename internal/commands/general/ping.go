package general

import (
	"github.com/night5037/e/internal/commands/api"
)

type Ping struct{}

func (Ping) Spec() api.Spec {
	return api.Spec{
		Number: 2, Category: api.CategoryGeneral,
		Name: "ping", Aliases: []string{},
		Pattern: "",
		Purpose: "Check whether the bot can respond.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 10,
	}
}

func (Ping) Execute(c api.Context) (string, string) {
	return "Pong! Local preview only.", ""
}
