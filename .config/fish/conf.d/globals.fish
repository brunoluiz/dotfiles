# Keep native Fish exports here to avoid a subprocess bridge at startup.
set -gx GOPATH $HOME/go
set -gx PNPM_HOME $HOME/Library/pnpm
set -gx EDITOR nvim
set -gx PAGER 'bat --style=-numbers'
set -gx TERM xterm-256color # this seems to break k9s colours
set -gx BASH_SILENCE_DEPRECATION_WARNING 1
set -gx HOMEBREW_NO_AUTO_UPDATE 1
set -gx DOCKER_HOST "unix://$HOME/.colima/default/docker.sock"
set -gx TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE /var/run/docker.sock
set -gx OP_BIOMETRIC_UNLOCK_ENABLED 1
