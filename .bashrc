. "$HOME/.profile"

# Login shells also load this file, but scripts need only the environment.
case $- in
*i*) ;;
*) return ;;
esac

refresh-kubeconfig() {
  local file
  KUBECONFIG="$HOME/.kube/config"
  for file in "$HOME/.kube/configs/"*; do
    [[ -f "$file" ]] || continue
    KUBECONFIG="$KUBECONFIG:$file"
  done
  export KUBECONFIG
}
refresh-kubeconfig

# eval "$("$HOME/.local/bin/mise" activate bash)"
# eval "$(fnox activate bash)"
eval "$(starship init bash)"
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
