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

After applying, some applications need their own setup:

- `tmux`: use prefix + I to install plugins
- `vim`: use :PlugInstall to install plugins

## Profiles

Because these files are symbolic linked, you can change between profiles by checking out to a different branch.
An example would be a branch called `work` or a branch that contains specific `vim`/`zsh` configurations for a
certain project.

To make the profile changes easier, run `dotfiles <branch>`.

## References

- <https://github.com/ibraheemdev/modern-unix>
