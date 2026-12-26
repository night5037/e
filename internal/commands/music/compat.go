package music

import "github.com/night5037/e/internal/commands/api"

type Compat struct{}

func (Compat) Spec() api.Spec {
	return api.Spec{
		Number: 144, Category: api.CategoryMusic,
		Name: "compat", Aliases: []string{"compare"},
		Pattern: "<@user>",
		Purpose: "Compare your top 50 artists over 90 days using shared names.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 8, UserSeconds: 30,
	}
}

func (Compat) Execute(c api.Context) (string, string) {
	return c.Music(), ""
}
