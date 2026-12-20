# Put Homebrew and mise on PATH before initializing tools installed through
# either one. fish config is loaded before `mise activate` can add its shims.
set -gx PATH \
    /opt/homebrew/bin \
    /opt/homebrew/sbin \
    $HOME/.local/share/mise/shims \
    $HOME/.local/bin \
    $HOME/bin \
    $HOME/go/bin \
    $HOME/Library/pnpm/bin \
    $HOME/.krew/bin \
    $HOME/.lmstudio/bin \
    "/Applications/Visual Studio Code.app/Contents/Resources/app/bin" \
    $PATH

# Disable greeting
set -g fish_greeting

# Start up integrations
mise activate fish | source # Package manager
fnox activate fish | source # Secrets management
starship init fish | source # PS1
zoxide init fish   | source # Better cd

# Load bash colours
tinty apply base16-catppuccin-mocha
