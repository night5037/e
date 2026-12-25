package profiles

import "github.com/night5037/e/internal/commands/api"

type TitleBadge struct{}

func (TitleBadge) Spec() api.Spec {
	return api.Spec{
		Number: 43, Category: api.CategoryProfiles,
		Name: "titlebadge", Aliases: []string{},
		Pattern: "<title>",
		Purpose: "Equip an earned profile title.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 2, UserSeconds: 10,
	}
}

func (TitleBadge) Execute(c api.Context) (string, string) {
	return c.Social()
}
