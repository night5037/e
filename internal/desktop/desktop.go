// Package desktop opens the local RageGPT dashboard and reports startup errors.
package desktop

import (
	"errors"
	"strconv"
	"strings"
)

// Open accepts only a canonical, numeric IPv4 loopback URL for the dashboard.
func Open(url string) error {
	if !validURL(url) {
		return errors.New("invalid local dashboard address")
	}
	return openBrowser(url)
}

func validURL(url string) bool {
	port, ok := strings.CutPrefix(url, "http://127.0.0.1:")
	if !ok {
		return false
	}
	port, ok = strings.CutSuffix(port, "/")
	if !ok || len(port) == 0 || len(port) > 5 || port[0] == '0' {
		return false
	}
	n, err := strconv.ParseUint(port, 10, 16)
	return err == nil && n > 0 && strconv.FormatUint(n, 10) == port
}

// OpenConsent is separate from the dashboard's loopback-only opener.
func OpenConsent(target string) error {
	if !strings.HasPrefix(target, "https://id.twitch.tv/oauth2/authorize?") || strings.ContainsAny(target, "\r\n\x00") {
		return errors.New("invalid Twitch consent URL")
	}
	return openBrowser(target)
}
