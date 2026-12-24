# RageGPT

**A community Twitch bot for [YourRAGE Gaming](https://www.twitch.tv/yourragegaming), built around YRG offline chat.**

RageGPT is an independent fan project in the research and design phase. There is no installable release yet. The examples below describe the proposed first version.

| Twitch account | Channel | Prefix | Chat role |
| --- | --- | --- | --- |
| `RageGPT` | `yourragegaming` | `~` | Regular chatter |

## A first conversation

Someone steps away for dinner, accidentally sends a message, then wants their original away status back. The bot should handle all three steps without sending them to a dashboard.

```text
Viewer   ~afk dinner
RageGPT  Away status set. Your next message clears it.
Viewer   forgot one thing
RageGPT  Welcome back. Away for 3m.
Viewer   ~rafk
RageGPT  Restored your dinner status and the original start time.
```

## First 12 commands

| Task | Commands | Intended behavior |
| --- | --- | --- |
| Get help | `~commands`, `~ping` | Find commands and check whether the bot is responding. |
| Step away | `~afk`, `~gn`, `~rafk` | Set an optional public status or recover it after an accidental return. |
| Manage timers | `~remind`, `~reminders`, `~unset` | Create a personal timer, list pending IDs and cancel a timer you own. |
| Set boundaries | `~block`, `~unblock`, `~optout`, `~optin` | Control who can target you through RageGPT and which interactions you accept. |

Chat messages are public. A reminder such as `~remind 20m stretch` should return an ID. Use `~unset 42` to cancel reminder 42. Returning a list of reminders should reveal only your IDs and due times.

## YRG features on the roadmap

- **Community history** — Source-backed lore, a YRG dictionary, throwbacks and offline trivia.
- **Emotes and music** — Search 7TV, BetterTTV and FrankerFaceZ, then compare music tastes through opt-in Last.fm linking.
- **Stream history** — Show event dates and coverage gaps alongside results from Lurkology and Jaylen’s Twitch Events.
- **Community tools** — A searchable command directory, private settings, Chatterino-compatible image uploads and a dashboard.
- **Optional AI** — Answer direct requests, cite historical claims and stay quiet during ordinary conversation.

## Engineering plan

The proposed Go service will connect through Twitch EventSub WebSockets and the Twitch chat API. It should run independently of a desktop session, persist timers across restarts and keep core commands available when an optional provider fails.

Before sending a reply, the bot should check the channel identity, live state, user preferences and shared send budget. Offline-only features should pause if the stream state is unknown. Administrative settings belong behind authentication.

## Project milestones

- [x] Compare existing community bots and command conventions.
- [x] Test selected public API reads and document authentication gaps.
- [ ] Research YRG history, terminology and offline chat conventions.
- [ ] Specify commands, aliases, cooldowns and failure cases.
- [ ] Finalize hosting, storage and authentication.
- [ ] Test the first 12 commands in a controlled channel before a public rollout.

## Privacy and credentials

Keep credentials, OAuth tokens, upload deletion keys and raw chat logs out of the repository. Use the minimum Twitch permissions needed for chat. Provide opt-out and deletion controls before enabling personal analytics.

## References

[Hvdras](https://hvdras.dev/commands) is the primary reference for everyday command behavior. [PotatBotat](https://potat.app/help) informs emote tools and offline settings. See the [Twitch chat documentation](https://dev.twitch.tv/docs/chat/) for platform requirements.
