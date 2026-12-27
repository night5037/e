package tools

import "github.com/night5037/e/internal/commands/api"

type Changelog struct{}

func (Changelog) Spec() api.Spec {
	return api.Spec{
		Number: 256, Category: api.CategoryTools,
		Name: "changelog", Aliases: []string{},
		Pattern: "",
		Purpose: "Show release notes.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (Changelog) Execute(c api.Context) (string, string) {
	return c.ServiceInfo(), ""
}
