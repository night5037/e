package profiles

import "github.com/night5037/e/internal/commands/api"

type JoinDate struct{}

func (JoinDate) Spec() api.Spec {
	return api.Spec{
		Number: 44, Category: api.CategoryProfiles,
		Name: "joindate", Aliases: []string{},
		Pattern: "",
		Purpose: "Show when you opted into community profiles.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 3, UserSeconds: 15,
	}
}

func (JoinDate) Execute(c api.Context) (string, string) {
	return c.Social()
}
