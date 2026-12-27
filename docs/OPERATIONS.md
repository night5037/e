# RageGPT operator guide

## Pick the right program

| Program | Purpose | How to stop |
| --- | --- | --- |
| Versioned Windows dashboard | Test 219 preview commands with two simulated profiles | Quit app or Emergency stop |
| RageGPT-SignIn.exe | Authorize the bot, refresh snapshots or explicitly start 195 live commands | Stop chat, then Quit helper |
| RageGPT-Images.exe | Local image and paste tools | Follow the image tool instructions in the ZIP |
| Railway container | Private simulator, public site and optional Twitch sender | Manage the specific service deployment in Railway |

The dashboard pause and emergency controls do not stop the separate live process.
No Windows login is copied to Railway. Never run two senders for one account.

## Install and test on Windows

1. Download the Windows x64 artifact from the successful GitHub Actions run on main. Extract it into a new directory. Retain the previous version.
2. On a first install, open the versioned dashboard and run -ping. The local response includes “Local preview only.” Before an upgrade, quit old programs and copy the whole %APPDATA%\RageGPT directory to a private backup location. Protect it like a password.
3. Follow sections B and B2 of STEP_BY_STEP.txt. Keep the bot signed into the helper and use a different account to send -ping to #ragegpt. A successful test is a threaded Pong! in Twitch chat and one additional confirmed send. Wait at least ten seconds before repeating -ping.
4. If the listener is already open, visit http://127.0.0.1:37991/chat. Stop it before changing accounts or channels. Keep the tab active during testing. If the browser suspends it for about 100 seconds, chat stops.
5. Only use another channel with permission. Record the test date, build version, channel and result. Leave out messages, private account data, authorization codes and tokens.

## Respond to failures

| Symptom | Action |
| --- | --- |
| Unexpected public replies | Select Stop chat immediately. If controls are unavailable, close RageGPT-SignIn.exe using Task Manager. Revoke the Twitch grant if account access is in doubt. |
| Authorization failed | Stop the helper. Check the public Client ID, bot login, callback port 37990 and saved Windows profile. Reauthorize the bot. Never send a vault or token to support. |
| Ready but no response | Check the selected channel, second account, command spelling, supported list and cooldown. Commands seen can include unsupported input. Wait for Ready after a reconnect. |
| Failed count increased | Check Twitch chat and channel restrictions. A lost acknowledgment can mean a message was delivered. The sender does not automatically repeat it. |
| Provider unavailable | Wait for the retry window, then refresh on demand. Unknown results must not be interpreted as zero. |
| Recovery or backup failure | Stop writes, preserve both files, check disk space and permissions. Validate a copy before restoring. Never overwrite the only known working backup. |

## Recover or roll back

- Desktop state consists of config.local.json and channel.local.json. Quit before restoring a matching pair. Keep the saved files from the failing version separately. An older version may reject a newer schema. Never edit a schema number to force compatibility.
- Keep windows.key and windows.vault private on the original Windows profile. Reauthorize on a different computer.
- On Railway, review [the Docker recovery procedure](DOCKER.md) before a rollback. Preserve the current volume and the previous deployment ID. Start one writer only. Verify /ready, the exact version, checkpoint validation, backup logs and Twitch=Disabled. No public domain is required.
- Restore into a separate test volume first. Compare pause state, scheduled timers and outstanding receipts. Check for old notes and permissions that a backup can reintroduce. Reapply deletion and consent decisions before resuming. Daily and weekly copies on the same volume cannot recover a lost volume.
- Website sessions, member spaces and private pictures are in memory. Restarts remove them. They are excluded from dashboard backups. Member erasure and picture deletion have separate controls.

For release checks see [the Phase 11 report](READINESS.md). For a public bug report, share only the version, reproducible sample inputs, expected result and observed status.
