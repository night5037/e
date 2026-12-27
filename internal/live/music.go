package live

import (
	"context"
	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/lastfm"
)

const MusicNames = "linklastfm unlinklastfm song scrobbles plays trackplays whoknows topartists toptracks topalbums compat topcompat recenttracks weekplays similarartists artisttags"

func (c *Chat) musicHandler() command.Handler {
	c.music = lastfm.New()
	return func(ctx context.Context, r command.Request) (string, error) {
		return c.music.Chat(ctx, r.UserID, r.SubjectID, r.Command.Name, r.Args), nil
	}
}
