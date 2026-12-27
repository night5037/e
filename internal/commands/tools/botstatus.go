package tools

import "github.com/night5037/e/internal/commands/api"

type BotStatus struct{}

func (BotStatus) Spec() api.Spec {
	return api.Spec{
		Number: 255, Category: api.CategoryTools,
		Name: "botstatus", Aliases: []string{},
		Pattern: "",
		Purpose: "Check service availability.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (BotStatus) Execute(c api.Context) (string, string) {
	return c.ServiceInfo(), ""
}
