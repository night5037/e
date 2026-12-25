# Phase 3 reliability checks

The Step 24 tests use loopback sockets, synthetic events and temporary files. They never start a Twitch sender, use real bot credentials or modify the hosted volume.

## Run on Linux

From the repository root with Go and Python 3 available, run

```sh
go test -race -count=5 -v -run 'TestReconnectSoak|TestReminderWeek' ./internal/eventsub ./internal/preview
mkdir -p bin
go build -trimpath -o bin/ragebot ./cmd/ragebot
python3 scripts/soak.py ./bin/ragebot --seconds 300
```

Use a positive duration in seconds. The full five-minute run is local. CI runs a shorter 15-second process check alongside the Go tests.

## What the tests cover

- **Process uptime.** Once per second the script checks readiness, sends a local ping and checks the cumulative test and reply counts. It uses a temporary configuration with a new loopback port so the test cannot stop a running desktop session.
- **Abrupt exits.** The script kills only its own test process, first after saving a paused timer and again before acknowledging its delivery. It verifies silence while paused, the same receipt and message on retry, and an empty queue after confirmation and a clean restart.
- **Connection recovery.** Each Go run exercises 100 WebSocket handoffs and 100 forced disconnects on one listener. It expects 301 unique events in order, 200 suppressed replays, 101 registrations, no queue drops and a clean stop on revocation. Retry delays are accelerated.
- **Reminder recovery.** The test advances a simulated clock through 168 hourly reminders. Each round alternates owners, reloads file data three times, checks overdue monitoring and prevents the other profile from collecting a notice. A lost response must retry with the same receipt. After confirmation the queue must remain empty.

## Hosted observation

Railway logs for the private v0.0.8 deployment contained 21 ready reports from December 24, 2026 at 19:48 UTC through December 25 at 15:58 UTC. One container start and a verified daily snapshot were recorded during that window. The Twitch transport remained disabled. Hourly samples can miss brief outages. These checks do not establish uninterrupted 24/7 uptime or verify recovery against live Twitch.
