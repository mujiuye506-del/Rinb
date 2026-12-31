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
_rinb_add() {
    local name program arg
    local -a argv
    read -r -p '新命令名 > ' name || return
    if ! _rinb_valid "$name" || type -t "$name" >/dev/null || [[ -e $_rinb_commands/$name ]]; then
        echo '名称无效或已占用，请使用新的英文命令名。'; return 1
    fi
    IFS= read -r -p '程序名或完整路径（不加引号）> ' program || return
    if [[ $program == [A-Za-z]:[\\/]* ]]; then program=$(cygpath -u "$program") || return; fi
    if [[ -z $program || $program == -* || ( $program == */* && $program != /* ) ]] || ! type -t "$program" >/dev/null; then
        echo '找不到命令，请使用已有程序名或绝对路径。'; return 1
    fi
    argv=("$program")
    while IFS= read -r -p '固定参数（每次一个，空行完成）> ' arg; do
        [[ -z $arg ]] && break
        argv+=("$arg")
    done
    (umask 077; mkdir -p -- "$_rinb_commands" && set -C && printf '%s\n' "${argv[@]}" > "$_rinb_commands/$name") || return
    _rinb_register "$name" && printf '已添加 %s\n' "$name"
}
_rinb_delete() {
    local name yes
    read -r -p '移除哪个自定义命令 > ' name || return
    _rinb_valid "$name" && [[ -f $_rinb_commands/$name ]] || return 1
    read -r -p "仅移除 $name 的配置，确认？[y/N] " yes || return
    [[ $yes == [yY] ]] || return
    command unlink -- "$_rinb_commands/$name" || return
    if [[ ${BASH_ALIASES[$name]:-} == "_rinb_launch $name" ]]; then unalias "$name"; fi
}
rinb_settings() {
    local choice
    while true; do
        printf '\n  Rinb  /  设置\n  1  查看自定义命令    2  添加命令或程序    3  移除命令\n  4  已安装分包        5  查看 PATH         6  检查更新\n  0  返回终端\n'
        read -r -p '选择 > ' choice || break
        case $choice in
            1) _rinb_list ;;
            2) _rinb_add ;;
            3) _rinb_delete ;;
            4) rinb packages ;;
            5) path ;;
            6) update --check ;;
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
