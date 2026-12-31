"""End-to-end stdio contract. Requires only Python 3 and the packaged executable."""
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import threading
import time


def send(method, params, number=None):
    msg = dict(jsonrpc="2.0", method=method, params=params)
    if number is not None:
        msg["id"] = number
    proc.stdin.write(json.dumps(msg) + "\n")
    proc.stdin.flush()


def receive(number):
    while True:
        line = proc.stdout.readline()
        assert line, "server closed stdout"
        reply = json.loads(line)
        if "id" not in reply:
            continue
        assert reply["id"] == number, reply
        return reply["result"]


def call(number, command, **kwargs):
    send("tools/call", dict(name="bash", arguments=dict(command=command, **kwargs)), number)
    return receive(number)


with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp).resolve()
    sub = root / "中文 folder"
    sub.mkdir()
    (sub / "中文.md").write_text("ok", encoding="utf8")
    proc = subprocess.Popen([sys.argv[1], "mcp", "--root", str(root)],
                            stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                            text=True, encoding="utf8")
    timer = threading.Timer(30, proc.kill)
    timer.start()
    try:
        send("initialize", dict(protocolVersion="2025-06-18", capabilities={},
                                clientInfo=dict(name="test", version="1")), 1)
        assert "tools" in receive(1)["capabilities"]
        send("notifications/initialized", {})
        send("tools/list", {}, 2)
        assert [t["name"] for t in receive(2)["tools"]] == ["bash"]
        print("initialize and tools/list OK")
        r = call(3, 'cat 中文.md; echo "$LET_USE_BASH"; printf bad >&2; exit 9', cwd=sub.name)
        assert r["isError"] and r["structuredContent"] == dict(
            stdout="ok1\n", stderr="bad", exitCode=9, timedOut=False, truncated=False), r
        assert call(4, "pwd", cwd="..")["isError"]
        assert call(5, "pwd", timeout=601)["isError"]
        refused = call(50, "rm 中文.md", cwd=sub.name)
        assert refused["isError"] and (sub / "中文.md").read_bytes() == b"ok"
        print("cwd, UTF-8, exit code, confirmation guard and validation OK")
        large = call(6, "printf '%1100000s' x")["structuredContent"]
        assert large["truncated"] and len(large["stdout"]) == 1048576
        assert call(7, "sleep 15 & wait", timeout=1)["structuredContent"]["timedOut"]
        print("truncation and timeout OK")
        send("tools/call", dict(name="bash", arguments=dict(
            command="echo ok > ready; sleep 2; echo failed > leak")), 8)
        for _ in range(100):
            if (root / "ready").exists():
                break
            time.sleep(.05)
        assert (root / "ready").exists()
        send("notifications/cancelled", dict(requestId=8, reason="contract test"))
        time.sleep(2.3)
        assert not (root / "leak").exists()
        print("cancellation OK")
    finally:
        proc.stdin.close()
        proc.wait(timeout=5)
        timer.cancel()
    assert proc.returncode == 0
