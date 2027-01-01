# Shared by interactive Bash, non-interactive Bash and optional Zsh.
# Keep this file silent and POSIX-compatible.
case "${MSYSTEM:-}" in
    MINGW*|UCRT64|MSYS*)
        # /usr/bin resolves inside the current runtime, never a second MSYS tree.
        case "$MSYSTEM" in
            UCRT64) _rin_prefix=/ucrt64 ;;
            *) _rin_prefix=/mingw64 ;;
        esac
        case "$PATH" in
            $_rin_prefix/bin:/usr/bin:/bin:*) ;;
            *) PATH="$_rin_prefix/bin:/usr/bin:/bin:$PATH" ;;
        esac
        unset _rin_prefix
        export PATH
        export LANG=en_US.UTF-8
        ;;
esac
export LET_USE_BASH=1
rin_info() {
    printf 'shell=%s\ncwd=%s\n' "${BASH_VERSION:-${ZSH_VERSION:-unknown}}" "$PWD"
    for rin_tool in bash git grep find sort; do
        command -v "$rin_tool"
    done
    unset rin_tool
}

# Always resolve the private programs next to this environment, never via PATH.
# Keep Git Bash touch/mkdir for full GNU option support.
if [ -n "${RIN_ENV:-}" ]; then
    _rin_dir=${RIN_ENV%/dotfiles/env.sh}
    _rin_suffix=
    case "${MSYSTEM:-}" in MINGW*|UCRT64|MSYS*) _rin_suffix=.exe ;; esac
    _rin_tool() {
        _rin_program="$_rin_dir/$1$_rin_suffix"
        shift
        if [ ! -f "$_rin_program" ]; then
            printf 'Rinb: missing package %s\n' "$_rin_program" >&2
            return 127
        fi
        "$_rin_program" "$@"
    }
    # Never silently fall back to an unconfirmed rm.
    rm() { _rin_tool rin-files rm "$@"; }
    rmdir() { _rin_tool rin-files rmdir "$@"; }
    service() { _rin_tool rin-service service "$@"; }
    startup() { _rin_tool rin-startup startup "$@"; }
    admin() { _rin_tool rin-admin admin "$@"; }
    remove() { _rin_tool rin-apps remove "$@"; }
fi

if [ -n "${RIN_ENV:-}" ]; then
    rinb() { _rin_tool rinb "$@"; }
    update() { rinb update "$@"; }
    verify() { rinb verify "$@"; }
    which() { type -a -- "$@"; }
    path() { printf '%s\n' "$PATH" | tr ':' '\n'; }
    compress() { _rin_tool rin-archive compress "$@"; }
    extract() { _rin_tool rin-archive extract "$@"; }
    pkg() {
        rinb pkg "$@" || return
        _rinb_sync_packages
    }
    _rinb_sync_packages() {
        if [ -f "$_rin_dir/rin-proc$_rin_suffix" ]; then
            ps() { _rin_tool rin-proc ps "$@"; }
            pstree() { _rin_tool rin-proc pstree "$@"; }
            pgrep() { _rin_tool rin-proc pgrep "$@"; }
            pkill() { _rin_tool rin-proc pkill "$@"; }
            why() { _rin_tool rin-proc why "$@"; }
            lsof() { _rin_tool rin-proc lsof "$@"; }
            _rinb_active_proc=1
        elif [ "${_rinb_active_proc:-}" = 1 ]; then
            unset -f ps pstree pgrep pkill why lsof
            unset _rinb_active_proc
        fi
        if [ -f "$_rin_dir/tools/disk.ps1" ]; then
            lsblk() { rinb lsblk "$@"; }
            df() { rinb df "$@"; }
            _rinb_active_disk=1
        elif [ "${_rinb_active_disk:-}" = 1 ]; then
            unset -f lsblk df
            unset _rinb_active_disk
        fi
        if [ -f "$_rin_dir/tools/hardware.ps1" ]; then
            lscpu() { rinb lscpu "$@"; }
            lsusb() { rinb lsusb "$@"; }
            lspci() { rinb lspci "$@"; }
            _rinb_active_hardware=1
        elif [ "${_rinb_active_hardware:-}" = 1 ]; then
            unset -f lscpu lsusb lspci
            unset _rinb_active_hardware
        fi
        if [ -f "$_rin_dir/tools/system.ps1" ]; then
            free() { rinb free "$@"; }
            uptime() { rinb uptime "$@"; }
            top() { rinb top "$@"; }
            # Preserve the runtime identity expected by POSIX build scripts.
            uname() {
                case "${1:-}" in
                    ''|-a) rinb uname "$@" ;;
                    *) command uname "$@" ;;
                esac
            }
            _rinb_active_system=1
        elif [ "${_rinb_active_system:-}" = 1 ]; then
            unset -f free uptime top uname
            unset _rinb_active_system
        fi
        if [ -f "$_rin_dir/tools/desktop.ps1" ]; then
            clip() { rinb clip "$@"; }
            open() { rinb open "$@"; }
            notify() { rinb notify "$@"; }
            _rinb_active_desktop=1
        elif [ "${_rinb_active_desktop:-}" = 1 ]; then
            unset -f clip open notify
            unset _rinb_active_desktop
        fi
    }
    _rinb_sync_packages
fi
