"""Exercise the Linux development build in a real PTY. No user files."""
import os
from pathlib import Path
import pty
import select
import subprocess
import sys
import tempfile
import termios


def exercise(keys, confirm):
    with tempfile.TemporaryDirectory() as work:
        root = Path(work)
        files = [root / "文件 1.txt", root / "文件 2.txt"]
        for path in files:
            path.write_text("test")
        master, slave = pty.openpty()
        before = termios.tcgetattr(slave)
        process = subprocess.Popen(
            [str(Path(sys.argv[1]).resolve()), "-lc", 'rm "文件 1.txt" "文件 2.txt"'],
            cwd=work, stdin=slave, stdout=slave, stderr=slave,
            env=dict(os.environ, RINB_LANG="zh-CN", NO_COLOR="1"),
        )
        try:
            prompt = b""
            while "（默认）".encode() not in prompt:
                assert select.select([master], [], [], 4)[0], prompt
                prompt += os.read(master, 4096)
            assert all(x.name.encode() in prompt for x in files)
            assert "删除后将无法找回".encode() in prompt
            assert "> [ 否 ]".encode() in prompt
            if keys == b"\r":
                print(prompt.decode().strip())
            os.write(master, keys)
            result = process.wait(timeout=4)
            assert result == (0 if confirm else 1), (keys, result)
            assert all(x.exists() != confirm for x in files)
            assert termios.tcgetattr(slave) == before
            print(repr(keys), "confirmed" if confirm else "cancelled")
        finally:
            if process.poll() is None:
                process.kill()
                process.wait()
            os.close(master)
            os.close(slave)


for seq, expected in [
    (b"\r", False), (b"Y\r", True), (b"yn\r", False), (b"y\x1b", False),
    (b"\x1b[D\r", True), (b"\x1b[D\x1b[C\r", False), (b"y\x03", False),
    (b"yes\r", False),
]:
    exercise(seq, expected)
