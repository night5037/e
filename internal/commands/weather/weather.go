package weather

import "github.com/night5037/e/internal/commands/api"

type Weather struct{}

func (Weather) Spec() api.Spec {
	return api.Spec{
		Number: 166, Category: api.CategoryWeather,
		Name: "weather", Aliases: []string{"wx"},
		Pattern: "<city>",
		Purpose: "Show temperature and current conditions.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 15,
	}
}

func (Weather) Execute(c api.Context) (string, string) {
	return c.Weather(), ""
}
