# RageGPT

**A community Twitch bot for [YourRAGE Gang](https://www.twitch.tv/yourragegaming), built around YRG offline chat.**

RageGPT is an independent fan project in early development. The v0.0.24 dashboard runs offline and supports 219 commands in a simulated two-person channel. The dashboard cannot post to Twitch. The Windows sign-in app can refresh Twitch channel and emote snapshots.

See the [operator guide](docs/OPERATIONS.md) for installation, stopping the Twitch sender and restoring backups.
Review the [Phase 11 results and release limitations](docs/READINESS.md) before enabling Twitch replies.

## Live Twitch chat on Windows

Use **RageGPT-SignIn.exe** to authorize RageGPT. Reopen it and choose **Open live chat controls**. Start in `#ragegpt`, wait for Ready and test `?ping` from a different Twitch account. Use **Stop chat** in the same tab to stop. See [sections B and B2](STEP_BY_STEP.txt) for setup and the [Twitch command guide](docs/CHAT_COMMANDS.md) for current behavior. For cloud chat, stop Windows chat first and follow [section B3](STEP_BY_STEP.txt). [Public website](https://ragegpt-production.up.railway.app)

## Community website

Run `go run ./cmd/ragesite` and open http://127.0.0.1:38090/. See the [website and sign-in guide](docs/WEBSITE.md) and [release notes](CHANGELOG.md).

## Local assistant and YRG archive

Try `?timeline flight`, `?lore facecam` or `?yrgtrivia 2018`. The 16 reviewed cards include evidence links. Use `?optin ai` before asking `@RageGPT what does YRG mean?` or running `?ask gyatt`. Use `?optout ai` to clear session topics. The [local assistant](docs/ASSISTANT.md) uses retrieval and text rules. No language model or paid API is connected.

## Download for Windows

Open [RageGPT builds](https://github.com/night5037/e/actions/workflows/ci.yml), select a successful run on `main` and download the Windows x64 artifact. Extract the ZIP and launch the versioned RageGPT executable. Sign-in is optional. Each bundle includes the dashboard, Sign In, Images, the command list, setup guide and SHA256SUMS. Existing desktop settings stay in your user profile.

Actions builds are retained for 30 days. A matching version tag triggers a [prerelease](https://github.com/night5037/e/releases) after the downloaded Windows executable passes a launch, ping and shutdown test. See [release instructions](docs/DEVELOPMENT.md#automated-builds).

## Run with Docker

Run `docker compose up -d --build` from this repository and open [the local dashboard](http://127.0.0.1:37989). Quit the desktop preview first. The container has its own persistent volume. [Docker guide and restart test](docs/DOCKER.md).

## Try the offline preview

Double-click the Windows build to open the dashboard in your default browser. From source, run `go run ./cmd/ragebot` with Go 1.27 or later. No credentials are needed.

Try `?ping` or `?help remind`. The directory opens with 219 implemented commands. Choose **Show all** or search all 256 commands and 52 aliases. Try `?remindme 10s stretch` and keep the dashboard visible. To test away messages, enter `?afk dinner` as @you, switch to @guest and type `@you`. Switch back and send a normal message to return. Use `?rafk` within 60 seconds to restore the status.

The local owner dashboard shows service readiness, uptime, session totals and reminder delays across both profiles. See [monitoring](docs/DEVELOPMENT.md#service-monitoring). Filter by **Implemented** or **Planned**. **Emergency stop** exits immediately and attempts to save a paused restart. **Quit app** keeps your existing settings. Use this dashboard on a trusted PC only. It has no account login.

Pause the preview or switch off individual handlers to test how the bot stays quiet. These settings survive restarts. Both simulated users share the transcript. Pending reminder text and preferences save in plain text in `channel.local.json` beside the settings file. Use sample data. Due notices appear for the selected profile while the dashboard is visible and unpaused. Recovery mode uses temporary data.

For troubleshooting, choose **Download diagnostics** at the bottom of the dashboard before quitting. The file contains timestamps and predefined operational messages. If settings cannot load, the preview starts paused with temporary switches. See [recovery instructions](docs/DEVELOPMENT.md#diagnostics-and-recovery).

Closing the tab leaves the app running locally. Launch it again to reopen the dashboard. Use **Quit app** to stop it.

[Original 256-command plan](COMMANDS.txt) · [Step-by-step guide](STEP_BY_STEP.txt) · [Developer setup](docs/DEVELOPMENT.md) · [Full project outline](PROJECT_OUTLINE.txt)

The [timer backend](docs/DEVELOPMENT.md#postgresql-storage) is tested separately. The offline preview still runs without PostgreSQL. Reminder commands are not live yet.

The conversation and command table below describe the planned first release.

| Twitch account | Channel | Prefix | Chat role |
| --- | --- | --- | --- |
| `RageGPT` | `yourragegaming` | `?` | Regular chatter |

## A first conversation

Someone steps away for dinner, accidentally sends a message, then wants their original away status back. The bot should handle all three steps without sending them to a dashboard.

```text
Viewer   ?afk dinner
RageGPT  Away status set. Your next message clears it.
Viewer   forgot one thing
RageGPT  Welcome back. Away for 3m.
Viewer   ?rafk
RageGPT  Restored your dinner status and the original start time.
```

## Dashboard commands

| Task | Commands | Intended behavior |
| --- | --- | --- |
| Get help | `?commands`, `?ping` | Find commands and check whether the bot is responding. |
| Step away | `?afk`, `?gn`, `?rafk` | Set an optional public status or recover it after an accidental return. |
| Take a break | `?brb`, `?awayuntil`, `?back` | Step away for 15 minutes, set a local return time or clear your status. |
| Check visibility | `?status`, `?quiet`, `?resume` | Check a shared status, suppress away mentions and hide your status temporarily, or end quiet mode. |
| Manage timers | `?remind`, `?reminders`, `?unset` | Create a personal timer, list pending IDs and cancel a timer you own. |
| Schedule | `?remindat`, `?repeatreminder`, `?nextreminder` | Set a local time, repeat daily or weekly, or check the next delivery. |
| Change alerts | `?snooze`, `?reschedule`, `?pausealerts`, `?unpausealerts` | Snooze a recent alert, move a pending one or hold deliveries. |
| Share with consent | `?reminduser`, `?nextchat` | After the recipient uses `?optin incoming`, send a timed or next-message reminder in the simulator. |
| Set boundaries | `?block`, `?unblock`, `?optout`, `?optin` | Control who can target you through RageGPT and which interactions you accept. |

Try `?brb lunch`, then switch to @guest and type `?status @you`. As @you, use `?quiet 10m` to hide the status or `?back` to clear it. Away and quiet state expire on restart. Personal reminders continue in quiet mode.

Chat messages are public. A reminder such as `?remind 20m stretch` should return an ID. Use `?unset 42` to cancel reminder 42. Returning a list of reminders should reveal only your IDs and due times.

### Lurkology channel totals

Select **Refresh Lurkology** in the dashboard for a public yourragegaming snapshot. Try `?peak 7d`, `?avgviewers 7d`, `?hourslive 7d`, `?streamcount 7d`, `?chatvolume 7d`, `?uniquechatters 7d` or `?chatactivity`. Choose a different period before refreshing to load it. The preview uses no Lurkology login or raw chat logs.

### Phase 4 tests

- Save your time zone with `?tz America/New_York` and use `?clockformat 12h` for reminder lists.
- Save a personal shortcut with `?alias pending reminders`. Try `?pending` or chain `?ping | ?channelid`.
- Use `?optin profile` for a private card. Only `?optin sharing` publishes it to unblocked profiles. Use `?optout sharing` to hide it and `?optout profile` to delete it. Enable `?optin cookies` separately on both test profiles. Try `?bio Here for offline chat`, `?profile @guest` or `?cookie @guest`.
- Open **Desktop controls** to export or erase the selected profile, add custom replies and simulate different live and offline groups. Any person with desktop access can operate the simulator.
- Use `?channel`, `?schedule` and `?vods` for links. Follow [the setup guide](STEP_BY_STEP.txt) to refresh public YourRAGE data before trying `?si`, `?viewers` or `?chatmode`. The snapshot expires after 15 minutes.

## YRG features on the roadmap

- **Community history** — Source-backed lore, a YRG dictionary, throwbacks and offline trivia.
- **Emotes and music** — Search 7TV, BetterTTV and FrankerFaceZ, then compare music tastes through opt-in Last.fm linking.
- **Stream history** — Show event dates and coverage gaps alongside results from Lurkology and Jaylen’s Twitch Events.
- **Community tools** — A searchable command directory, private settings, Chatterino-compatible image uploads and a dashboard.
- **Optional AI** — Answer direct requests, cite historical claims and stay quiet during ordinary conversation.

## Engineering plan

The Windows live chat helper connects through Twitch EventSub WebSockets and the Twitch chat API. It should run independently of a desktop session, persist timers across restarts and keep core commands available when an optional provider fails.

Before sending a reply, the bot should check the channel identity, live state, user preferences and shared send budget. Offline-only features should pause if the stream state is unknown. Administrative settings belong behind authentication.

## Project milestones

- [x] Compare existing community bots and command conventions.
- [x] Test selected public API reads and document authentication gaps.
- [x] Complete an initial review of YRG history and offline chat conventions.
- [x] Draft 256 commands with 52 aliases, cooldowns and failure cases.
- [x] Set up the Go module, offline checks and CI workflow.
- [x] Build the local dashboard with saved switches, startup and shutdown.
- [x] Add PostgreSQL migrations, stable Twitch identities and transactional personal timers.
- [x] Implement [Twitch sign-in and token management](docs/DEVELOPMENT.md#twitch-authentication) in a separate developer tool.
- [x] Test the [EventSub receiver](docs/DEVELOPMENT.md#eventsub-receiver) with simulated Twitch events, reconnects and replays.
- [x] Route [commands and aliases](docs/DEVELOPMENT.md#command-routing) through the shared parser.
- [x] Test [permissions, blocks, cooldowns and reply pacing](docs/DEVELOPMENT.md#chat-policy-and-send-queue) with simulated chat.
- [x] Add local diagnostics, temporary settings recovery and isolated failure handling.
- [x] Exercise all 12 starter commands in the simulated channel, including restart and reminder delivery.
- [x] Package the local test channel for Docker with a persistent data volume.
- [x] Automate Windows downloads and tag-based prereleases with GitHub Actions.
- [x] Schedule [container snapshots](docs/DOCKER.md#step-21--container-snapshots) of settings and test channel data on the existing volume.
- [x] Monitor service readiness, Twitch transport state and overdue reminders.
- [x] Verify [versioned updates and rollback](docs/DEVELOPMENT.md#release-checks) with saved state and migration checks.
- [x] Exercise [WebSocket reconnects, replay handling and reminder recovery](docs/RELIABILITY.md) in isolation.
- [x] Register [Go commands](internal/commands) and test the six Phase 4 status commands in the dashboard.
- [x] Schedule local, recurring and opt-in chat reminders in the two-profile simulator.
- [ ] Verify a live grant and activate chat in a controlled test channel.
- [x] Deploy the private offline test channel on Railway and limit failure retries to three.
- [ ] Finalize hosting and production storage.
- [ ] Test the first 12 commands in a controlled channel before a public rollout.

## Privacy and credentials

Keep credentials, OAuth tokens, upload deletion keys and raw chat logs out of the repository. Use the minimum Twitch permissions needed for chat. Provide opt-out and deletion controls before enabling personal analytics.

## References

[Hvdras](https://hvdras.dev/commands) is the primary reference for everyday command behavior. [PotatBotat](https://potat.app/help) informs emote tools and offline settings. See the [Twitch chat documentation](https://dev.twitch.tv/docs/chat/) for platform requirements.

## Exploring emotes and history

Open **Public data sources** and refresh the providers you want. Try `?ecount`, `?emotesearch Rage`, `?emoteconflicts` and `?globalemotes bttv`. Counts use distinct case-sensitive channel codes and flag missing sources. Only 7TV changes observed between fresh snapshots are available. Lurkology usage totals are by code, so a code shared by several providers cannot be attributed to one of them.

Use **Show history** to inspect stream starts by local month, recent records, and gaps in the public index. Simulator statistics are separate. Use `?optin stats` to record private counts. Use `?optin leaderboard` to share them in rankings and recaps, `?optout leaderboard` to leave, and `?optout stats` to delete them. See [the step-by-step guide](STEP_BY_STEP.txt) for examples.

## Local image service

Open `RageGPT-Images.exe` from the extracted Windows package or run `go run ./cmd/rageimages` separately from the dashboard. This starts a loopback-only service on port 37991 and prints a temporary upload token. Keep the token private. Restarting revokes upload access for the previous token. Use the new token after each restart.

Send one multipart field named `file` to `http://127.0.0.1:37991/upload` with the header `Authorization: Bearer YOUR_TOKEN`. PNG, JPEG and GIF inputs are limited to 5 MiB, 12 megapixels and 8192 pixels per side. Still images default to PNG and GIFs retain animation. The optional X-Image-Max-Side header downsizes proportionally. X-Image-Format accepts png, jpeg or gif. Converting animation to a still selects the first frame. Files persist in the user configuration directory under RageGPT-Images. The response includes a local `url` and a separate private `delete_url` for HTTP DELETE. Anyone with the local image link and access to your computer can read it. New images expire after seven days. Expired files are hidden on read and removed on startup, hourly or during storage checks. Older files keep their existing links and remain until manually deleted. All images share a 500-item, 256 MiB limit. GET /storage with the session bearer token reports local usage. Keep local links out of Twitch chat.

See [Chatterino setup](docs/images/CHATTERINO.md) for local multipart uploads. Opening a deletion URL asks for confirmation.

[ShareX setup](docs/images/SHAREX.md) uses the included [local uploader template](docs/images/RageGPT.sxcu). Replace the placeholder only in your local ShareX settings.

### Local review API

The session permits 20 authenticated upload attempts and 10 reports per rolling minute. Submit a report with `POST /report/{id}`, header `X-RageGPT-Report: 1` and a JSON string of `"privacy"`, `"abuse"` or `"other"`. Use the session bearer token for `GET /review` to list reported IDs and reasons, `POST /review/{id}` to dismiss a report or `DELETE /review/{id}` to remove the reported image. The queue stays in memory for this session. This local tool has no public moderation service.

### Temporary text

Open [Local paste](http://127.0.0.1:37991/paste) while Images is running. Use a session token to create or delete plain text. Each paste holds up to 32 KiB and expires after 10 minutes, one hour or one day. The server keeps at most 100 pastes in memory. Stopping it clears all pastes. A local reader with a link can see the text without a token.

## Last.fm desktop preview

Set the process environment variables `RAGEGPT_LASTFM_KEY` and `RAGEGPT_LASTFM_SECRET` from your own [Last.fm API application](https://www.last.fm/api/account/create) before opening the dashboard. Keep them out of chat, source control and shared screenshots. The [desktop authorization flow](https://www.last.fm/api/desktopauth) opens Last.fm for approval. Return to the same selected test profile and confirm within ten minutes. The app discards the session key and keeps only a temporary account association. This desktop simulator shares a screen and has no separate user login. Use it on a trusted device.

Run `?unlinkfm` to delete the local association and cached data. You can also disconnect the application in your Last.fm settings. No audio is requested.

### Public scoreboard and weather

Under **Public data sources**, refresh an NBA calendar day for an ESPN schedule or score snapshot. Dates follow US Eastern time. Only the scoreboard command is enabled. Team profiles and player queries remain planned.

Use a city and region like `Miami FL` to request a forecast. City names go to [Open-Meteo](https://open-meteo.com/) using location data from [GeoNames](https://www.geonames.org/). The noncommercial preview formats weather data in Fahrenheit. Precipitation probabilities include snow. Time zone calculations use local time zone rules and do not require an API.

### Media metadata

Use AniList for anime and manga titles and Steam or PokéAPI for game information. Use [TVMaze](https://www.tvmaze.com/api) for series, episodes and scheduled air dates. TVMaze data is provided under [CC BY-SA](https://creativecommons.org/licenses/by-sa/4.0/). Movie lookups require an [OMDb API key](https://www.omdbapi.com/) in the local environment variable `RAGEGPT_OMDB_API_KEY`. Do not type API keys in the public lookup forms.

### Words and translation

Refresh one English word for [Free Dictionary API](https://dictionaryapi.dev/) lookups. For optional local translation, start [LibreTranslate](https://docs.libretranslate.com/guides/api_usage/) on your computer at `127.0.0.1:5000` and set `RAGEGPT_LOCAL_TRANSLATE=1` before starting the desktop app. Under **Local translation**, submit a target language code and short public phrase, for example `es Hello`. Run `?tr es Hello` to retrieve that exact cached translation within five minutes. The provider is not bundled. Chat commands never trigger a translation request.

### Games and polls

Choose **Offline** in the desktop controls. Use `?trivia science` to open a five-minute round or `?daily` for a question that changes at midnight UTC. Both profiles join the daily round separately. A correct answer or two skip votes reveal the source. Try `?ttt` and switch to the other profile to join with `?play`. The game board, scores and daily completion are session-local.

Only the simulated desktop operator `@you` can start and close polls. Try `?poll "Next meetup?" Friday Saturday`, then `?vote 1`. Each profile has one replaceable vote. Results are aggregate totals, visible with `?pollresults` after five minutes or early closure. This is independent of Twitch moderation privileges.

## Community preview

Open **Community** from the desktop dashboard. Both simulated profiles share the same screen, transcript and device. The visibility controls apply to command responses and reports. They do not provide separate logins.

- **Cards** — Create one with `?optin profile`. Load your card, customize the banner, accent, bio and favorite emote code, then save. Use `?optin sharing` to share or `?optout sharing` to hide your card.
- **Achievements** — Try `?milestones`, `?progress Regular`, `?achievements` and `?titlebadge First Word`. Titles depend on retained counts. Optional milestone alerts appear in the shared simulator transcript.
- **Activity** — Use `?optin stats` for private counts. `?optin leaderboard` includes retained totals in rankings and recaps. `?optout leaderboard` removes them while keeping private stats. Monthly reports and `?wrapped` cover at most 366 UTC days of local activity.
- **Ideas** — Use `?suggest Add a meetup` offline. The desktop operator can approve or reject by number. Both profiles can add or remove one vote per approved idea. `?board` shows the latest approval. Deleting a profile through desktop controls removes its ideas and votes.

Saving profile, activity or suggestion data uses channel format 5. Back up existing data before upgrading. Older builds cannot read format 5. No new Twitch permissions are needed.
