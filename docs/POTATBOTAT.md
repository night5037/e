# Step 37 · PotatBotat public Twitch emotes

Refresh Twitch emote ID `25` in the dashboard, then use the exact capitalization below. Chat lookups stay offline. The operator must refresh an ID again after 15 minutes or a restart.

| Command | Result for the recorded example |
| --- | --- |
| `~emote Kappa` | Active Twitch emote via Potat |
| `~emoteid Kappa` | Twitch ID 25 |
| `~emotelink Kappa` | [Official Twitch CDN image](https://static-cdn.jtvnw.net/emoticons/v2/25/default/dark/3.0) |

## Evidence and scope

The [public API documentation](https://potat.app/api/docs) lists the Twitch emote routes. The December 24, 2026 capture of [GET /twitch/emotes?id=25](https://api.potat.app/twitch/emotes?id=25) returned HTTP 200 with one active Kappa result. The offline test uses that response. A successful lookup confirms the cached provider status only. Availability in a particular channel or for an individual viewer is unknown.

The recorded search attempts with `query=Kappa`, `q=Kappa` and `name=Kappa` each returned HTTP 400 with “No search parameters provided”. Search support needs a verified query contract. The public [badges](https://api.potat.app/twitch/badges) and [colors](https://api.potat.app/twitch/colors) distributions provide no evidence of channel-specific counts. Channel sets, additional providers, and aggregate history remain separate work.

## Request limits and verification

Each manual cache miss sends one unauthenticated GET with a decimal ID or an `emotesv2_` ID with 32 hexadecimal digits. The client rejects redirects, bodies above 64 KiB, inactive or ambiguous results, mismatched IDs and unexpected CDN URLs. Codes must use 1–64 ASCII letters, digits or underscores. It keeps up to 32 code, ID and timestamp records in process memory. A miss or expired record means the cache cannot answer.

Requests time out after three seconds. The captured response advertised a limit of 25 and a retry interval of 160 seconds. The client spaces requests at least seven seconds apart and honors HTTP 429 Retry-After. Provider limits may change.

Run `go test -race ./internal/potat` offline. To explicitly check the public example over the network, run `RAGEGPT_CHECK_POTAT=1 go test -count=1 ./internal/potat -run '^TestPublicExample$'`. The recorded example alone cannot establish current service availability.
