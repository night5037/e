package weather

import "github.com/night5037/e/internal/commands/api"

type Rain struct{}

func (Rain) Spec() api.Spec {
	return api.Spec{
		Number: 168, Category: api.CategoryWeather,
		Name: "rain", Aliases: []string{},
		Pattern: "<city>",
		Purpose: "Show the highest rain probability over six hours.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 15,
	}
}

func (Rain) Execute(c api.Context) (string, string) {
	return c.Weather(), ""
}
