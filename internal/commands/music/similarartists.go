package music

import "github.com/night5037/e/internal/commands/api"

type SimilarArtists struct{}

func (SimilarArtists) Spec() api.Spec {
	return api.Spec{
		Number: 150, Category: api.CategoryMusic,
		Name: "similarartists", Aliases: []string{},
		Pattern: "<artist>",
		Purpose: "Suggest related artists using public similarity data.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (SimilarArtists) Execute(c api.Context) (string, string) {
	return c.Music(), ""
}
