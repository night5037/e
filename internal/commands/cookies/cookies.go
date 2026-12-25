package cookies

import "github.com/night5037/e/internal/commands/api"

type Cookies struct{}

func (Cookies) Spec() api.Spec {
	return api.Spec{
		Number: 56, Category: api.CategoryCookies,
		Name: "cookies", Aliases: []string{"checkcookie"},
		Pattern: "[@user]",
		Purpose: "Show total virtual cookies received.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 3, UserSeconds: 15,
	}
}

func (Cookies) Execute(c api.Context) (string, string) {
	return c.Social()
}
