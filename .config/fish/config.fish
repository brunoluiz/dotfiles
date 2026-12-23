# Make Homebrew and mise-managed tools available before interactive activation.
fish_add_path --path --move \
    "$HOME/.local/share/mise/shims" \
    /opt/homebrew/bin \
    /opt/homebrew/sbin \
    "$HOME/.local/bin" \
    "$HOME/bin" \
    "$HOME/go/bin" \
    "$HOME/Library/pnpm/bin" \
    "$HOME/.krew/bin" \
    "$HOME/.lmstudio/bin" \
    "/Applications/Visual Studio Code.app/Contents/Resources/app/bin"

# Disable greeting
set -g fish_greeting

# Start up integrations
if status is-interactive
    # mise activate fish | source # Package manager
    # fnox activate fish | source # Secrets management
    starship init fish | source # PS1
    zoxide init fish | source # Better cd

    # Load bash colours
    tinty apply base16-catppuccin-mocha
end
