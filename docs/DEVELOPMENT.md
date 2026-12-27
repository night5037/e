# RageGPT developer setup

The offline preview uses the Go standard library and embedded browser assets. No Twitch credentials, database or hosting service are needed.

## Run locally

Install Go 1.27 or later and Git. Clone once, then work in the repository root.

```sh
git clone https://github.com/night5037/e.git
cd e
go run ./cmd/ragebot
```

The dashboard listens on `127.0.0.1:37989`. Launching twice reopens a matching preview on the same port. Use **Quit app** to stop the listener. For a terminal build, `-no-browser` prints the address and Ctrl+C stops the server. The isolated `-console` demo ignores saved switches and exits on `exit`.

## Local preferences

Switches save to `RageGPT/config.local.json` under the OS user configuration directory. On Windows, look under `%APPDATA%\RageGPT`. Closing the browser tab leaves the app running. Quit an older preview before opening a new build on the same port.

## Build and verify

Run `go vet ./...` and `go test ./...` from the repository root. For a Windows x64 GUI build, run the following on Windows.

```powershell
go build -trimpath -buildvcs=false -ldflags="-H=windowsgui" -o bin/RageGPT-v0.0.20.exe ./cmd/ragebot
```

CI also runs `go test -race ./...` on Linux with a C compiler and compiles a Linux Arm64 and Windows x64 binary. These checks do not publish releases.

## Project boundaries

| Path | Purpose |
| --- | --- |
| cmd/ragebot | Offline input and output, clean exit and errors |
| cmd/rageauth and internal/twitchauth | Browser consent, identity checks and encrypted token management |
| cmd/ragedb | Explicit migration command for PostgreSQL |
| internal/eventsub | Read-only chat intake, connection recovery and duplicate filtering |
| internal/storage | Embedded migrations, user IDs, reminders and delivery attempts |
| internal/app | Loopback HTTP server, embedded dashboard, lifecycle and feature switches |
| internal/config | Validated local settings and file replacement |
| internal/desktop | Platform-specific browser launch and startup errors |
| internal/preview | Simulated channel, personal timers, preferences and away statuses |
| internal/diagnostics | Bounded in-memory event history and safe HTTP errors |
| internal/policy | Permission checks, cooldowns and one shared reply queue |
| internal/command | Catalog, argument validation and routing |
| .github/workflows/ci.yml | Formatting, static analysis, race tests and compilation |
| PROJECT_OUTLINE.txt | Ordered roadmap and operating rules |

Store future secrets outside Git. Ignore rules help with local files but do not detect a token pasted into source. Review staged changes before each commit. Never put real user messages, OAuth codes or token values in fixtures or bug reports.

## PostgreSQL storage

Step 9 adds a Go storage package and a separate maintenance command. The dashboard still uses local preferences. It delivers reminders locally without opening PostgreSQL.

Use a dedicated PostgreSQL 16 database with a private schema and a migration role that can create tables there. Supply the connection URL through the environment. For local development with a configured password file and a disposable database named ragegpt_dev, run the following from the repository root.

```sh
export RAGEGPT_DATABASE_URL='postgres://localhost/ragegpt_dev?sslmode=disable'
go run ./cmd/ragedb migrate
```

Use the loopback example only on your own computer. Keep passwords out of command history and Git. Give the future runtime role only the data and sequence permissions it needs. Keep schema changes with the migration role.

Migrations run under a transaction-scoped advisory lock. Add contiguous SQL files under `internal/storage/migrations`, starting the next file with `002_`. Keep applied files unchanged. Changed filenames, checksums, gaps and newer versions stop migration. A failed transaction rolls back the batch. Back up existing data before upgrades.

### Integration tests

Use a separate disposable database with permission to create schemas. Each test creates and drops its own randomly named schema. Without the test URL, database integration tests skip. CI provides its own PostgreSQL service.

```sh
export RAGEGPT_TEST_DATABASE_URL='postgres://localhost/ragegpt_test?sslmode=disable'
go test -race -count=1 ./...
```

### Timer contract

