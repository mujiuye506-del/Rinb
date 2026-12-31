# Launched with a private ZDOTDIR. Keep framework updates opt-in.
ZSH="$HOME/.oh-my-zsh"
if [[ -r "$ZSH/oh-my-zsh.sh" ]]; then
    zstyle ':omz:update' mode disabled
    ZSH_THEME=robbyrussell
    plugins=(git)
    source "$ZSH/oh-my-zsh.sh"
else
    PROMPT='%F{cyan}%~%f %# '
fi
source "$RIN_ENV" || return 1
HISTFILE="$HOME/.let-use-bash-zsh-history"
HISTSIZE=5000
SAVEHIST=5000
