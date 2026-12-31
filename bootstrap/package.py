"""Build an allowlisted portable Windows x64 distribution from the project root."""
from base64 import b64encode
from hashlib import sha256
import os
from pathlib import Path
import subprocess
import zipfile


def go(*args):
    env = dict(os.environ, GOOS="windows", GOARCH="amd64", CGO_ENABLED="0")
    return subprocess.check_output(["go", *args], env=env, text=True).strip()


os.chdir(Path(__file__).resolve().parents[1])
dist = Path("dist")
dist.mkdir(exist_ok=True)
RELEASE_VERSION = "0.4.2"
extensions = ("proc", "apps", "service", "startup", "admin", "archive")
scripts = ("disk", "hardware", "system", "desktop")
programs = {"rin-files": "./cmd/rin-files",
            **{f"rin-{key}": f"./cmd/rin-{key}" for key in extensions}}
for name, package in programs.items():
    go("build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w",
       "-o", str(dist / (name + ".exe")), package)
modules = go("list", "-deps", "-f",
             "{{if .Module}}{{if not .Module.Main}}{{.Module.Path}}@{{.Module.Version}}|{{.Module.Dir}}{{end}}{{end}}", "./...")
licenses = {"Go " + go("env", "GOVERSION"): Path(go("env", "GOROOT"))}
for line in sorted(set(modules.splitlines()) - {""}):
    module, directory = line.split("|", 1)
    licenses[module] = Path(directory)
notices = []
for module, directory in licenses.items():
    license_file = directory / "LICENSE"
    if module.startswith("Go ") and not license_file.exists():
        # Debian places the compiler distribution's notices under /usr/share/doc.
        go_version = ".".join(module.split()[1].removeprefix("go").split(".")[:2])
        license_file = Path(f"/usr/share/doc/golang-{go_version}-go/copyright")
    notices.extend([module, license_file.read_text(encoding="utf-8")])
    for name in ["NOTICE", "NOTICE.txt", "PATENTS"]:
        if (directory / name).is_file():
            notices.append((directory / name).read_text(encoding="utf-8"))
files = """README.md LICENSE NOTICE dotfiles/env.sh dotfiles/bashrc dotfiles/.zshrc
bootstrap/path.ps1 dotfiles/settings.bash bootstrap/terminal.ps1 bootstrap/doctor.ps1 bootstrap/zsh.ps1
agents/AGENTS.md agents/codex.toml agents/zcode.json
tests/tools.ps1 tests/management.ps1 tests/terminal.ps1 tests/smoke.ps1 tests/mcp.ps1 tests/mcp.py""".split()

# Older updaters accept only the original file list. Keep the PNG in the script.
terminal = Path("bootstrap/terminal.ps1").read_text(encoding="utf-8")
marker = "$embeddedIcon = ''"
if terminal.count(marker) != 1:
    raise ValueError("Missing Terminal icon placeholder")
icon = b64encode(Path("assets/Rinb.png").read_bytes()).decode("ascii")
terminal = terminal.replace(marker, f"$embeddedIcon = '{icon}'")


def release(kind, tools, base=False, modules=()):
    archive = dist / f"Rinb-{RELEASE_VERSION}-{kind}-windows-x64.zip"
    prefix = "Rinb/"
    with zipfile.ZipFile(archive, "w", zipfile.ZIP_DEFLATED) as bundle:
        for tool in tools:
            bundle.write(dist / (tool + ".exe"), prefix + tool + ".exe")
        for key in modules:
            name = f"tools/{key}.ps1"
            bundle.write(name, prefix + name)
        if base:
            for name in files:
                if name == "bootstrap/terminal.ps1":
                    bundle.writestr(prefix + name, terminal)
                else:
                    bundle.write(name, prefix + name)
            bundle.writestr(prefix + "THIRD_PARTY.txt", "\n\n".join(notices))
        else:
            text = Path("LICENSE").read_text(encoding="utf-8")
            bundle.writestr(prefix + "notices/" + kind + ".txt",
                            "\n\n".join([text] + notices))
    with zipfile.ZipFile(archive) as bundle:
        assert bundle.testzip() is None
    digest = sha256(archive.read_bytes()).hexdigest()
    archive.with_suffix(".zip.sha256").write_text(
        f"{digest}  {archive.name}\n", encoding="ascii")
    print(archive, digest)
    return f"{kind}:{archive.stat().st_size}:{digest}"


# The launcher authenticates individual extension downloads, including offline ZIPs.
pins = [release(key, ["rin-" + key]) for key in extensions]
pins.extend(release(key, [], modules=[key]) for key in scripts)
go("build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w -X main.packagePins=" + ",".join(pins),
   "-o", str(dist / "rinb.exe"), ".")
release("base", ["rinb", "rin-files"], base=True)
release("full", ["rinb", *programs], base=True, modules=scripts)
sums = sorted(dist.glob(f"Rinb-{RELEASE_VERSION}-*-windows-x64.zip.sha256"))
(dist / "SHA256SUMS").write_text("".join(p.read_text(encoding="ascii") for p in sums),
                                encoding="ascii", newline="\n")
