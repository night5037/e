# RageGPT in Twitch chat

Use `?commands` for the public directory or `?help os` for one command. The original 256-command plan includes ideas outside Twitch. The current Twitch router registers 210 commands before aliases, including features that need API keys. The desktop simulator has a separate catalog. The Twitch directory omits retired polls and community commands.

## Try these in a test channel

| Message | Expected behavior |
| --- | --- |
| `?weather New York`, `?weather Miami FL` | Match the whole location, including common US state abbreviations. |
| `?nba`, `?nba Knicks`, `?nba NY 12-25-2026` | Use today's schedule unless a date is given. A team may have no game. |
| `?streaminfo`, `?title @ragegpt`, `?laststream` | Use the current channel unless another login is supplied. History depends on provider coverage. |
| `?anime jjk`, `?steamplayers CS2` | Resolve known abbreviations before searching. |
| `?gn`, then a regular message | Start sleeping, then report elapsed time with Awoken. |
| `?afk lunch`, then a message, then `?rafk` | Announce the return automatically, then resume the timer. |
| `?remindme check replay` | Remind yourself when you next chat. |
| `?reminder @alex check replay` | Wait until alex chats. The @ is optional. Use ?remindme for personal notes. |
| `?reminder @alex 5m check replay` | Send after five minutes. Use `?remindme 5m check replay` for yourself. |
| `?unset 3` | Cancel your pending reminder using the ID from the confirmation. |
| `?cookie`, `?giftcookie @alex` | Open a fortune or give away your daily cookie. Either starts a 24-hour wait. Gifts stack. Repeat ?cookie to see the remaining time once empty. |
| `?os`, `?linecount` | Show observed activity. The offline share uses only messages with known stream status. |
| `?mute`, `?resume` | Pause and resume notifications. |

Most commands have a three-second cooldown per viewer. Provider limits and Twitch send pacing still apply. Dates in chat use MM-DD-YYYY. Profiles are public by default. Use `?optout profile` to hide yours, `?optout all` to disable participation or `?optin all` to restore it. Use a command name without its prefix for individual choices.

## YRG and games

Try `?yrgtrivia` without a year for broader questions. Type an answer directly during a round. Longer answers allow up to two edits. Short answers use stricter matching to avoid awarding points for unrelated chat. Check that a correct answer closes the round and that another viewer cannot score it again. Try a second daily round for a bonus. Board links need the public website running.

When checking lore, compare the answer with the linked source. Check both broad searches and narrow terms. A topic with only one documented event may repeat. Keep exact anniversaries distinct from nearby dates. The local `?gpt` helper covers command help, archive searches, chat terms and calculations. It has no general-purpose AI service attached.

## Operator setup and limits

Set credentials privately on the bot service before startup. Never paste keys into chat.

