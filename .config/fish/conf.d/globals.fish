set -x DEFAULT_USER "$(whoami)"
set -x CASE_SENSITIVE true
set -x DISABLE_UNTRACKED_FILES_DIRTY true
set -x GOPATH $HOME/go
set -x EDITOR nvim
set -x PAGER bat
set -x TERM xterm-256color # this seems to break k9s colours
set -x BASH_SILENCE_DEPRECATION_WARNING 1
set -x SHELL fish
set -x fisher_path $HOME/.config/fisher
set -x HOMEBREW_NO_AUTO_UPDATE 1
set -x TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE '/var/run/docker.sock'
set -x DOCKER_HOST "unix://$HOME/.colima/docker.sock"
set -x OP_BIOMETRIC_UNLOCK_ENABLED 1

fish_add_path $GOPATH/bin
fish_add_path /Applications/Visual\ Studio\ Code.app/Contents/Resources/app/bin
fish_add_path /Users/bruno.silva/.local/bin
fish_add_path /opt/homebrew/bin
fish_add_path $HOME/bin
fish_add_path $HOME/.local/bin
fish_add_path $HOME/.krew/bin
fish_add_path $HOME/.lmstudio/bin
