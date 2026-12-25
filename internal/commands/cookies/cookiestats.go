package cookies

import "github.com/night5037/e/internal/commands/api"

type CookieStats struct{}

func (CookieStats) Spec() api.Spec {
	return api.Spec{
		Number: 57, Category: api.CategoryCookies,
		Name: "cookiestats", Aliases: []string{},
		Pattern: "",
		Purpose: "Compare your sent and received cookies.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 3, UserSeconds: 15,
	}
}

func (CookieStats) Execute(c api.Context) (string, string) {
	return c.Social()
}
