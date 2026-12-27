# Public community website

Run `go run ./cmd/ragesite` for the anonymous website at http://127.0.0.1:38090/.
The standalone process has no private routes. The Linux container starts a second
HTTP listener on 38090 on Railway or with RAGEGPT_SITE=1. Only map the public
domain to 38090. Keep PORT separate, including /ready and the simulator.
Never proxy requests to the desktop dashboard. Keep the deployment single-instance.

## API v1

GET returns JSON. No login or credentials are needed for these four read-only
routes. Unknown paths return 404. Unsupported methods return 405. Additional
fields may be added. A breaking schema change requires a new path version.

| Path | Response |
| --- | --- |
| /api/v1/commands | Array of preview specs with command, aliases, arguments, category, mode, access, purpose, example, stage, number, global_s and user_s. Times are seconds. Commands cannot be run over this API. |
| /api/v1/archive | Array of reviewed cards. Key, Tags, Text, URL, Question, Answer and Date are strings. An empty date is unknown. Year-only dates are approximate. |
| /api/v1/emotes | Items contain Name, Provider and URL. Sources reports snapshot availability. Checked is UTC RFC3339. Year 0001 indicates a pending check. Recheck after seven seconds. |
| /api/v1/status | Object with version, site and twitch. Online refers only to the website. |

The public data contains original descriptions and references to third-party
sources. Linked assets belong to their respective owners. No member data,
stored photos, tokens, command invocations or operator diagnostics are included.
The server refreshes the three external emote providers on demand at most once
in ten minutes. The first request may contain only archive spellings.

## Twitch and private data

Use the existing public Twitch application. Add the exact HTTPS website origin
followed by /auth/callback to its redirect URLs, retaining existing desktop URLs.
Set RAGEGPT_SITE_ORIGIN to that HTTPS origin without a trailing slash and
RAGEGPT_SITE_CLIENT_ID to the public client ID. Never configure a client secret.
Set RAGEGPT_SITE_OWNER_ID only to the verified numeric ID of the intended owner.
Leave it unset for viewer-only access. These roles never grant desktop access.
Test login, callback, role and logout after registration. Unconfigured sign-in
stays disabled. Reload the homepage after logging out in a different tab.

Sign-in uses PKCE and a 30-minute session. No Twitch chat permissions are
requested. Up to 512 temporary member spaces can hold bookmarks, personal
notes and manually chosen music preferences. Reminders display in the open
page. Profiles expire after 24 hours of inactivity since the last change.
Leaderboard totals count consenting collectors. Artist comparisons require
mutual consent. Pictures have separate deletion controls and expire after
15 minutes, 1 hour or 24 hours. They cannot be shared publicly. A restart
removes sessions and all temporary member content. Use only sample data.

## Browser checks

Start the standalone site. In a second terminal with Python Playwright and
Chromium installed, run `python scripts/check_site.py`. Set CHROMIUM if using
a custom executable. This checks the skip link, keyboard focus, filter results
and horizontal fit from 320 to 1440 pixels. It is a smoke test. Full assistive
technology testing and a live Twitch account test remain outstanding.
