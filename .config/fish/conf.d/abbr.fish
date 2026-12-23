# Import aliases from the consolidated Bash aliases file.
bash -c "source ~/.bash_aliases; alias" | sed -E "s/alias ([^=]+)='(.*)'/abbr -a \1 '\2'/" | source

# Overrides
abbr -a cd z
abbr -a ls lsd
abbr -a ps procs
abbr -a p 'procs -f'
abbr -a q 'q -d ,'
abbr -a tf tofu
abbr -a vi nvim
abbr -a vim nvim
