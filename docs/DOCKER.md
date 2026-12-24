# RageGPT in Docker

This runs the two-profile test channel on a trusted computer with Docker Compose. All 12 starter commands are available. No Twitch grants, PostgreSQL server or hosting subscription are required. The container has no Twitch sender. Keep the dashboard private because there is no account login.

## Start

Quit any desktop preview using port 37989. From the repository root, run

```sh
docker compose up -d --build
```

Open [the dashboard](http://127.0.0.1:37989) on the same computer. Use that exact numeric address. Compose publishes only on host loopback. Keep the default network dedicated to this service. Do not use host networking, add a public port, or share the network with untrusted containers.

## Check persistence

1. Type `~remind 1h sample` as @you. Note the assigned ID.
2. Choose **Pause preview** and run `docker compose up -d --force-recreate`.
3. Refresh the dashboard. Check that it is paused. Resume it and run `~reminders`. The original ID should appear.
4. Cancel your sample with `~unset 1`, replacing 1 with that ID.

The named volume `channel` holds settings and test data in `/data`. It is separate from Windows app data. Pending reminders and their notes, delivery receipts, preferences and blocks persist in plain text. Away state, session counts and diagnostics reset. A visible, unpaused dashboard must select the relevant profile to display a due reminder.

## Stop and reopen

Run `docker compose down` to remove the container and keep its volume. Reuse the same Compose project name and directory when starting it again. Avoid `down -v` because it deletes the volume. **Quit app** and **Emergency stop** exit the service. Run `docker compose up -d` to reopen it.

Check `docker compose ps -a` and `docker compose logs ragegpt` for startup errors. Use a single container per volume. The process runs as UID and GID 10001 with a read-only root filesystem and needs write access to the volume. If loading fails, preserve the original volume before repairing files. Do not replace it with an empty volume as a recovery step.

## Step 20 — Crash recovery

Compose uses `on-failure:3`. The private Railway test service uses the matching On Failure policy with three retries. This allows four starts including the first attempt. Normal Quit and Emergency stop return success so they stay stopped. Emergency stop also tries to save a paused restart. The desktop executable has no external supervisor.

After repeated failures, inspect logs for volume access, writer lock and configuration errors. Keep the original data volume. Correct the cause before starting the service again. Check the pause state and pending reminders after recovery. A restart policy cannot prevent idle sleep, replace backups or guarantee uninterrupted service.

The Docker CI job verifies both clean exit paths and uses a read-only test mount to trigger startup failures. It checks the exit code and retry count before restoring write access and confirming that the pause setting and pending reminder survived.
