# Phase 11 · v0.0.24 release candidate

The candidate is eligible for private simulator deployment after the candidate passes CI. Public Twitch production sign-off remains pending. The v1.0.0 target is reserved for a validated release.

## Current limits

The 195 Twitch routes include offline-only games and opt-in features. Tests use simulated accounts and provider fixtures. Data in these chat features is session-only. The directory contains 24 additional desktop commands and 37 unimplemented entries. The archive uses saved upload metadata and fan research. Source links were checked for format, not current playback.

## What was checked

| Step | Evidence |
| --- | --- |
| 111 | TestProductionRoutes checks all 256 canonical names and 52 aliases against the registry, including permission and mode. Only 195 commands and 32 aliases route to live handlers. TestEveryDashboardTrigger checks the local preview. |
| 112 | TestRefreshFailureMatrix exercises Lurkology timeouts, invalid responses, access denial, HTTP 429 with a dated retry window, outages and expired data. Other provider suites use their own fixtures. No production provider availability is implied. |
| 113 | The [PostgreSQL CI run](https://github.com/night5037/e/actions/runs/52102271022) exercised a failed migration batch, clean retry, changed replay input and duplicate receipt rejection. The deployed simulator uses JSON files. |
| 114 | Idle member profiles now expire without another page request. Fake-clock tests cover renewal, erasure and recreation. Operator backups can still contain deleted data. |
| 115 | BenchmarkPollingDirectories measures producing the active and complete command descriptions on each dashboard poll. Median across three 400 ms samples on Linux amd64 fell from 60.3 to 2.93 microseconds, 56,432 to 8,320 bytes and 592 to 2 allocations per pair. These are local CPU costs, not Twitch latency. |
| 116 | TestBusyChat uses 100 bursts of 100 fake events at one-second intervals on a virtual clock. One sample produced 40 unique mock replies with 84 queue or deadline drops, down from 6,410 drops before removing a redundant drop point. Other messages include unknown or restricted commands and cooldowns. The test asserts pacing and uniqueness, not exact scheduling counts. |
| 117 | Loopback WebSocket reconnects, stale generation rejection, damaged checkpoints and unsupported migrations were tested. A local 0.0.9 → 0.0.21 → 0.0.9 → 0.0.21 exercise preserved a paused format 1 profile and reminders. |
| 118 | TestIsolatedBackupRestore restores three snapshot types into fresh folders, checks scheduled and unacknowledged reminders, confirms delivery only once and verifies that original files remain intact. |
| 119 | TestWebsiteAccountBoundaries exercises two synthetic signed-in users. The owner cannot bypass member privacy. Local Chromium checks cover keyboard focus, command and archive filtering, and widths from 320 to 1440 pixels. |
| 120 | The five-minute baseline completed 300 cycles. The slowest cycle took 67 ms. Two forced exits preserved pause and outstanding delivery identity. No acknowledged delivery replayed. The updated script reports memory and latency percentiles. |
| 121 | [Operator guide](OPERATIONS.md) includes setup, stopping public replies, access revocation and recovery. |
| 122 | Repeat the tests below and inspect the candidate commit’s GitHub Actions results. The release gate includes race checks, a disposable PostgreSQL database, Docker persistence, Windows builds and a packaged dashboard launch. |
| 123 | Only deploy the verified revision to the existing private Railway service. Preserve the previous deployment, then verify the release checkpoint, service health and Twitch-disabled state. |

## Repeat locally

Run these from the repository root with Go 1.27 and the project dependencies available. Use a disposable database for RAGEGPT_TEST_DATABASE_URL if running database integration tests.

```sh
go vet ./...
go test -race -count=1 ./...
go test -bench=PollingDirectories -benchmem -count=3 ./internal/command
go test -race -v -run TestBusyChat ./internal/live
go build -o /tmp/ragegpt-preview ./cmd/ragebot
python3 scripts/soak.py /tmp/ragegpt-preview --seconds 300
```

## Outstanding before a public release

- The operator confirmed Twitch replies on Windows. Verify the new question mark prefix, reconnect and stop on Railway after authorization.
- The Windows helper requires an open control tab. Railway runs a separate sender after authorization. A five-minute run cannot establish 24/7 availability.
- 219 commands have preview handlers. The remaining 37 directory entries are planned or under access review. Simulator profiles cannot safely represent real Twitch viewers.
- Website sign-in requires a registered callback and a live account check. The public domain targets only the community listener. Member data and pictures are temporary. Same-volume backups cannot recover a lost volume.

## Historical private deployment record for v0.0.21

All five required [candidate CI jobs](https://github.com/night5037/e/actions/runs/52102802409) passed. The tag-only prerelease job was skipped. The candidate soak ran 300 cycles over 300.2 seconds. Median local cycle time was 3.73 ms, p95 was 20.63 ms and the slowest was 42 ms. Linux resident memory began at 13,928 KiB, peaked at 16,612 KiB and finished at 16,300 KiB. Both forced-exit recovery checks passed. The full loopback check produced one threaded Pong! for two copies of the same notification.

Railway reported SUCCESS on revision `95d027595144aa7046d2b1fc2350d05441045d29`. Startup logs confirmed Service=Ready, Twitch=Disabled, the schema 5 checkpoint and a verified before-v0.0.21 backup. No domain was added.

The previous private preview ran revision `a6e780edfe903d919f2650cac5d45a62a92f5284` (v0.0.19). Keep that source revision for rollback. Preserve the current volume before switching revisions. If the older build cannot read the current data, follow the [isolated restore procedure](DOCKER.md) using a separate copy of the matching backup. No actual production data was rolled back.
