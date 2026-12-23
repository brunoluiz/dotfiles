. "$HOME/.profile"

# Start up integrations
# eval "$(~/.local/bin/mise activate zsh)" # Package manager
# eval "$(fnox activate zsh)"              # Secrets management
eval "$(starship init zsh)"              # PS1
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

bindkey -M viins '^R' history-incremental-search-backward
bindkey -M vicmd '^R' history-incremental-search-backward
