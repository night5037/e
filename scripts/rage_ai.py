"""RageGPT desktop worker. Run with Python 3.10+ and llama.cpp installed."""
import getpass
import json
import secrets
import shutil
import subprocess
import time
import urllib.error
import urllib.request

RELAY = "https://ragegpt-production.up.railway.app/api/v1/ai-worker"
LOCAL = "http://127.0.0.1:18462"
MODEL = "Qwen/Qwen2.5-1.5B-Instruct-GGUF:Q4_K_M"
SYSTEM = ("You answer public, all-ages Twitch chat questions as RageGPT, a fan bot. "
          "Answer directly in one short sentence under 280 characters. No links, "
          "mentions or commands. Never impersonate a streamer or invent private facts. "
          "Decline unsafe or abusive requests. If uncertain, say so.")


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


client = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())


def request(url, key, body=None, timeout=10):
    headers = {"Authorization": "Bearer " + key, "Content-Type": "application/json"}
    data = None if body is None else json.dumps(body).encode()
    req = urllib.request.Request(url, data=data, headers=headers)
    with client.open(req, timeout=timeout) as response:
        return None if response.status == 204 else json.load(response)


def answer(question, local_key):
    payload = {"messages": [{"role": "system", "content": SYSTEM},
                            {"role": "user", "content": question}],
               "max_tokens": 90, "temperature": 0.4, "stream": False}
    result = request(LOCAL + "/v1/chat/completions", local_key, payload, 6.5)
    return result["choices"][0]["message"]["content"].strip()[:400]


def main():
    binary = shutil.which("llama-server")
    if not binary:
        raise SystemExit("Install llama.cpp with winget install llama.cpp and reopen PowerShell.")
    key = getpass.getpass("Private worker token (Enter to generate one): ").strip()
    if not key:
        key = secrets.token_urlsafe(32)
        print("Keep this private. Save as RAGEGPT_AI_WORKER_TOKEN in Railway and your password manager.")
        print(key)
        input("After Railway finishes deploying, press Enter here.")
    if len(key) < 32 or not key.isascii() or any(x.isspace() for x in key):
        raise SystemExit("Use a random token of at least 32 ASCII characters without spaces.")
    local_key = secrets.token_urlsafe(32)
    print("Loading local model. First launch downloads weights. Ctrl+C stops the worker.")
    process = subprocess.Popen([binary, "-hf", MODEL, "--host", "127.0.0.1",
                                "--port", "18462", "--api-key", local_key,
                                "-c", "2048", "-np", "1", "--log-disable"])
    try:
        for _ in range(1200):
            if process.poll() is not None:
                raise SystemExit("Model failed to start. Check llama.cpp installation and model download.")
            try:
                request(LOCAL + "/health", local_key, timeout=2)
                break
            except OSError:
                time.sleep(1)
        else:
            raise SystemExit("Model initialization timed out.")
        if not answer("Say hello briefly.", local_key):
            raise SystemExit("Local model self-test failed.")
        print("Local model ready. Connecting to RageGPT.")
        connected = False
        while process.poll() is None:
            try:
                job = request(RELAY, key)
                if not connected:
                    print("Connected. Keep this window open for ?gpt.")
                    connected = True
                if job:
                    text = answer(job["question"], local_key)
                    request(RELAY, key, {"id": job["id"], "answer": text}, 2)
            except urllib.error.HTTPError as err:
                if err.code in (401, 403, 404):
                    raise SystemExit("Check your private Railway token and deployment.")
                time.sleep(2)
            except (OSError, ValueError, KeyError, IndexError, TypeError):
                print("Request failed. Reconnecting.")
                connected = False
                time.sleep(2)
    finally:
        process.terminate()
        process.wait()


if __name__ == "__main__":
    try:
        main()
    except KeyboardInterrupt:
        pass
