package aiworker

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"
	"unicode"
)

// Keep only fixed diagnostic labels. Provider error messages can quote credentials.
var lastCheck atomic.Value

func AccessStatus() string {
	s, _ := lastCheck.Load().(string)
	if s == "" {
		return "Unchecked"
	}
	return s
}

func apiKey() string {
	key := strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
	for range 3 {
		before := key
		key = strings.TrimSpace(strings.TrimPrefix(key, "OPENAI_API_KEY="))
		if len(key) > 1 && (key[0] == '"' || key[0] == 39 || key[0] == '`') && key[len(key)-1] == key[0] {
			key = strings.TrimSpace(key[1 : len(key)-1])
		}
		if len(key) > 7 && strings.EqualFold(key[:7], "Bearer ") {
			key = strings.TrimSpace(key[7:])
		}
		if key == before {
			break
		}
	}
	return key
}

func malformed(key string) bool {
	return key == "" || strings.Contains(key, "...") || strings.ContainsAny(key, "*•…") || strings.IndexFunc(key, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) || r > 126 }) >= 0
}

// Called only at server startup. Never request generation or consume chat allowance.
func CheckAccess(parent context.Context) {
	if CloudStatus() != "Configured" {
		return
	}
	if malformed(apiKey()) {
		lastCheck.Store("Incomplete or malformed key")
		return
	}
	ctx, cancel := context.WithTimeout(parent, 8*time.Second)
	defer cancel()
	lastCheck.Store("Checking moderation")
	if openAI.moderate(ctx, "Hello, world.") == "" {
		lastCheck.Store("Moderation passed")
	}
}

func classify(path string, res *http.Response) (string, string) {
	var body struct {
		Error struct{ Code, Type, Message string }
	}
	_ = json.NewDecoder(io.LimitReader(res.Body, 16384)).Decode(&body)
	e := body.Error
	msg := strings.ToLower(e.Message)
	switch {
	case e.Code == "invalid_api_key" || strings.Contains(msg, "incorrect api key"):
		return "Key rejected", "OpenAI rejected the bot’s API key."
	case e.Code == "ip_not_authorized" || strings.Contains(msg, "ip allowlist"):
		return "IP not authorized", "OpenAI blocked the server’s network."
	case e.Code == "unsupported_country_region_territory":
		return "Region unavailable", "OpenAI is unavailable in the server region."
	case e.Code == "insufficient_quota" || e.Type == "insufficient_quota":
		return "Insufficient quota", "GPT has no available API quota."
	case e.Code == "model_not_found":
		return "Model unavailable", "GPT model unavailable for this project."
	case e.Code == "insufficient_permissions" || strings.Contains(msg, "missing scopes") || strings.Contains(msg, "insufficient permissions"):
		return "Missing permission", "OpenAI denied access to " + path + "."
	case res.StatusCode == 401:
		return "Authentication failed", "OpenAI authentication failed for " + path + "."
	case res.StatusCode == 403:
		return "Access denied", "OpenAI denied access to " + path + "."
	case res.StatusCode == 429:
		return "Rate or quota limit", "GPT reached a rate or quota limit. Try later."
	default:
		return "Request failed", unavailable
	}
}
