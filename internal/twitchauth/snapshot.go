package twitchauth

import (
	"context"
	"time"

	"github.com/night5037/e/internal/config"
	"github.com/night5037/e/internal/preview"
)

const (
	helix       = "https://api.twitch.tv/helix/"
	channelInfo = helix + "channels?broadcaster_id=" + preview.BroadcasterID
	streamInfo  = helix + "streams?user_id=" + preview.BroadcasterID
	chatInfo    = helix + "chat/settings?broadcaster_id=" + preview.BroadcasterID
)

// RefreshChannel is invoked explicitly by the desktop operator. Never serialize
// the credential pair, request headers, or raw provider responses.
func (s *Session) RefreshChannel(ctx context.Context, path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	token, _, err := s.checkLocked(ctx)
	if err != nil {
		return err
	}
	snap, err := s.readChannel(ctx, token)
	if err != nil {
		return err
	}
	return config.WriteLocal(path, snap)
}

func (s *Session) readChannel(ctx context.Context, access string) (preview.ChannelSnapshot, error) {
	return s.readFor(ctx, access, preview.BroadcasterID)
}
func (s *Session) readFor(ctx context.Context, access, id string) (preview.ChannelSnapshot, error) {
	var result preview.ChannelSnapshot
	var channels struct {
		Data []struct {
			ID       string `json:"broadcaster_id"`
			Game     string `json:"game_name"`
			Language string `json:"broadcaster_language"`
			Title    string
			Tags     []string
		}
	}
	if err := s.request(ctx, helix+"channels?broadcaster_id="+id, access, nil, &channels); err != nil {
		return result, err
	}
	if len(channels.Data) != 1 || channels.Data[0].ID != id {
		return result, ErrChannel
	}
	c := channels.Data[0]
	result = preview.ChannelSnapshot{Fetched: time.Now().UTC(), BroadcasterID: c.ID, Game: c.Game, Language: c.Language, Title: c.Title, Tags: c.Tags}
	var streams struct{ Data []preview.StreamRecord }
	if err := s.request(ctx, helix+"streams?user_id="+id, access, nil, &streams); err != nil {
		return result, err
	}
	if streams.Data == nil {
		return result, ErrService
	}
	if len(streams.Data) > 0 {
		if streams.Data[0].UserID != c.ID {
			return result, ErrChannel
		}
		result.Stream = &streams.Data[0]
	}
	var account struct {
		Data []struct {
			ID      string
			Created time.Time `json:"created_at"`
		}
	}
	if err := s.request(ctx, accountURL(id), access, nil, &account); err == nil && len(account.Data) == 1 && account.Data[0].ID == c.ID {
		result.Created = account.Data[0].Created
	}
	var chat struct{ Data []preview.ChatRecord }
	if err := s.request(ctx, helix+"chat/settings?broadcaster_id="+id, access, nil, &chat); err == nil && len(chat.Data) == 1 && chat.Data[0].ID == c.ID {
		result.Chat = &chat.Data[0]
	}
	return result, nil
}

// LiveChannel uses the verified chat grant and never writes a desktop snapshot.
func (s *Session) LiveChannel(ctx context.Context) (preview.ChannelSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	access, _, err := s.checkLocked(ctx)
	if err != nil {
		return preview.ChannelSnapshot{}, err
	}
	return s.readChannel(ctx, access)
}
func accountURL(id string) string {
	if id == preview.BroadcasterID {
		return users
	}
	return helix + "users?id=" + id
}
func (s *Session) ChannelByLogin(ctx context.Context, login string) (preview.ChannelSnapshot, error) {
	id, err := s.ResolveLogin(ctx, login)
	if err != nil {
		return preview.ChannelSnapshot{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	token, _, err := s.checkLocked(ctx)
	if err != nil {
		return preview.ChannelSnapshot{}, err
	}
	return s.readFor(ctx, token, id)
}
