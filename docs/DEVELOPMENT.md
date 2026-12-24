# RageGPT developer setup

This milestone is an offline smoke test. It reads synthetic input from standard input and writes a response to the same console. It uses only the Go standard library. No account, database, Docker, cloud server or Twitch key is needed.

## Run locally

Install Go 1.27 or later and Git. Clone once, then work in the repository root.

```sh
git clone https://github.com/night5037/e.git
cd e
go run ./cmd/ragebot
```

Enter each line individually. Use synthetic text only.

```text
~ping
~help
~help cancel
exit
```

Expect one pong, a list of the twelve proposed commands and the syntax for `~unset`. Ordinary text, unknown commands and inactive features produce no output. The preview does not schedule timers, store settings, contact Twitch or send chat messages. The eventual dashboard will replace this development console for routine operation.

## Build and verify

```sh
gofmt -l cmd internal
go vet ./...
go test ./...
go build -trimpath -o bin/ragebot ./cmd/ragebot
```

On Windows use `go build -trimpath -o bin/RageGPT-preview.exe ./cmd/ragebot` for a double-clickable console preview. Close it with `exit`. CI also runs `go test -race ./...` on Linux with a C compiler and compiles a Linux Arm64 and Windows x64 binary. These checks do not publish releases.

## Project boundaries

| Path | Purpose |
| --- | --- |
| cmd/ragebot | Offline input and output, clean exit and errors |
| internal/preview | Starter catalog and two read-only preview handlers |
| .github/workflows/ci.yml | Formatting, static analysis, race tests and compilation |
| PROJECT_OUTLINE.txt | Ordered roadmap and operating rules |

Store future secrets outside Git. Ignore rules help with local files but do not detect a token pasted into source. Review staged changes before each commit. Never put real user messages, OAuth codes or token values in fixtures or bug reports.

Step 8 will introduce application configuration and lifecycle management. Networking and real actions remain disabled until their own implementation and test steps.
