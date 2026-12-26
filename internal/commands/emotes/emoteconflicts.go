package emotes

import "github.com/night5037/e/internal/commands/api"

type EmoteConflicts struct{}

func (EmoteConflicts) Spec() api.Spec {
	return api.Spec{
		Number: 130, Category: api.CategoryEmotes,
		Name: "emoteconflicts", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Find codes shared by multiple active emote providers.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 20,
	}
}

func (EmoteConflicts) Execute(c api.Context) (string, string) {
	return c.CatalogEmotes(), ""
}