- Pass verified Twitch user and broadcaster IDs as decimal strings. Never derive ownership from a chat handle. Internal user and reminder IDs stay stable across reconnects.
- `Create` commits the event key, owner, private note and first deadline together. The same event returns the original ID for the same owner and channel. A different owner or channel gets a conflict. No raw chat log is stored.
- `List` returns up to 20 pending IDs and UTC deadlines per page. Only the owner in the original channel can cancel. A cancellation can still win during a lease.
- `ClaimDue` takes one due row using the database clock and skips locked rows. A 30-second lease can be reclaimed before sending. Each claim increments the attempt number to invalidate stale workers.
- A future worker must check permissions, pause state and send capacity before `BeginSend`. Only a successful transition authorizes an attempt. Use a generic notice without the note. Call `Confirm` with a successful provider receipt.
- Call `Recover` at startup and periodically. After 60 seconds, unconfirmed sends become uncertain and require review. They are never automatically resent. Database transactions alone cannot guarantee exactly one external chat delivery.

Only personal one-shot timers are implemented here. Chat routing, an active scheduler, recurring timers, Twitch sends and production deployment remain separate work.

## Twitch authentication

Step 10 adds an opt-in developer command. It does not alter the offline Windows preview, join chat, send messages or start a permanent worker. Tests use synthetic credentials, a loopback callback and mock Twitch responses. A live sign-in still needs verification.

### One-time setup

