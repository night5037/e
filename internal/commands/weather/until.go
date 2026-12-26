package weather

import "github.com/night5037/e/internal/commands/api"

type Until struct{}

func (Until) Spec() api.Spec {
	return api.Spec{
		Number: 172, Category: api.CategoryTime,
		Name: "until", Aliases: []string{},
		Pattern: "<date> [zone]",
		Purpose: "Count down to midnight on a date, defaulting to UTC.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 3, UserSeconds: 8,
	}
}

func (Until) Execute(c api.Context) (string, string) {
	return c.Weather(), ""
}
