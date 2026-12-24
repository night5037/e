// Package eventsub receives Twitch chat events. It has no chat send path.
package eventsub

import "errors"

const BotID = "1621990854"

var (
	ErrAuth      = errors.New("Twitch authorization failed")
	ErrSubscribe = errors.New("Twitch subscription temporarily unavailable")
	ErrRejected  = errors.New("Twitch rejected the subscription")
	ErrRevoked   = errors.New("Twitch revoked the subscription")
	errLost      = errors.New("EventSub connection lost")
)
