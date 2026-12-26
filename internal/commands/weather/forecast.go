package weather

import "github.com/night5037/e/internal/commands/api"

type Forecast struct{}

func (Forecast) Spec() api.Spec {
	return api.Spec{
		Number: 167, Category: api.CategoryWeather,
		Name: "forecast", Aliases: []string{},
		Pattern: "<city>",
		Purpose: "Show the next three daily highs.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 15,
	}
}

func (Forecast) Execute(c api.Context) (string, string) {
	return c.Weather(), ""
}
