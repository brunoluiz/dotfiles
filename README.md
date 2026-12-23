<h1 align="center">
  dotfiles
</h1>

<p align="center">
  Bruno's secret terminal sauces 💾
</p>

This repository contains my workstation configuration. It uses [mise dotfiles](https://mise.jdx.dev/dotfiles.html)
to link files into `$HOME`, and Homebrew to install macOS tools.

## Install

Install [mise](https://mise.jdx.dev/installing-mise.html) and Git first. Clone the repo, trust its mise config, review
the dotfile changes, then apply them and install the Homebrew packages:

```sh
git clone https://github.com/brunoluiz/dotfiles.git ~/.dotfiles
cd ~/.dotfiles
mise trust
mise dot apply --dry-run
mise dot apply
brew bundle --file Brewfile
```

Move or back up conflicting files in `$HOME` before applying; mise will not replace them. Then install the tools
declared in mise with `mise install`.

## Shell environment

Keep shared Bash/Zsh exports and PATH entries in `~/.profile` using POSIX shell syntax.
Both shells load it for login shells (including non-interactive login shells) and
interactive non-login shells. Ordinary non-interactive scripts inherit their parent's
environment; they do not load it themselves.

Fish keeps native exports in `~/.config/fish/conf.d/globals.fish` and PATH setup
in `~/.config/fish/config.fish` to avoid a subprocess bridge at startup.

Shell-specific integrations, aliases, and history settings stay in `~/.bashrc` and
`~/.zshrc`. Bash login shells load `~/.bashrc` through `~/.bash_profile`, but skip
interactive setup when running non-interactively.

If `~/.zprofile` already exists, back it up before applying the managed version.
The shared profile now handles Homebrew initialization.

After applying, some applications need their own setup:
