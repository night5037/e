package weather

import "github.com/night5037/e/internal/commands/api"

type Sunset struct{}

func (Sunset) Spec() api.Spec {
	return api.Spec{
		Number: 169, Category: api.CategoryWeather,
		Name: "sunset", Aliases: []string{},
		Pattern: "<city>",
		Purpose: "Get local sunrise and sunset times.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 15,
	}
}

func (Sunset) Execute(c api.Context) (string, string) {
	return c.Weather(), ""
}
