# zsh: Basic settings
export HISTSIZE=1000000000
export SAVEHIST=$HISTSIZE
setopt EXTENDED_HISTORY

# Vi mode
setopt vi
bindkey -v

# Configure PS1 through starship
eval "$(starship init zsh)"

# Enable mise (similar to asdf, allow multiple versions of binaries)
eval "$(mise activate zsh)"

# Load fnox secrets manager
eval "$(fnox activate zsh)"

# Load z
eval "$(zoxide init zsh)"

# Global variables
export DEFAULT_USER="$(whoami)"
export GOPATH=$HOME/go
export PNPM_HOME="$HOME/Library/pnpm"
export EDITOR=nvim
export PAGER='bat --style=-numbers'
export TERM=xterm-256color # this seems to break k9s colours
export BASH_SILENCE_DEPRECATION_WARNING=1
export HOMEBREW_NO_AUTO_UPDATE=1
export DOCKER_HOST="unix://$HOME/.colima/default/docker.sock"
export TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE="/var/run/docker.sock"
export OP_BIOMETRIC_UNLOCK_ENABLED=1

# Apply base16-catppuccin-mocha
tinty apply base16-catppuccin-mocha

# Brew and vendors autocomplete
eval "$(brew shellenv)"
typeset -U path PATH
export PATH="$HOME/.local/bin:$HOME/bin:$GOPATH/bin:$PNPM_HOME/bin:$HOME/.krew/bin:$HOME/.lmstudio/bin:/opt/homebrew/bin:/opt/homebrew/sbin:/Applications/Visual Studio Code.app/Contents/Resources/app/bin:$PATH"
autoload -Uz compinit
compinit

# Local specifics
touch ~/.zshrc.local
source $HOME/.zshrc.local
source $HOME/.bash_aliases

# Expand a command alias when Space is pressed, like a shell abbreviation.
_expand_command_abbreviation() {
  local segment=$LBUFFER
  local command_name
  local expansion

  # Only expand the first word of a command, including after a command
  # separator or pipe. Do not expand arguments.
  segment=${segment##*[;&|()]}
  while [[ $segment == [[:space:]]* ]]; do
    segment=${segment#?}
  done

  if [[ -n $segment && $segment != *[[:space:]]* ]]; then
    command_name=$segment
    expansion=${aliases[$command_name]-}
    if [[ -n $expansion ]]; then
      LBUFFER=${LBUFFER%$command_name}$expansion
    fi
  fi

  zle self-insert
}
zle -N _expand_command_abbreviation
bindkey -M viins ' ' _expand_command_abbreviation
bindkey -M emacs ' ' _expand_command_abbreviation
