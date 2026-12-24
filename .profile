# Shared environment for Bash and Zsh. Keep this file POSIX-compatible.
export GOPATH="$HOME/go"
export PNPM_HOME="$HOME/Library/pnpm"
export EDITOR=nvim
export PAGER='bat --style=-numbers'
export TERM=xterm-256color # this seems to break k9s colours
export BASH_SILENCE_DEPRECATION_WARNING=1
export HOMEBREW_NO_AUTO_UPDATE=1
export DOCKER_HOST="unix://$HOME/.colima/default/docker.sock"
export TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE="/var/run/docker.sock"
export OP_BIOMETRIC_UNLOCK_ENABLED=1
export SOPS_AGE_KEY_FILE="$HOME/.config/sops/age/keys.txt"

# Reuse an inherited Homebrew environment rather than reordering PATH again.
if [ -z "${HOMEBREW_PREFIX-}" ]; then
  if [ -x /opt/homebrew/bin/brew ]; then
    eval "$(/opt/homebrew/bin/brew shellenv)"
  elif command -v brew >/dev/null 2>&1; then
    eval "$(brew shellenv)"
  fi
fi

# Prepend entries in reverse priority order, moving inherited entries as needed.
# Repeated sourcing preserves the same order without adding duplicates.
_dotfiles_prepend_path() {
  case "${PATH-}" in
  "$1" | "$1":*) return ;;
  esac

  _dotfiles_remaining=${PATH-}
  PATH=$1
  if [ -n "$_dotfiles_remaining" ]; then
    while :; do
      _dotfiles_entry=${_dotfiles_remaining%%:*}
      if [ "$_dotfiles_entry" != "$1" ]; then
        PATH="$PATH:$_dotfiles_entry"
      fi
      case "$_dotfiles_remaining" in
      *:*) _dotfiles_remaining=${_dotfiles_remaining#*:} ;;
      *) break ;;
      esac
    done
  fi
  unset _dotfiles_remaining _dotfiles_entry
}

_dotfiles_prepend_path "/Applications/Visual Studio Code.app/Contents/Resources/app/bin"
_dotfiles_prepend_path /opt/homebrew/sbin
_dotfiles_prepend_path /opt/homebrew/bin
_dotfiles_prepend_path "$HOME/.lmstudio/bin"
_dotfiles_prepend_path "$HOME/.krew/bin"
_dotfiles_prepend_path "$PNPM_HOME/bin"
_dotfiles_prepend_path "$GOPATH/bin"
_dotfiles_prepend_path "$HOME/bin"
_dotfiles_prepend_path "$HOME/.local/bin"
_dotfiles_prepend_path "$HOME/.local/share/mise/shims"
unset -f _dotfiles_prepend_path
export PATH
