# Disable greeting
set -g fish_greeting

# Commands to run in interactive sessions can go here
if status is-interactive
end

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

# Load mise environment (binary version management)
mise activate fish | source

# Load fnox secrets manager
fnox activate fish | source

# Load prompt/PS1 engine
starship init fish | source

# Load z
zoxide init fish | source

# Load bash colours
tinty apply base16-catppuccin-mocha
