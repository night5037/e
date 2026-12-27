# RageGPT in Docker

This runs the two-profile test channel on a trusted computer with Docker Compose. The directory includes 219 preview commands. Refresh Lurkology uses outbound HTTPS on demand. The Windows snapshot refresh and desktop operator controls are unavailable in containers. No Twitch grants, PostgreSQL server or hosting subscription are required. The default Compose configuration keeps Twitch off. Keep the dashboard private because there is no account login.

## Start

Quit any desktop preview using port 37989. From the repository root, run

```sh
docker compose up -d --build
```

Open [the dashboard](http://127.0.0.1:37989) on the same computer. Use that exact numeric address. Compose publishes only on host loopback. Keep the default network dedicated to this service. Do not use host networking, add a public port, or share the network with untrusted containers.

## Check persistence

1. Type `?remind 1h sample` as @you. Note the assigned ID.
2. Choose **Pause preview** and run `docker compose up -d --force-recreate`.
3. Refresh the dashboard. Check that it is paused. Resume it and run `?reminders`. The original ID should appear.
4. Cancel your sample with `?unset 1`, replacing 1 with that ID.

The named volume `channel` holds settings and test data in `/data`. It is separate from Windows app data. Pending reminders and their notes, delivery receipts, preferences and blocks persist in plain text. Away state, session counts and diagnostics reset. A visible, unpaused dashboard must select the relevant profile to display a due reminder.

## Stop and reopen

Run `docker compose down` to remove the container and keep its volume. Reuse the same Compose project name and directory when starting it again. Avoid `down -v` because it deletes the volume. **Quit app** and **Emergency stop** exit the service. Run `docker compose up -d` to reopen it.

Check `docker compose ps ?a` and `docker compose logs ragegpt` for startup errors. Use a single container per volume. The process runs as UID and GID 10001 with a read-only root filesystem and needs write access to the volume. If loading fails, preserve the original volume before repairing files. Do not replace it with an empty volume as a recovery step.

## Step 20 — Crash recovery

Compose uses `on-failure:3`. The private Railway test service uses the matching On Failure policy with three retries. This allows four starts including the first attempt. Normal Quit and Emergency stop return success so they stay stopped. Emergency stop also tries to save a paused restart. The desktop executable has no external supervisor.

After repeated failures, inspect logs for volume access, writer lock and configuration errors. Keep the original data volume. Correct the cause before starting the service again. Check the pause state and pending reminders after recovery. A restart policy cannot prevent idle sleep, replace backups or guarantee uninterrupted service.

The Docker CI job verifies both clean exit paths and uses a read-only test mount to trigger startup failures. It checks the exit code and retry count before restoring write access and confirming that the pause setting and pending reminder survived.

## Step 21 — Container snapshots

Railway's managed backup operation rejected this workspace's plan. The container saves snapshots under `/data/backups` on the **same volume**. These copies can recover application state after an accidental change. Volume deletion, a storage failure or loss of the Railway account can also destroy all copies. Keep a separate protected copy before replacing or deleting storage.

The server checks at startup and every hour while running. The first check in each UTC day and Monday-based UTC week writes a snapshot. A restart preserves the first copy for that period. Sleeping or stopped containers can miss periods. The next check covers the current period only. Retention covers today and the preceding six dates, plus the current week and the previous three weeks. Cleanup runs only after the current copy for that schedule passes validation. Failed snapshots log a warning and retry at the next check.

Each directory contains `config.local.json` and `channel.local.json`. Both are saved from the same locked state, reopened for validation and published together. Treat these files as private. Reminder notes, settings, preferences and pending delivery receipts are stored in plain text. Deleted notes can remain in snapshots until expiry. No Twitch tokens, chat transcript, in-memory away state or Windows app files are copied. This service uses JSON files. A future production PostgreSQL deployment will need a separate database backup policy.

### Recovery

1. Stop the service. Preserve the current files and backups before making changes.
2. Copy both files from one verified `daily-YYYY-MM-DD` or `weekly-YYYY-MM-DD` directory to a separate empty test volume. Leave the snapshot itself untouched. Set `paused` to true in the copied settings.
3. Start an isolated test container with the copy mounted at `/data`. Check the settings and pending reminders. Old timers and delivery receipts may cause repeat notices after resuming. Keep the original service stopped during replacement.
4. If the copy is correct, restore the paired files to the stopped service with the original file ownership and permissions. Restart paused, confirm the state and resume when ready. Roll back using the preserved pair if validation fails.

Run `go test ./internal/app -run Snapshot` for the isolated recovery, retention and invalid-snapshot checks.
