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

Switches save to `RageGPT/config.local.json` under the OS user configuration directory. For a Windows x64 GUI build, run the following on Windows.

```powershell
go build -trimpath -buildvcs=false -ldflags="-H=windowsgui" -o bin/RageGPT-v0.0.2.exe ./cmd/ragebot
```

CI also runs `go test -race ./...` on Linux with a C compiler and compiles a Linux Arm64 and Windows x64 binary. These checks do not publish releases.

## Project boundaries

| Path | Purpose |
| --- | --- |
| cmd/ragebot | Offline input and output, clean exit and errors |
| internal/app | Loopback HTTP server, embedded dashboard, lifecycle and feature switches |
| internal/config | Validated local settings and file replacement |
| internal/desktop | Platform-specific browser launch and startup errors |
| internal/preview | Starter catalog and two read-only preview handlers |
| .github/workflows/ci.yml | Formatting, static analysis, race tests and compilation |
| PROJECT_OUTLINE.txt | Ordered roadmap and operating rules |

Store future secrets outside Git. Ignore rules help with local files but do not detect a token pasted into source. Review staged changes before each commit. Never put real user messages, OAuth codes or token values in fixtures or bug reports.

Step 9 adds database migrations, stable IDs and transactional timer storage. Twitch integration comes later.
