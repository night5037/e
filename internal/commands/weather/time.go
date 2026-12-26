package weather

import "github.com/night5037/e/internal/commands/api"

type Time struct{}

func (Time) Spec() api.Spec {
	return api.Spec{
		Number: 170, Category: api.CategoryTime,
		Name: "time", Aliases: []string{"localtime"},
		Pattern: "<zone>",
		Purpose: "Show local time in a named time zone.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 3, UserSeconds: 8,
	}
}

func (Time) Execute(c api.Context) (string, string) {
	return c.Weather(), ""
}
