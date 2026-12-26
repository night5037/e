package weather

import "github.com/night5037/e/internal/commands/api"

type TimeConvert struct{}

func (TimeConvert) Spec() api.Spec {
	return api.Spec{
		Number: 171, Category: api.CategoryTime,
		Name: "timeconvert", Aliases: []string{"tzconvert"},
		Pattern: "<date> <time> <from> <to>",
		Purpose: "Convert a date and time between zones.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 3, UserSeconds: 8,
	}
}

func (TimeConvert) Execute(c api.Context) (string, string) {
	return c.Weather(), ""
}
