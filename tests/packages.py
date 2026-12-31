"""Linux PTY integration. Run after bootstrap/package.py. Uses only a temp install."""
from hashlib import sha256
from pathlib import Path
import os
import shutil
import subprocess
import tempfile
import zipfile
import pexpect


with tempfile.TemporaryDirectory() as temp:
    home = Path(temp)
    dist = Path("dist").resolve()
    version = subprocess.check_output(["go", "run", ".", "--version"], text=True).split()[1]
    pins = []
    for key in ("disk", "admin"):
        path = dist / f"Rinb-{version}-{key}-windows-x64.zip"
        pins.append(f"{key}:{path.stat().st_size}:{sha256(path.read_bytes()).hexdigest()}")
    app = home / "rinb"
    subprocess.run(["go", "build", "-ldflags", "-X main.packagePins=" + ",".join(pins),
                    "-o", str(app), "."], check=True)
    shutil.copytree("dotfiles", home / "dotfiles")
    env = dict(os.environ, HOME=temp, XDG_CONFIG_HOME=temp, RINB_PACKAGE_DIR=str(dist),
               TERM="xterm", NO_COLOR="1")
    for tag, title, status in [
        ("zh-TW", "套件管理員", "可安裝"), ("zh-HK", "套件管理器", "可安裝"),
        ("zh-CN", "包管理器", "可安装"), ("fr-FR", "Package manager", "available")
    ]:
        env["RINB_LANG"] = tag
        child = pexpect.spawn(str(app), ["settings"], cwd=temp, env=env,
                              encoding="utf-8", timeout=8)
        child.expect_exact(title)
        child.sendline("4")
        child.expect_exact(title)
        child.expect_exact(status)
        child.expect_exact(" > ")
        if tag == "fr-FR":
            def action(command, keys, result):
                child.sendline(command)
                child.expect_exact("> [ No ] (default)")
                child.send(keys)
                child.expect_exact(result)
                child.expect_exact("u disk > ")

            action("i 5 7", "\r", "Cancelled")
            assert not (home / "rin-admin.exe").exists()
            action("i admin 7", "y\r", "Done admin disk")
            disk = home / "tools/disk.ps1"
            assert disk.is_file() and (home / "rin-admin.exe").is_file()
            disk.write_text("test")
            action("u disk", "y\r", "Done disk")
            with zipfile.ZipFile(dist / f"Rinb-{version}-disk-windows-x64.zip") as z:
                assert disk.read_bytes() == z.read("Rinb/tools/disk.ps1")
            action("r admin", "y\r", "Done admin")
            assert not (home / "rin-admin.exe").exists() and disk.is_file()
        child.sendline("0")
        child.expect_exact(title)
        child.sendline("0")
        child.expect(r" [#$] ")
        if tag == "fr-FR":
            child.sendline("type -t lsblk")
            child.expect_exact("function")
            child.sendline("pkg uninstall disk")
            child.expect_exact("> [ No ] (default)")
            child.send("y\r")
            child.expect_exact("Done disk")
            child.sendline("echo status-$(type -t lsblk)-end")
            child.expect(r"status-(file)?-end")
            assert not disk.exists()
        child.sendline("exit")
        child.expect(pexpect.EOF)
        print(tag, title, "PASS")

    # Navigate the real keyboard menu, checking both file types and mode restoration.
    child = pexpect.spawn(str(app), ["pkg"], cwd=temp, env=env, encoding="utf-8",
                          dimensions=(25, 112), timeout=8)
    child.expect_exact("u disk > ")
    down, up, left = "\x1b[B", "\x1b[A", "\x1b[D"
    child.send(down * 4 + " " + down * 2 + "   ")
    child.expect_exact("Selected 2    Offline ZIP")
    child.send("\r")
    child.expect_exact("Install · admin, disk")
    child.expect_exact("> [ No ] (default)")
    child.send("y\r")
    child.expect_exact("Done admin disk")
    child.expect_exact("u disk > ")
    child.send(" " + up * 2 + " " + left)
    child.expect_exact("Selected 2    Download 0 B")
    child.send("\r")
    child.expect_exact("Uninstall · disk, admin")
    child.expect_exact("> [ No ] (default)")
    child.send("y\r")
    child.expect_exact("Done disk admin")
    child.expect_exact("u disk > ")
    child.send("\x1b")
    child.expect(pexpect.EOF)
    assert not disk.exists() and not (home / "rin-admin.exe").exists()
    print("Keyboard multi-select, total, install, uninstall and Escape PASS")
