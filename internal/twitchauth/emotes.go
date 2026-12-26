package twitchauth

import (
	"context"
	"slices"
	"time"

	"github.com/night5037/e/internal/config"
	"github.com/night5037/e/internal/preview"
)

const emoteInfo = helix + "chat/emotes?broadcaster_id=" + preview.BroadcasterID

// RefreshEmotes runs only on an operator refresh. A failed request or invalid
// response leaves any previous channel and emote snapshots untouched.
// https://dev.twitch.tv/docs/api/reference/chat#get-channel-emotes
func (s *Session) RefreshEmotes(ctx context.Context, path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	access, _, err := s.checkLocked(ctx)
	if err != nil {
		return err
	}
	var response struct {
		Data []struct {
			Name, ID string
			Type     string `json:"emote_type"`
			Format   []string
		}
	}
	if err = s.request(ctx, emoteInfo, access, nil, &response); err != nil {
		return err
	}
	if response.Data == nil || len(response.Data) > 1024 {
		return ErrService
	}
	snap := preview.TwitchEmoteSnapshot{
		BroadcasterID: preview.BroadcasterID,
		Fetched:       time.Now().UTC(),
		Entries:       make([]preview.TwitchEmoteEntry, 0, len(response.Data)),
	}
	for _, item := range response.Data {
		animated := slices.Contains(item.Format, "animated")
		if !animated && !slices.Contains(item.Format, "static") {
			return ErrService
		}
		e := preview.TwitchEmoteEntry{Name: item.Name, ID: item.ID, Type: item.Type, Animated: animated}
		e.URL = e.CDN()
		snap.Entries = append(snap.Entries, e)
	}
	if !snap.Valid(time.Now()) {
		return ErrService
	}
	if config.WriteLocal(path, snap) != nil {
		return ErrStorage
	}
	return nil
}
