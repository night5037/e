"""Run a sustained local preview check, then interrupt and recover a test timer."""
import argparse
import json
import os
from pathlib import Path
import statistics
import subprocess
import tempfile
import time
import urllib.request

parser = argparse.ArgumentParser()
parser.add_argument("binary", type=Path)
parser.add_argument("--seconds", type=int, default=300)
args = parser.parse_args()
if args.seconds < 1 or os.name != "posix":
    parser.error("Use Linux with a duration of at least 1 second")
client = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def require(ok, label):
    if not ok:
        raise RuntimeError(label)


def start():
    global proc, base
    proc = subprocess.Popen([str(args.binary.resolve()), "-no-browser"],
                            env=dict(os.environ, XDG_CONFIG_HOME=root),
                            stdout=subprocess.PIPE, text=True)
    base = proc.stdout.readline().strip()
    require(base.startswith("http://127.0.0.1:") and base.endswith("/"), "startup failed")
    call("ready")


def call(path, data=None, receipt=""):
    headers = {"Origin": base[:-1], "X-RageGPT": "preview",
               "X-RageGPT-User": "you", "X-RageGPT-Receipt": receipt}
    req = urllib.request.Request(base + path, None if data is None else data.encode(), headers)
    with client.open(req, timeout=4) as response:
        return response.read().decode()


with tempfile.TemporaryDirectory() as root:
    folder = Path(root) / "RageGPT"
    folder.mkdir()
    # Allocate a unique port. Never reopen or send commands to a desktop session.
    (folder / "config.local.json").write_text('{"port":0}')
    proc = None
    try:
        start()
        began = time.monotonic()
        count = 0
        slowest = 0
        durations = []
        rss = []
        status_file = Path(f"/proc/{proc.pid}/status")
        while time.monotonic() - began < args.seconds:
            tick = time.monotonic()
            call("ready")
            require(call("try", "~ping") == "Pong! Local preview only.", "missing ping")
            count += 1
            state = json.loads(call("state"))
            require(state["Tests"] == state["Replies"] == count, "lost or duplicate reply")
            require(state["Monitor"]["Service"] == "Ready" and
                    state["Monitor"]["Twitch"] == "Disabled", "unexpected status")
            elapsed = time.monotonic() - tick
            durations.append(elapsed)
            slowest = max(slowest, elapsed)
            if status_file.is_file():
                for line in status_file.read_text().splitlines():
                    if line.startswith("VmRSS:"):
                        rss.append(int(line.split()[1]))
            if count % 60 == 0:
                print(count, "successful cycles", flush=True)
            time.sleep(max(0, tick + 1 - time.monotonic()))
        print(f"{time.monotonic()-began:.1f}s, {count} cycles, slowest {slowest:.3f}s", flush=True)
        ordered = sorted(durations)
        print(f"Median {statistics.median(ordered)*1000:.2f} ms, "
              f"p95 {ordered[(95*len(ordered)-1)//100]*1000:.2f} ms")
        if rss:
            print(f"Resident memory (KiB) first {rss[0]}, last {rss[-1]}, peak {max(rss)}")
        require("#1" in call("try", "~remind 1s recovery-sample"), "timer creation")
        call("settings/paused/on", "")
        proc.kill()
        proc.wait(timeout=5)
        time.sleep(1.1)
        start()
        require(json.loads(call("state"))["Settings"]["paused"], "pause lost")
        require(not call("notices", "") and not call("try", "~ping"), "pause bypass")
        call("settings/paused/off", "")
        batch = json.loads(call("notices", ""))
        require(batch["Messages"] == ["Reminder #1 • recovery-sample"], "unexpected reminder")
        # Lose the connection before acknowledging the delivery.
        proc.kill()
        proc.wait(timeout=5)
        start()
        require(json.loads(call("notices", "")) == batch, "retry changed delivery identity")
        require(not call("notices", "", batch["ID"]), "duplicate on confirmation")
        call("quit", "")
        require(proc.wait(timeout=6) == 0, "shutdown failed")
        start()
        require(not call("notices", ""), "acknowledged timer replayed")
        call("quit", "")
        require(proc.wait(timeout=6) == 0, "final shutdown failed")
        print("Two forced exits, pause, receipt recovery and clean restart passed")
    finally:
        if proc is not None and proc.poll() is None:
            proc.kill()
            proc.wait(timeout=5)
