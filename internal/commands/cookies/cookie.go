package cookies

import "github.com/night5037/e/internal/commands/api"

type Cookie struct{}

func (Cookie) Spec() api.Spec {
	return api.Spec{
		Number: 55, Category: api.CategoryCookies,
		Name: "cookie", Aliases: []string{"giftcookie"},
		Pattern: "<@user>",
		Purpose: "Give one symbolic cookie to a consenting participant.",
		Mode:    api.Offline, Access: api.OptIn,
		GlobalSeconds: 5, UserSeconds: 60,
	}
}

func (Cookie) Execute(c api.Context) (string, string) {
	return c.Social()
}
