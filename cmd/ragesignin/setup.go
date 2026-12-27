// Command ragesignin is the Windows-only, browser-based Twitch setup utility.
package main

import (
	"html/template"
	"net/http"
	"regexp"
	"sync/atomic"

	"github.com/night5037/e/internal/twitchauth"
)

const botID = "1621990854"

var clientID = regexp.MustCompile("^[a-zA-Z0-9]{30}$")
var page = template.Must(template.New("setup").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>RageGPT · Twitch sign-in</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#0c0c10;color:#fafafa;font:16px/1.55 system-ui;display:grid;min-height:100vh;place-items:center;padding:20px}
main{width:min(100%,500px);background:#17171d;border:1px solid #303038;padding:clamp(20px,5vw,36px);border-radius:18px}
b{color:#ff5266;font-size:14px;letter-spacing:2px}h1{font-size:30px;line-height:1.2;letter-spacing:-1px}p,small{color:#c3c3cd}strong{color:white}
input,button{display:block;width:100%;font:inherit;padding:12px 14px;border-radius:9px;margin:8px 0 18px}
input{background:#0c0c10;border:1px solid #52525b;color:white}button{background:#d81533;border:0;color:white;font-weight:700;cursor:pointer}small{display:block}
</style>
<main><b>RAGEGPT / YRG</b>
{{if .Finished}}{{if .Error}}<h1>Sign-in incomplete</h1><p>{{.Error}}</p><p>Reopen the sign-in app to try again.</p>
{{else if .Refreshed}}<h1>Channel snapshot saved</h1><p>Try ~streaminfo, ~title or ~chatmode in the dashboard. Chat remains disconnected.</p>{{else}}<h1>RageGPT verified</h1><p>Login saved for this Windows account. Target channel <strong>yourragegaming</strong> verified.</p>
<p>Close this tab, reopen RageGPT-SignIn.exe and choose Open live chat controls.</p>{{end}}
{{else}}<h1>Connect RageGPT</h1>
<p>Use Twitch account <strong>RageGPT</strong> (1621990854). Twitch will open in a separate tab. Return here to see the result.</p>
<form method="post" action="/login" autocomplete="off"><label>Public Client ID<input name="client" required pattern="[A-Za-z0-9]{30}" maxlength="30" placeholder="From the Twitch Developer Console"></label>
<button>Continue to Twitch →</button>
<button name="refresh" value="yes">Refresh channel data</button>
<p>Already signed in? Enter the same public client ID and refresh to save a 15-minute snapshot of public YourRAGE data for the dashboard. This also tries to refresh channel emotes. Check ~twitchemotes for availability.</p></form>
<p><a style="color:#ff8090" href="/chat">Open live chat controls →</a> · Requires a saved login.</p>
<small>Never enter a client secret or token. Signing in alone does not post to chat.</small>{{end}}</main></html>`))

func setup(host string, login func(string) error, done chan struct{}, refresh ...func(string) error) http.Handler {
	var busy atomic.Bool
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.Host != host || r.URL.RawQuery != "" {
			http.Error(w, "Local requests only", 403)
			return
		}
		var result struct {
			Finished  bool
			Refreshed bool
			Error     string
		}
		switch {
		case r.Method == "GET" && r.URL.Path == "/":
		case r.Method == "POST" && r.URL.Path == "/login" && r.Header.Get("Origin") == "http://"+host:
			r.Body = http.MaxBytesReader(w, r.Body, 512)
			if r.ParseForm() != nil || len(r.PostForm["client"]) != 1 || !clientID.MatchString(r.PostForm.Get("client")) {
				http.Error(w, "Invalid Client ID. Go back and check the public ID.", 400)
				return
			}
			if !busy.CompareAndSwap(false, true) {
				http.Error(w, "Sign-in already started", 409)
				return
			}
			defer close(done)
			result.Finished = true
			action := login
			if r.PostForm.Get("refresh") == "yes" {
				if len(refresh) != 1 {
					http.Error(w, "Refresh unavailable", 400)
					return
				}
				action = refresh[0]
				result.Refreshed = true
			}
			if err := action(r.PostForm.Get("client")); err != nil {
				result.Error = twitchauth.PublicError(err)
			}
		default:
			http.NotFound(w, r)
			return
		}
		_ = page.Execute(w, result)
	})
}
