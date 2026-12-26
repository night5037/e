package weather

import "github.com/night5037/e/internal/commands/api"

type Weekday struct{}

func (Weekday) Spec() api.Spec {
	return api.Spec{
		Number: 173, Category: api.CategoryTime,
		Name: "weekday", Aliases: []string{},
		Pattern: "<date>",
		Purpose: "Find the day of the week for a calendar date.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 3, UserSeconds: 8,
	}
}

func (Weekday) Execute(c api.Context) (string, string) {
	return c.Weather(), ""
}
