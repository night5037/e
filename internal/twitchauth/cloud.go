package twitchauth

import (
	"context"
	"errors"
	"net/url"
)

// CloudFlow keeps the PKCE verifier and redirect bound to the initiating session.
// The HTTP handler owns expiry, browser binding and single-use enforcement.
type CloudFlow struct {
	session            *Session
	verifier, redirect string
}

func (s *Session) CloudConfigured(origin, clientID string) bool {
	u, err := url.Parse(origin)
	return s != nil && s.bot == "1621990854" && s.client == clientID &&
		err == nil && u.Hostname() != "" && origin == "https://"+u.Host
}

func (s *Session) BeginCloud(origin, clientID string) (flow *CloudFlow, state, target string) {
	if !s.CloudConfigured(origin, clientID) {
		return nil, "", ""
	}
	flow = &CloudFlow{s, loginNonce(), origin + "/bot/callback"}
	state = loginNonce()
	u, err := url.Parse(authorizeURL(s.client, state, flow.verifier))
	if err != nil {
		return nil, "", ""
	}
	q := u.Query()
	q.Set("redirect_uri", flow.redirect)
	u.RawQuery = q.Encode()
	return flow, state, u.String()
}

func (f *CloudFlow) Accept(ctx context.Context, code string) error {
	s := f.session
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.exchange(ctx, url.Values{"grant_type": {"authorization_code"}, "code": {code}, "code_verifier": {f.verifier}, "redirect_uri": {f.redirect}})
	if err != nil {
		return err
	}
	_, err = s.verify(ctx, p)
	if err == nil && s.vault.Save(p) != nil {
		err = ErrStorage
	}
	if err != nil && s.revoke(ctx, p) != nil {
		return errors.Join(err, ErrRevoke)
	}
	return err
}
