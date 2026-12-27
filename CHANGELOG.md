# RageGPT release notes

## 0.0.24 · YRG archive and Twitch accounts

The archive now contains 287 entries. Try ?lore chairbounce, ?iceberg knees, ?pit Creed, ?vaulted on my soul and ?throwback 2019. The calendar marks nearby uploads when a day lacks two exact matches. The Twitch router has 195 commands plus 32 aliases. The desktop preview has 219 commands.

Twitch timers, aliases, opt-ins, profiles and stats are held in memory per channel. Restarting or redeploying clears them. Timers reply publicly to the original message and may fail if it is gone. No delivery guarantee.

## 0.0.23 · Public lookups and offline games

124 Twitch commands plus 20 aliases. Page through ?commands 1, ?commands 2 and later pages. External lookups need a reachable provider. Offline games use two seats. Poll creation and closure are broadcaster-only. Games and polls live in memory until restart.

## 0.0.22 · Dash commands and cloud sign-in

Use ?ping on Windows and Twitch. Existing saved shortcuts migrate automatically. Ten more commands bring the live list to 25. The community site shows live availability and a separate cloud authorization flow starts one sender for yourragegaming. See section B3 in STEP_BY_STEP.txt.

## 0.0.21 · Production readiness checks

Improved busy chat handling, reduced dashboard polling allocations, added idle profile expiry and honored dated Lurkology retry windows. See the [readiness report](docs/READINESS.md) and [operator guide](docs/OPERATIONS.md). Live Twitch testing is still pending.

## 0.0.20 · Windows Twitch chat

Open live chat controls in RageGPT-SignIn.exe after signing in. Test 15 live commands in the bot channel with a second account. EventSub handles reconnects and duplicate notifications. Helix replies are threaded and rate limited. The desktop simulator and Railway service remain disconnected from Twitch.

## 0.0.19 · Community website

- Search 214 preview commands, filter the YRG archive and copy exact emote spellings.
- Check ?botstatus and ?changelog. Toggle local assistant consent separately for each simulator profile.
- The public website has its own listener. Member features require a configured Twitch callback. Temporary content is cleared by a restart.
- Chat posting stays disabled. No website login grants access to the desktop or channel controls.

## 0.0.18 · Local assistant

Added 16 source-linked cards, YRG trivia, stream event recaps and opt-in local text tools.

## 0.0.17 · Community

Added milestones, profile controls and a review queue for community ideas.

## Support

Try the [step-by-step guide](STEP_BY_STEP.txt). For bugs, [open a GitHub issue](https://github.com/night5037/e/issues/new).
Include your version, operating system, sample steps, expected outcome and actual outcome. Issues are public.
Leave out account information, login links, private messages, user files and credentials.
