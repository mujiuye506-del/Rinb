"""Build an allowlisted portable Windows x64 distribution from the project root."""
from base64 import b64encode
from hashlib import sha256
import os
import re
import shutil
import tempfile
from pathlib import Path
import subprocess
import zipfile


def go(*args, cwd=None):
    env = dict(os.environ, GOOS="windows", GOARCH="amd64", CGO_ENABLED="0")
    return subprocess.check_output(["go", *args], env=env, cwd=cwd, text=True).strip()


os.chdir(Path(__file__).resolve().parents[1])
dist = Path("dist")
dist.mkdir(exist_ok=True)
RELEASE_VERSION = re.search(r'^const version = "(\d+\.\d+\.\d+)"',
                            Path("main.go").read_text(encoding="utf-8"), re.M)[1]
if os.environ.get("GITHUB_REF_TYPE") == "tag" and os.getenv("GITHUB_REF_NAME") != "v" + RELEASE_VERSION:
    raise ValueError("Git tag does not match main.go")

# Rebuild all PE resources from source in a private tree. No generated
# resource, previous binary or local project archive is copied into the build.
workspace = tempfile.TemporaryDirectory()
src = Path(workspace.name)
for path in [*Path(".").glob("*.go"), *Path("cmd").rglob("*.go"),
             *Path("internal").rglob("*.go"), Path("go.mod"), Path("go.sum")]:
    (src / path).parent.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(path, src / path)


def build(name, package, flags=""):
    rc = src / (name + ".rc")
    template = Path("assets/version.rc").read_text(encoding="ascii")
    defines = (f'#define RINB_NAME "{name}"\n#define RINB_VERSION "{RELEASE_VERSION}"\n'
               f'#define RINB_NUMERIC_VERSION {RELEASE_VERSION.replace(".", ",")},0\n')
    if name == "rinb":
        template += Path("assets/icon.rc").read_text(encoding="ascii")
    rc.write_text(defines + template, encoding="ascii")
    obj = src / package / "version_windows_amd64.syso"
    subprocess.run(["x86_64-w64-mingw32-windres", "--preprocessor=cpp", "-I", ".",
                    "-O", "coff", rc, obj], check=True)
    go("build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w " + flags,
       "-o", str((dist / (name + ".exe")).resolve()), package, cwd=src)


extensions = ("proc", "apps", "service", "startup", "admin", "archive")
scripts = ("disk", "hardware", "system", "desktop")
programs = {"rin-files": "./cmd/rin-files",
            **{f"rin-{key}": f"./cmd/rin-{key}" for key in extensions}}
for name, package in programs.items():
    build(name, package)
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


payload = {name: Path(name).read_bytes() for name in files}
payload["bootstrap/terminal.ps1"] = terminal.encode()
payload["THIRD_PARTY.txt"] = "\n\n".join(notices).encode()
for name in programs:
    payload[name + ".exe"] = (dist / (name + ".exe")).read_bytes()
for key in scripts:
    payload[f"tools/{key}.ps1"] = Path(f"tools/{key}.ps1").read_bytes()
notice = "\n\n".join([Path("LICENSE").read_text(encoding="utf-8")] + notices).encode()
for key in extensions + scripts:
    payload[f"notices/{key}.txt"] = notice


def release(kind, tools, base=False, modules=()):
    archive = dist / f"Rinb-{RELEASE_VERSION}-{kind}-windows-x64.zip"
    names = [tool + ".exe" for tool in tools] + [f"tools/{key}.ps1" for key in modules]
    if base:
        names += files + ["THIRD_PARTY.txt"]
    if kind == "full":
        names += [f"notices/{key}.txt" for key in extensions + scripts]
    elif not base:
        names.append(f"notices/{kind}.txt")
    with zipfile.ZipFile(archive, "w") as bundle:
        for name in names:
            info = zipfile.ZipInfo("Rinb/" + name, date_time=(2025, 1, 1, 0, 0, 0))
            info.external_attr = 0o100644 << 16
            bundle.writestr(info, payload[name], compress_type=zipfile.ZIP_DEFLATED)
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
file_pins = ",".join(f"{name}:{sha256(data).hexdigest()}" for name, data in sorted(payload.items()))
build("rinb", ".", "-X main.packagePins=" + ",".join(pins) + " -X main.filePins=" + file_pins)
payload["rinb.exe"] = (dist / "rinb.exe").read_bytes()
workspace.cleanup()
release("base", ["rinb", "rin-files"], base=True)
release("full", ["rinb", *programs], base=True, modules=scripts)
sums = sorted(dist / f"Rinb-{RELEASE_VERSION}-{key}-windows-x64.zip.sha256"
              for key in ("base", "full", *extensions, *scripts))
(dist / "SHA256SUMS").write_text("".join(p.read_text(encoding="ascii") for p in sums),
                                encoding="ascii", newline="\n")
