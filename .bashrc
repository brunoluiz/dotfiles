export PATH="$HOME/.local/bin:$HOME/bin:$GOPATH/bin:$PNPM_HOME/bin:$HOME/.krew/bin:$HOME/.lmstudio/bin:/opt/homebrew/bin:/opt/homebrew/sbin:/Applications/Visual Studio Code.app/Contents/Resources/app/bin:$PATH"

eval "$(mise activate bash)"
eval "$(brew shellenv)"
eval "$(starship init bash)"
eval "$(fnox activate bash)"
eval "$(zoxide init bash)"

tinty apply base16-catppuccin-mocha
