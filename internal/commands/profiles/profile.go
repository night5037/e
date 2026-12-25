package profiles

import "github.com/night5037/e/internal/commands/api"

type Profile struct{}

func (Profile) Spec() api.Spec {
	return api.Spec{
		Number: 40, Category: api.CategoryProfiles,
		Name: "profile", Aliases: []string{},
		Pattern: "[@user]",
		Purpose: "Display an opted-in public profile card.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 4, UserSeconds: 15,
	}
}

func (Profile) Execute(c api.Context) (string, string) {
	return c.Social()
}
