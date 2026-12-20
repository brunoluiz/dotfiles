export GOPATH="$HOME/go"
export PNPM_HOME="$HOME/Library/pnpm"
export PATH="$HOME/.local/bin:$HOME/bin:$GOPATH/bin:$PNPM_HOME/bin:$HOME/.krew/bin:$HOME/.lmstudio/bin:/opt/homebrew/bin:/opt/homebrew/sbin:/Applications/Visual Studio Code.app/Contents/Resources/app/bin:$PATH"
export EDITOR=nvim
export PAGER='bat --style=-numbers'
export TERM=xterm-256color
export BASH_SILENCE_DEPRECATION_WARNING=1
export HOMEBREW_NO_AUTO_UPDATE=1
export DOCKER_HOST="unix://$HOME/.colima/default/docker.sock"
export TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE="/var/run/docker.sock"
export OP_BIOMETRIC_UNLOCK_ENABLED=1

eval "$(brew shellenv)"
eval "$("$HOME/.local/bin/mise" activate bash)"
eval "$(starship init bash)"
eval "$(fnox activate bash)"
eval "$(zoxide init bash)"

tinty apply base16-catppuccin-mocha

set -o vi
bind -m vi-insert '"\C-l": clear-screen'
bind -m vi-command '"\C-l": clear-screen'
export HISTSIZE=1000000000
export HISTFILESIZE=$HISTSIZE
export HISTCONTROL=ignoreboth:erasedups
shopt -s histappend

# Append and read history between interactive sessions after each command.
PROMPT_COMMAND="history -a; history -n${PROMPT_COMMAND:+; $PROMPT_COMMAND}"

touch "$HOME/.bashrc.local"
. "$HOME/.bashrc.local"
. "$HOME/.bash_aliases"