- [Last.fm](https://www.last.fm/api/account/create) supplies `RAGEGPT_LASTFM_KEY`. Use `?linklastfm username`, wait for confirmation and try `?song`. This saves a public profile across restarts and does not verify ownership. Use `?unlinklastfm` to remove it. Desktop authorization is separate.
- [OMDb](https://www.omdbapi.com/apikey.aspx) supplies `RAGEGPT_OMDB_API_KEY` for movie, cast and director requests.

With persistent storage enabled, the bot checkpoints cookie balances, privacy choices and activity counters. A sudden shutdown can lose recent updates. Activity covers up to 366 recorded days. Prior chat history is not imported. Reminders, away timers and compact song URLs reset when the sender restarts.

## Repeatable checks

[Daily chat regression](../.github/workflows/chat-regression.yml) schedules four passes with Go's race detector at 11:37 UTC and checks public providers separately. It can also be run manually in GitHub Actions. It sends no Twitch messages. Inspect provider failures separately from routing failures. The regular build's optional provider checks may fail without failing the build.

Before a live rollout, run one sender in the test channel and use a second account for the examples above. Confirm the actual replies, cancellation, cooldowns and named recipients. Stop the test sender before starting another one.

## Fan submissions and follow-ups

Submit directly in Twitch chat with `?loresubmit YEAR what happened https://source`. To name a topic, use `?loresubmit YEAR topic | what happened | https://source`. Use a year from 2017 through the current year, at least 15 characters of story and a public HTTPS source on YouTube, Twitch, Reddit or X. The bot sends a confirmation without quoting your story. The original chat message is public.

Type `?loresubmit` or `?submitlore` alone for the form if you prefer to submit outside chat. [Submit lore](https://ragegpt-production.up.railway.app/#submit-lore) accepts a year, topic, story and public evidence link. The form does not ask for a Twitch account. Keep personal information out of stories. A server-side queue holds up to 500 suggestions in /data/lore-inbox.json on Railway. Submissions do not automatically enter chat, search, trivia or model training.

Only the configured website owner can open the review list under the form. Website sign-in requires RAGEGPT_SITE_CLIENT_ID, the corresponding Twitch callback and RAGEGPT_SITE_OWNER_ID for the review role. Bot credentials do not grant that role. Check the linked source, distinguish upload dates from event dates, then add any verified card to internal/yrg/community.go and run the archive tests before release. Remove reviewed suggestions from the queue.

Try `?loresearch Janix`, `?timeline Flight` or `?era 2019`. In chat, follow `?gpt who is Greg` with `?gpt tell me more` or `?gpt proof`. This uses the last few reviewed references in your session for up to ten minutes. Ordinary chat is not used to train a model.

## Last.fm charts in Twitch

- `?wk` ranks listeners for your current or most recently scrobbled song.
- `?wk Benji Blue Bills` ranks listeners for that artist across all songs.
- `?wk Benji Blue Bills / Aye Rage` and `?wk Aye Rage by Benji Blue Bills` select the same track.
- `?topartists` and `?topsongs` show up to 15 entries with lifetime play counts by default. `?toptracks` is another spelling for the song chart.

Who Knows always uses lifetime play counts. It shows up to 15 linked listeners with positive counts. Ties sort by login. Each Last.fm account appears at most once. Public profile selection does not prove ownership. Use `?optout wk` to leave rankings or `?unlinkfm` to disconnect. The live bot saves the Twitch ID, login, public Last.fm name and music service preference in lastfm-links.json on its private data volume. Ranking opt-outs stay in the privacy ledger. Unlinking, opting out of all commands or using `?forgetme` removes the saved link. No listening history or API keys are written to the link file.

Counts may be cached for 15 minutes. A partial result reports how many participating profiles returned verified counts. Repeat the command to check more profiles. Long titles or names may be shortened to keep all 15 places in a single reply.

### Music links

`?song` shows your current or latest track. For a current track the play number estimates the next play from Last.fm's recorded total plus one. A completed track uses its recorded count. Missing counts are omitted.

Last.fm does not identify the playback app in recent tracks. Use `?song spotify` or `?song apple` to save the preferred service across restarts, including `?wk`. Apple Music is the default. Catalog requests use public artist and title metadata. Direct Spotify matches require both `RAGEGPT_SPOTIFY_CLIENT_ID` and `RAGEGPT_SPOTIFY_CLIENT_SECRET` in the server environment. Unmatched results and YouTube use labeled searches.

Song rankings include song and artist links. Artist rankings include the artist link. Long replies can use a combined page to fit Twitch chat. Compact links expire at restart or after eviction from the last 8,192 destinations.

### Optional desktop AI for public questions

The cloud bot answers command help, calculations, chat terminology and matched YRG archive questions itself. When no local match exists, only explicit `?gpt` question text goes to the operator's connected desktop. No Twitch identity, chat history, tools or paid API key are supplied to the model. Use public text only. Generated answers can be incorrect. A small output filter blocks common links and mentions but cannot guarantee suitable answers.

1. Install Python 3.10+ and llama.cpp on Windows with `winget install llama.cpp` for llama.cpp. Reopen PowerShell.
2. Run `py scripts/rage_ai.py` from the repo. Press Enter the first time to generate a private random worker token. Keep it out of chat and screenshots.
3. Set that exact value in the ragegpt service on Railway as `RAGEGPT_AI_WORKER_TOKEN`. Save privately for the next launch. Only the operator should have this token because it authorizes replies.
4. After deployment press Enter. The worker downloads Qwen2.5 1.5B Instruct Q4_K_M via llama.cpp, starts a loopback-only server, runs a local self-test and connects over HTTPS. No inbound PC port is needed. Check `aiWorker` at /api/v1/status or try `?gpt Why is the sky blue?`.
5. Keep the PC awake and the worker running. Ctrl+C disconnects it. To revoke access, remove the Railway variable and deploy. The bot's other commands remain available. Questions expire after eight seconds. A slow or unavailable model may time out.

### Optional OpenAI replies

Cloud GPT is disabled by default. ChatGPT subscriptions do not cover API costs. The operator must review OpenAI's terms, obtain required permissions including parental consent for minors, and ensure appropriate privacy safeguards before enabling public chat use. Set a project-scoped `OPENAI_API_KEY` privately in Railway and set `RAGEGPT_OPENAI_ENABLED=true` only to authorize paid usage. Remove the switch to disable it.

Local matches still run first. For remaining public `?gpt` questions, cloud mode replaces the PC worker. The bot sends question text without Twitch identity or history, checks input and output with OpenAI moderation and requests GPT-5.4 Nano replies with storage disabled. Do not include personal information. The bot limits attempts to 100 per process per rolling day, resetting on restart. This is not a billing cap. The status page reports the free startup moderation check or the latest GPT request result. Moderation success does not establish generation access or available credits.
