typeset -U path PATH
path=(
  "$HOME/.local/bin"
  "$HOME/bin"
  "$HOME/go/bin"
  "$HOME/Library/pnpm/bin"
  "$HOME/.krew/bin"
  "$HOME/.lmstudio/bin"
  /opt/homebrew/bin
  /opt/homebrew/sbin
  "/Applications/Visual Studio Code.app/Contents/Resources/app/bin"
  $path
)
export PATH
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


# Start up integrations
eval "$(brew shellenv)"                  # Homebrew environment
eval "$(~/.local/bin/mise activate zsh)" # Package manager
eval "$(starship init zsh)"              # PS1
eval "$(fnox activate zsh)"              # Secrets management
eval "$(zoxide init zsh)"                # Better cd

# Apply base16-catppuccin-mocha
tinty apply base16-catppuccin-mocha

# zsh
setopt vi                        # vim mode
bindkey -v
autoload -Uz compinit            # Tab-completion system
compinit
export HISTSIZE=1000000000       # History tweaks
export SAVEHIST=$HISTSIZE
setopt EXTENDED_HISTORY          # Write the history file in the ":start:elapsed;command" format.
setopt INC_APPEND_HISTORY        # Write to the history file immediately, not when the shell exits.
setopt SHARE_HISTORY             # Share history between all sessions.
setopt HIST_EXPIRE_DUPS_FIRST    # Expire duplicate entries first when trimming history.
setopt HIST_IGNORE_DUPS          # Don\'t record an entry that was just recorded again.
setopt HIST_IGNORE_ALL_DUPS      # Delete old recorded entry if new entry is a duplicate.
setopt HIST_FIND_NO_DUPS         # Do not display a line previously found.
setopt HIST_IGNORE_SPACE         # Don\'t record an entry starting with a space.
setopt HIST_SAVE_NO_DUPS         # Don\'t write duplicate entries in the history file.
setopt HIST_REDUCE_BLANKS        # Remove superfluous blanks before recording entry.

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
bindkey -M viins '^R' history-incremental-search-backward
bindkey -M vicmd '^R' history-incremental-search-backward