1. Register a **public** Twitch client for the [PKCE authorization code flow](https://dev.twitch.tv/docs/authentication/getting-tokens-oauth/). Register exactly `http://localhost:37990/callback`. Run login on the computer with your browser. The local callback expires after three minutes.
2. Supply `RAGEGPT_CLIENT_ID` and `RAGEGPT_BOT_ID` in the process environment. The latter must be the independently verified numeric Twitch ID of **RageGPT**. The broadcaster ID 36926489 belongs to **yourragegaming** and is rejected as the bot ID. No owner or moderator access is granted.
3. Set `RAGEGPT_VAULT_KEY` from a private secret manager to standard padded Base64 of 32 cryptographically random bytes. Keep the same key across restarts. Keep it separate from the vault. Never paste credentials into chat, command arguments, test fixtures or Git. This flow uses no client secret or manually supplied access token.
4. Run `go run ./cmd/rageauth login`. Sign in as RageGPT on Twitch and approve only `user:read:chat` and `user:write:chat`. Check the command result after the browser callback. A callback alone does not establish identity.

### Operation

| Command | Behavior |
| --- | --- |
| `go run ./cmd/rageauth check` | Validate the saved pair once and verify the broadcaster through Helix. |
| `go run ./cmd/rageauth watch` | Validate at startup, then at least hourly while running. Stop with Ctrl+C. |
| `go run ./cmd/rageauth revoke` | Request access token revocation and remove the readable local pair even if Twitch is unreachable. |

Run one command at a time. Port 37991 on loopback guards against concurrent processes. Stop watch before signing in again or revoking. The command checks the app ID, login, numeric user ID and exact scope set. It verifies the target separately by login and ID. The encrypted pair lives under the user configuration directory in `RageGPT/twitch.vault` and is bound to the app and bot IDs.

On a 401, one caller rotates the pair and checks it again. If rotation succeeds but validation is temporarily unavailable, the newly encrypted credentials remain available for the next check. No work is authorized by a failed check. Watch exits on failure. Retry after an outage. If Twitch rejects the refresh grant, sign in again. For a lost key, unreadable file, unconfirmed revocation or complete removal of the app grant, disconnect it in [Twitch Connections](https://www.twitch.tv/settings/connections) before replacing local credentials.

[Twitch validation](https://dev.twitch.tv/docs/authentication/validate-tokens/) · [Token refresh](https://dev.twitch.tv/docs/authentication/refresh-tokens/) · [Revocation](https://dev.twitch.tv/docs/authentication/revoke-tokens/)

### Windows sign-in helper

Build on Windows with `go build -trimpath -buildvcs=false -ldflags="-H=windowsgui" -o RageGPT-SignIn.exe ./cmd/ragesignin`. Double-click the executable, paste the public Client ID into the loopback form and approve the request as RageGPT. Return to the first tab to check the result. The helper expects bot ID 1621990854 and broadcaster ID 36926489. It exits after a login attempt or ten minutes of inactivity outside live mode.

The Windows profile stores an encrypted token pair in `RageGPT/windows.vault` and a DPAPI-protected key in `RageGPT/windows.key` under the user configuration directory. This profile is separate from the environment-keyed developer CLI. Only the explicit live mode starts EventSub and the sender. See STEP_BY_STEP.txt section B2. To disconnect, remove the app grant in Twitch Connections and delete those two local files with the helper closed.

## EventSub receiver

Step 11 provides a receiver library. No executable starts it automatically. The Windows helper starts chat only after channel selection and confirmation. Live authorization, channel access and real reconnect behavior remain unverified.

Run the local simulation from the repository root. It uses loopback WebSockets and a simulated Helix API. No Twitch account, PostgreSQL instance or chat credentials are needed.

```sh
go test -v -count=1 ./internal/eventsub
```

The lifecycle test receives a command on the old connection during a transfer, then suppresses duplicates after both a transfer and an unexpected disconnect. It checks that a transfer preserves the subscription, a cold reconnect creates a new one, and revocation stops the listener. The silent connection test takes about ten seconds. Use `-short` to skip that wait.

### Runtime contract

- A future worker calls `eventsub.Listen` with a cancellable context, verified session, ignored numeric user IDs, buffered message channel and stats. The worker owns the channel. Close it only after the listener returns.
- A fresh connection checks the RageGPT and broadcaster identities before dialing. The receiver registers `channel.chat.message` v1 after welcome and verifies the Helix acknowledgement. Authorization failures, permanent subscription errors and revocations stop the receiver. A new session requires successful validation.
- The reader handles protocol pings through the WebSocket library and monitors Twitch's advertised keepalive deadline. A Twitch-requested handoff keeps the old socket open until the replacement welcome. Only secure reconnect URLs on the EventSub host are accepted.
- Unexpected losses count as gaps and trigger a fresh subscription with randomized exponential backoff capped at 32 seconds. Messages missed during a gap are unavailable. Never reconstruct commands from logs.
- Only initial `~` command candidates for the configured channel reach the queue. The filter excludes the bot, ignored IDs, shared-chat source fields, stale messages and mismatched subscriptions. It retains up to 8,192 pairs of delivery and chat IDs for 10 minutes and 30 seconds in memory across reconnects. At capacity it rejects new candidates until entries expire. Process restarts clear this cache.
- A full consumer queue drops the new candidate and increments the drop count. Counters contain no raw chat. The listener cannot send replies. Step 12 feeds simulated notifications into the shared command router.

[Twitch WebSocket lifecycle](https://dev.twitch.tv/docs/eventsub/handling-websocket-events/) · [Chat events](https://dev.twitch.tv/docs/eventsub/reference/chat/)

## Command routing

The [generated catalog](../internal/command/catalog.json) lists 256 commands and 52 aliases. The dashboard loads structured metadata from `/catalog` and runs 214 commands. The isolated console runs ping and help only. Category and status filters use the same registry as dispatch. Cooldowns in dashboard help describe policy values. The simulation allows repeated tests without waiting.

### Implementing a command

1. Move its record out of [planned.json](../internal/command/planned.json). Preserve its number, triggers, permissions, mode, syntax and cooldowns.
2. Define a Go type with `Spec` and `Execute` in the appropriate [category package](../internal/commands). See [BRB](../internal/commands/status/brb.go). Register it in [Active](../internal/commands/registry.go). Only registered handlers receive the Preview stage. Owner and live-only actions remain unavailable. Shared reminders, profiles and virtual cookies have separate opt-in handlers.
3. Keep persistence and privacy checks in the session. Test aliases, invalid inputs and side effects, then update COMMANDS.txt and the example fixture. Run `go generate ./internal/command` and `go test ./...`. CI checks for catalog drift.

### Status lifetime

Ordinary chat ends an absence. Use `~rafk` within 60 seconds to restore it before the original deadline. Explicit `~back` and opting out erase recovery data. Quiet mode suppresses automatic away replies and hides status from others. Both quiet mode and statuses live in memory. Blocks, opt-outs and timers use the existing channel file. The browser sends its IANA zone for `~awayuntil HH:MM`. Requests without a zone use UTC. A skipped local time is rejected.

| Local input | Interpretation |
| --- | --- |
| `~HeLp cancel` | Look up the syntax for `~unset`. |
| `~remindme 1h30m Bring  YRG Merch` | Resolve to `remind` with a duration and one free-text note. |
| `~cancel abc` | Reject the invalid ID and show `~unset <id>` locally. |
| `~movie "Blade Runner 2049" 2017` | Keep the title together and parse the year separately. |
| `~compare @Alex` | Resolve to `compat`. |
| `~rem 5m hello` | Ignore the reserved, unassigned trigger. |

The parser requires an initial tilde and folds ASCII command names only. It preserves emote case, apostrophes and internal spacing in free text. Double quotes group words at a word boundary. No shell expansion runs. Messages over 2,048 bytes, malformed UTF-8 and multiline inputs are ignored. Positive compound durations use lowercase s, m, h, d or w. The parser validates syntax. Provider checks remain with each handler.

The receiver and local tester share `command.Input`. Dispatch resolves aliases before invoking an explicitly registered canonical handler. The request carries the chat ID, delivery ID and sender ID separately from the arguments. Keep arguments out of logs. The local tester displays planned status or usage separately from bot output. It never turns a planned command into an action.

Run `go test ./internal/command ./internal/preview ./internal/eventsub` to check all catalog examples and aliases, invalid inputs and simulated WebSocket dispatch. When editing the catalog, update the corresponding [example](../internal/command/testdata/examples.txt) in the same order. The chat worker enforces the catalog access, mode and cooldown fields. Local preview replies remain independent of the worker.

## Chat policy and send queue

Step 13 runs against simulated chat. No executable starts a public sender. The local dashboard changes simulated preferences only.

### Integration contract

Use one `policy.Worker` for the bot account. Run it with the bounded EventSub input channel, an explicitly configured router and a sender that honors cancellation. The preview's direct `Dispatch` method is for synthetic input only. Run migration 002 with the existing migration tool before using the PostgreSQL preferences store.

Supply a concurrency-safe snapshot of the channel ID, active and pause settings, feature switch, confirmed single-channel routing, stream mode, slow mode, deletion state, and EventSub readiness and generation. The zero value denies dispatch. A new subscription increments the generation, invalidating earlier work. A planned WebSocket handoff preserves the generation. Live sources for these controls and a Twitch sender still need integration.

1. Resolve aliases and arguments. Reject missing identities, unknown commands, unregistered handlers, stale events, wrong channels and inactive features. Offline-only commands require confirmed offline state.
2. Use the verified sender ID for self access and a separately configured numeric ID for owner access. Resolve target logins through a trusted lookup. Keep the account that owns a block separate from the blocked peer. Handler code must use the verified IDs and enforce ownership of any stored record.
3. Check PostgreSQL preferences before the handler and again before delivery. Opt-in features require both parties to consent. A recipient can block the sender for one canonical command or all features. Unblocking preserves opt-outs. Self-service privacy controls remain available to undo a prior choice. Storage errors suppress the affected action.
4. Reserve global and per-user cooldowns together under the canonical name before invoking a handler. A rejected invocation consumes neither limit. At 16,384 active reservations, refuse new reservations until space expires. These cooldowns are in memory.
5. Use one queue of up to 32 pending replies. Discard overflow, empty or multiline text and replies over 450 Unicode characters. Discard work 15 seconds after the source event, on shutdown, or when a final eligibility check fails. Queue entries omit incoming argument lists.
6. Wait 30 seconds on worker startup. Allow at most 10 attempts per rolling 30 seconds, separated by at least two seconds or a longer channel slow-mode interval. Honor a later provider reset time. Count only confirmed success. An ambiguous result consumes a slot and is never automatically retried.

Run `go test -race ./internal/policy ./internal/eventsub` for simulated events and timing checks. Run the PostgreSQL integration tests above for consent, block direction, persistence and alias coverage. No live account is needed.

## Diagnostics and recovery

The v0.0.20 dashboard has a **Download diagnostics** link in the footer. It downloads a local text file with the version, UTC timestamps and the latest 128 operational events from this preview process. Download it before quitting. The history is held in memory and resets on exit. Separate sign-in and database utilities do not feed the dashboard. No automatic upload or background log file is created.

The recorder accepts only predefined codes. It has no field for tokens, chat messages, arguments, notes, user IDs, URLs, file paths, request headers, raw exceptions or stack traces. The transcript visible in the browser is separate. Review downloaded reports before sharing them.

| Symptom | Recovery |
| --- | --- |
| Settings cannot load | A temporary preview opens paused on an available loopback port. Quit, rename `config.local.json` in the user settings folder and reopen. Keep the original for recovery. No settings are written in temporary mode. |
| Switch cannot be saved | The last successful state stays active. Check free space and folder permissions. |
| Dashboard disconnected | The visible tab retries state reads. Check the switches after reconnecting. The browser never automatically resends a command or setting change. |
| Verification service unavailable | The authenticated client allows one jittered retry for transient GET failures within a three-second budget. It honors retry delays and pauses an endpoint for at least a minute after five consecutive transient failures. A rejected credential follows the authorization flow. Token requests and revocations are not replayed by the read retry logic. |
| Command or reply failed | The worker suppresses the affected reply. A failed or interrupted send consumes its pacing slot and is never automatically repeated. Check the outcome before manually trying again. |
| App fully stopped | Reopen the app. Process supervision is planned for Step 020. The failure handlers only cover recoverable errors and panics at specific request, worker and connection boundaries. |

Tests use fake time, synthetic credentials, local sockets and disposable PostgreSQL data. Run `go test -race ./...` with the integration test URL configured as above. No public chat sender is active.

## Step 15 — Local owner dashboard

The desktop preview trusts local users on the same computer. Keep it on loopback. There is no Twitch authorization check for dashboard access. The browser checks local state every five seconds while visible. Twitch remains offline by design. Tests count unpaused preview submissions, including syntax checks. Replies count nonempty handler responses. Both reset on process exit.

POST /emergency uses the existing local origin and header checks. The shutdown flag blocks pending settings changes and tests under the same mutex. The response header X-RageGPT-Pause reports saved, temporary (recovery mode) or failed. Shutdown proceeds in all three cases. Ordinary Quit preserves the existing pause setting.

## Step 16 — Controlled local channel

Select @you or @guest in the dashboard. Both are simulated, share the transcript and can be selected by anyone with local access. They do not represent authenticated Twitch users. The local tester bypasses live pacing to make repeated tests easy. Help displays the catalog cooldowns. The separate policy tests exercise pacing.

Use `afk`, `reminders` or `all` for preferences. Blocking @guest for afk suppresses notices to that profile. Incoming shared notices require separate consent through `~optin incoming`. Opting out removes pending interactions for that feature. Opting in keeps existing blocks. Away state is in memory.

The app stores reminder notes, opaque delivery IDs and preferences in plain text in `channel.local.json` beside the settings. Use only sample data. Temporary recovery sessions skip that file. If the file is unreadable, quit and move it aside before restarting. The app leaves the original untouched. Use a single app instance per configuration directory.

The visible dashboard polls every five seconds for the selected profile. Pausing defers notices. The app persists a due batch before returning it, keeps its ID across retries and removes it after the browser confirms display. The browser stores the latest receipt per profile at the local origin. Different browsers, ports or cleared site storage may repeat an unconfirmed delivery. This is a local test of restart and reconnect behavior. Live Twitch delivery and PostgreSQL integration with the sender remain unverified.

## Automated builds

Pull requests run the Go, PostgreSQL, Windows and Docker checks. Pushes to main and manual runs also package the two Windows GUI apps with their guides and SHA-256 checksums. A separate Windows runner downloads the exact artifact, verifies its checksums and tests the packaged dashboard using a temporary profile. Only use artifacts from successful runs.

For a public prerelease, update the Version constant in internal/app/app.go and the version references in the guides. Merge and verify main. Push a new tag in the form vMAJOR.MINOR.PATCH matching that version on the reviewed commit. The tag workflow repeats the tests and publishes the verified files as a prerelease. Only the publication job has write access. Existing releases are never overwritten. Manual runs do not publish. This process does not deploy the service or update installed copies.

## Service monitoring

The dashboard refreshes its own instance every five seconds while visible. The desktop application does not inspect Railway. Twitch chat reports Disabled because the preview has no live transport. This says nothing about whether the broadcaster is live. A browser disconnect clears stale readings.

The container accepts a numeric PORT from 1024 through 65535, defaulting to 37989. Railway checks GET /ready. Only that path and method accept the Railway healthcheck host. Readiness returns an empty 200 when the channel is loaded and a 503 while stopping or unavailable. A deliberate pause or a late timer does not trigger a restart. The desktop instance check still uses /health.

While running, the container checks once per minute and logs status at startup, on changes in counts or state, and hourly. Inspect the service logs for Service=, Twitch= and Paused=. Backup error means that the last snapshot check failed. Check available storage and volume permissions. Monitoring does not wake a sleeping service or send external alerts.

Scheduled counts future timers. Due includes all timers past their due time still awaiting pickup. Overdue is the subset delayed at least 60 seconds. Unconfirmed counts notices issued to a browser without a receipt. SlowReceipts counts those waiting at least 60 seconds after issue. Older batches without a timestamp are included only in Unconfirmed. Check whether the correct profile is selected in a visible tab and whether delivery is paused. Monitoring never claims or resends a notice. Logs and diagnostics contain aggregate counts, without notes, usernames or receipts.

## Step 26 — Reminder delivery

Calendar commands use the browser zone and default to UTC without a zone header. The scheduler saves absolute deadlines. A daily or weekly series starts tomorrow or next week at the same local time and runs 1–7 times. The first occurrence wins during a repeated hour. A nonexistent time rejects the whole schedule. Missed repeats collapse into one notice. Rescheduling moves the next occurrence only and cannot cross the following deadline. Canceling removes the remaining series.

`~pausealerts` holds delivery for the selected profile. Quiet mode affects away messages only. Snooze works once per ID in the latest delivered batch for ten minutes in memory. A new reminder gets its own ID. Only the recipient can manage incoming timers. Opting out of incoming notices or blocking a sender removes matching queued notices and unconfirmed retries. A next-chat notice becomes due on the recipient’s next ordinary message in the simulator. Commands do not count. Delivery requires that profile’s dashboard to be active.

## Phase 4 — Personal settings and community controls

The two simulated profiles share a dashboard. English and Spanish cover the test form and a subset of replies. Reminder lists use UTC by default and honor saved time zones. Independent opt-ins protect profiles, virtual gifts and incoming notices. Cookie counts have no cash value. Gifts require both participants to opt in, with a one-minute wait per giver. Gift summaries support 1d, 7d, 30d and all. The Cookie Giver badge requires a gift.

Desktop operator routes require the same local origin and preview header as the existing controls. Containers reject these routes. Local computer access is the trust boundary. Public use requires owner authentication and identity verification. Export downloads selected profile data. Deletion clears the active profile, its outgoing and incoming notices, preferences, shortcuts and associated social data. Other profiles retain their own blocks. Backups, exports, credentials and previously displayed copies are separate.

Built-in names and aliases take precedence over personal shortcuts, then custom replies. Reserve all 256 designs and 52 aliases. Allow up to 20 shortcuts per profile and 25 custom replies per desktop. Template substitution accepts only {user}, {channel} and {mode}. No evaluator or recursive invocation runs. Live and offline simulations keep distinct disabled groups. Privacy and preferences remain available. Chains accept two or three allowlisted read-only built-ins and up to 450 output characters.

### Twitch channel data

The Windows helper validates the existing grant and writes selected public fields from Helix users, channels, streams and chat settings to twitch-public.local.json in the application directory. Only the operator can initiate this refresh. No token or raw provider payload is included. The preview rejects snapshots older than 15 minutes or for another broadcaster. Missing stream results are inconclusive. The simulator mode is independent of snapshot data. Channel links require no credentials. No live Twitch grant is required by CI.

## Phase 5 — Channel aggregates

[Public API reference](https://lurkology.com/developers/docs/reference). The dashboard requests /stats, /streams and /chat for yourragegaming only after an explicit refresh. Submitted chat text and tokens are never included. The decoder ignores individual chatters. No raw chat history is requested. Snapshots stay in memory and expire after 15 minutes. A 2-minute per-window cache and 5-second global refresh interval limit traffic. Respect Retry-After. Three parallel requests each have a 3.5-second timeout and a 2 MiB response limit. Tests use synthetic payloads. An explicit [check-lurkology] main commit requests a public contract check and reports only which metrics decoded.

Day windows use UTC and include today. Missing daily observations are shown as partial coverage. Never add daily unique counts together. Completed broadcasts must start and finish inside the window. At most 100 recent streams are inspected. If earlier dates are missing, counts are lower bounds. The latest indexed minute can predate the selected period.

## Release checks

Use a successful build and record its commit, version and last known working commit. Windows archives include RELEASE.txt in SHA256SUMS. Install side by side and quit the old app first. See section E in STEP_BY_STEP.txt.

### Container updates

For v0.0.20 the rollback target is v0.0.9 at `2dd1fda499678286b4b5309f141c27a40827e6da`. Both read channel format 1. Multi-occurrence schedules, incoming consent and alert holds upgrade the file to format 2. Shortcuts, preferences and studio controls can use format 3. Legacy statistics used format 4. New profile, activity and suggestion writes require format 5. The v0.0.9 baseline refuses formats 2 through 5. Roll back only with a separate format 1 backup in that case. CI uses an isolated volume to upgrade, roll back and upgrade again. It confirms that the older build can read a timer created by the newer one. Update the pinned baseline and expected version for the next release.

On Compose, save the previous image and stop the old writer. Build the candidate with `docker compose build`. Run `docker compose run --rm --no-deps ragegpt check` for an initialized volume. The check reads the mount marker, settings and channel without starting a server. On failure keep the old build. For a new installation use normal startup. On success run `docker compose up -d --no-build` and verify /ready and the dashboard version.

On Railway pin the tested commit. Check deployment status, the release checkpoint log and /ready. If needed, pin the previous tested commit and verify readiness again. Rollback is operator initiated. Do not downgrade an incompatible schema or launch two writers. No automatic database reversal runs.

Before serving, v0.0.20 saves and validates the first loaded settings and channel state for that version in `/data/backups/before-v0.0.20`. Repeated starts validate and reuse that checkpoint. Failure blocks startup. This is a same-volume copy with the same privacy considerations as daily backups. Retain it for the rollback window and remove it manually once retired. It persists outside daily rotation. Reverting code normally keeps current data. Restore files only after preserving newer state and testing a separate copy as described in DOCKER.md.

### PostgreSQL

The offline service uses files. For a PostgreSQL release, set RAGEGPT_DATABASE_URL privately and run `go run ./cmd/ragedb check` from the candidate revision before switching. This read-only command compares migration history against embedded filenames, order and checksums. It exits nonzero for missing, pending, changed or newer records and connection failures. It does not inspect every database object. Stop on any failure. Review pending SQL and verify a separate database backup before explicitly migrating. Run check again after migration. A rollback candidate must also pass the exact history check. Otherwise keep the compatible binary and plan a forward repair.

### Local activity

Only profiles using `~optin stats` collect counts. They must also use `~optin leaderboard` to contribute to shared rankings and recaps. Daily UTC counters retain up to 366 days per active profile. The app stores no message text in these counters. Dates outside the rolling window are ignored and pruned on the next recorded action. Only ordinary messages form the denominator for offline share. An active day has at least one message. Streaks end today. Rank ties share a place. Command totals count canonical invocations producing replies, excluding privacy and statistics. No arguments are recorded. Counts are best effort if local storage fails. Simulated live state comes from Desktop controls. Use `~block @guest stats` to hide activity between profiles, or `~optout stats` to remove counts.

### Activity and snapshots in v0.0.20

Saving profile, suggestion or activity data uses channel format 5. Older profiles open with sharing disabled. Before switching back to an older app, keep a separate copy of the new files. Earlier versions reject this format even after opt-out. Restore a compatible backup into a separate directory before attempting a downgrade. Activity stores UTC counts for plain messages, offline messages and canonical commands. The offline percentage divides offline messages by all plain messages during the retained window. Counts are pruned on the next counted activity after 366 UTC days.

The optional public provider checks require RAGEGPT_CHECK_PROVIDERS=1. They refresh public endpoints without Twitch credentials. Cached provider results are process-local. The Windows sign-in app writes a separate Twitch emote snapshot with 15-minute freshness.
