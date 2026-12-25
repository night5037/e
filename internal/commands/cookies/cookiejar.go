package cookies

import "github.com/night5037/e/internal/commands/api"

type CookieJar struct{}

func (CookieJar) Spec() api.Spec {
	return api.Spec{
		Number: 59, Category: api.CategoryCookies,
		Name: "cookiejar", Aliases: []string{},
		Pattern: "[period]",
		Purpose: "Count community cookies exchanged.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 8, UserSeconds: 30,
	}
}

func (CookieJar) Execute(c api.Context) (string, string) {
	return c.Social()
}
