package events

import "github.com/night5037/e/internal/commands/api"

type GiftVolume struct{}

func (GiftVolume) Spec() api.Spec {
	return api.Spec{
		Number: 117, Category: api.CategoryEvents,
		Name: "giftvolume", Aliases: []string{},
		Pattern: "[year]",
		Purpose: "Show total gifted subscriptions recorded for the channel.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 12, UserSeconds: 40,
	}
}

func (GiftVolume) Execute(c api.Context) (string, string) {
	return c.Events(), ""
}
