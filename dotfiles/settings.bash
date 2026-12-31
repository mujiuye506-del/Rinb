# Interactive Bash only. Each line represents one literal argument.
_rinb_commands="${XDG_CONFIG_HOME:-$HOME/.config}/rinb/commands"
_rinb_valid() { [[ $1 =~ ^[a-zA-Z][a-zA-Z0-9_-]{0,39}$ ]]; }
_rinb_launch() {
    local name=$1
    local -a argv
    shift
    mapfile -t argv < "$_rinb_commands/$name" || return 1
    [[ -n ${argv[0]:-} ]] || return 1
    "${argv[@]}" "$@"
}
_rinb_register() {
    _rinb_valid "$1" || return 1
    type -t "$1" >/dev/null && return 1
    alias "$1=_rinb_launch $1"
}
_rinb_load() {
    local file
    for file in "$_rinb_commands"/*; do
        [[ -f $file && ! -L $file ]] || continue
        _rinb_register "${file##*/}" || :
    done
}
_rinb_list() {
    local file text
    for file in "$_rinb_commands"/*; do
        [[ -f $file && ! -L $file ]] || continue
        printf '  %q  → ' "${file##*/}"
        while IFS= read -r text; do printf ' %q' "$text"; done < "$file"
        printf '\n'
    done
}
_rinb_text() {
    case $RINB_UI in
        zh-CN) printf '%s' "$2" ;;
        zh-TW) printf '%s' "$3" ;;
        zh-HK) printf '%s' "$4" ;;
        *) printf '%s' "$1" ;;
    esac
}
_rinb_add() {
    local name program arg
    local -a argv
    read -r -p "$(_rinb_text 'New command name > ' '新命令名 > ' '新命令名 > ' '新命令名 > ')" name || return
    if ! _rinb_valid "$name" || type -t "$name" >/dev/null || [[ -e $_rinb_commands/$name ]]; then
        echo "$(_rinb_text 'Invalid or taken name. Choose a new ASCII command name.' '名称无效或已占用，请使用新的英文命令名。' '名稱無效或已佔用，請使用新的英文命令名。' '名稱無效或已佔用，請使用新的英文命令名。')"; return 1
    fi
    IFS= read -r -p "$(_rinb_text 'Program name or full path without quotes > ' '程序名或完整路径（不加引号）> ' '程式名或完整路徑（不加引號）> ' '程序名或完整路徑（不加引號）> ')" program || return
    if [[ $program == [A-Za-z]:[\\/]* ]]; then program=$(cygpath -u "$program") || return; fi
    if [[ -z $program || $program == -* || ( $program == */* && $program != /* ) ]] || ! type -t "$program" >/dev/null; then
        echo "$(_rinb_text 'Command not found. Use an existing program or an absolute path.' '找不到命令，请使用已有程序名或绝对路径。' '找不到命令，請使用已有程式名或絕對路徑。' '找不到命令，請使用已有程序名或絕對路徑。')"; return 1
    fi
    argv=("$program")
    while IFS= read -r -p "$(_rinb_text 'Fixed argument (one per line, blank to finish) > ' '固定参数（每次一个，空行完成）> ' '固定引數（每次一個，空行完成）> ' '固定參數（每次一個，空行完成）> ')" arg; do
        [[ -z $arg ]] && break
        argv+=("$arg")
    done
    (umask 077; mkdir -p -- "$_rinb_commands" && set -C && printf '%s\n' "${argv[@]}" > "$_rinb_commands/$name") || return
    _rinb_register "$name" && printf "$(_rinb_text 'Added %s\n' '已添加 %s\n' '已新增 %s\n' '已添加 %s\n')" "$name"
}
_rinb_delete() {
    local name yes
    read -r -p "$(_rinb_text 'Command to remove > ' '移除哪个自定义命令 > ' '移除哪個自定義命令 > ' '移除哪個自定義命令 > ')" name || return
    _rinb_valid "$name" && [[ -f $_rinb_commands/$name ]] || return 1
    read -r -p "$name · $(_rinb_text 'Remove this command definition only? [y/N] ' '仅移除该命令的配置，确认？[y/N] ' '僅移除該命令的配置，確認？[y/N] ' '僅移除該命令的配置，確認？[y/N] ')" yes || return
    [[ $yes == [yY] ]] || return
    command unlink -- "$_rinb_commands/$name" || return
    if [[ ${BASH_ALIASES[$name]:-} == "_rinb_launch $name" ]]; then unalias "$name"; fi
}
_rinb_language() {
    local current tag new_ui choice
    current=$(rinb language --preference) || return
    printf '\n  %s   %s / %s\n' "$(_rinb_text 'Language' '界面语言' '介面語言' '介面語言')" "$current" "$RINB_UI"
    if [[ -n ${RINB_LANG:-} ]]; then
        printf '  %s\n' "$(_rinb_text 'RINB_LANG overrides the saved preference at startup.' '启动时 RINB_LANG 优先于保存的设置。' '啟動時 RINB_LANG 優先於儲存的設定。' '啟動時 RINB_LANG 優先於已儲存的設定。')"
    fi
    printf '  1  %s\n  2  简体中文\n  3  繁體中文（台灣）\n  4  繁體中文（香港）\n  5  English\n  0  %s\n' \
        "$(_rinb_text 'Follow system (default)' '跟随系统（默认）' '跟隨系統（預設）' '跟隨系統（默認）')" \
        "$(_rinb_text 'Back' '返回' '返回' '返回')"
    read -r -p "$(_rinb_text 'Language > ' '语言 > ' '語言 > ' '語言 > ')" choice || return
    case $choice in
        1) tag=auto ;;
        2) tag=zh-CN ;;
        3) tag=zh-TW ;;
        4) tag=zh-HK ;;
        5) tag=en ;;
        *) return ;;
    esac
    new_ui=$(rinb language --set "$tag") || return
    unset RINB_LANG
    export RINB_UI="${new_ui%$'\r'}"
}
rinb_settings() {
    local choice
    while true; do
        printf '%b' "$(_rinb_text '\n  Rinb  /  Settings\n  1  My commands       2  Add command or program    3  Remove command\n  4  Package manager   5  View PATH                 6  Check for updates\n  7  Language          0  Back to shell\n' '\n  Rinb  /  设置\n  1  查看自定义命令    2  添加命令或程序    3  移除命令\n  4  包管理器          5  查看 PATH         6  检查更新\n  7  界面语言 / Language       0  返回终端\n' '\n  Rinb  /  設定\n  1  檢視自定義命令    2  新增命令或程式    3  移除命令\n  4  套件管理員        5  檢視 PATH         6  檢查更新\n  7  介面語言 / Language       0  返回終端\n' '\n  Rinb  /  設置\n  1  查看自定義命令    2  添加命令或程序    3  移除命令\n  4  套件管理器        5  查看 PATH         6  檢查更新\n  7  介面語言 / Language       0  返回終端\n')"
        read -r -p "$(_rinb_text 'Choice > ' '选择 > ' '選擇 > ' '選擇 > ')" choice || break
        case $choice in
            1) _rinb_list ;;
            2) _rinb_add ;;
            3) _rinb_delete ;;
            4) pkg ;;
            5) path ;;
            6) update --check ;;
            7) _rinb_language ;;
            0|q|Q|'') break ;;
        esac
    done
}
_rinb_load
# Transform just this input line on Enter. Do not shadow Bash's set builtin.
_rinb_accept() {
    if [[ $READLINE_LINE =~ ^[[:space:]]*set[[:space:]]+-rinb[[:space:]]*$ ]]; then
        READLINE_LINE=rinb_settings
        READLINE_POINT=13
    fi
}
bind -x '"\C-x\C-]":_rinb_accept'
bind '"\C-x\C-^":accept-line'
bind '"\C-m":"\C-x\C-]\C-x\C-^"'
bind '"\C-j":"\C-x\C-]\C-x\C-^"'
if [[ ${RINB_SETTINGS:-} == 1 ]]; then unset RINB_SETTINGS; rinb_settings; fi
