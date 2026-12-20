# Shared aliases from bash files
bash -c "source ~/.bash_aliases.common; alias" | sed -E "s/alias ([^=]+)='(.+)'/abbr -a \1 '\2'/" | source
bash -c "source ~/.bash_aliases.git; alias" | sed -E "s/alias ([^=]+)='(.+)'/abbr -a \1 '\2'/" | source
bash -c "source ~/.bash_aliases.kubectl; alias" | sed -E "s/alias ([^=]+)='(.+)'/abbr -a \1 '\2'/" | source

# Overrides (kept in sync with .bash_aliases.overrides)
abbr -a cd z
abbr -a ls lsd
abbr -a ps procs
abbr -a p 'procs -f'
abbr -a q 'q -d ,'
abbr -a tf tofu
abbr -a vi nvim
abbr -a vim nvim
