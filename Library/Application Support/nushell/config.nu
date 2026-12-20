# nushell configs
$env.config.show_banner = false
$env.config.edit_mode = 'vi'
$env.config.rm.always_trash = true
$env.config.buffer_editor = 'nvim'

# env variables
$env.DEFAULT_USER = (^whoami | str trim)
$env.GOPATH = ($env.HOME | path join 'go')
$env.PNPM_HOME = ($env.HOME | path join 'Library' 'pnpm')
$env.EDITOR = 'nvim'
$env.PAGER = 'bat --style=-numbers'
$env.TERM = 'xterm-256color' # this seems to break k9s colours
$env.HOMEBREW_NO_AUTO_UPDATE = '1'
$env.DOCKER_HOST = $"unix://($env.HOME)/.colima/default/docker.sock"
$env.TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE = "/var/run/docker.sock"
$env.OP_BIOMETRIC_UNLOCK_ENABLED = 1

# PATH (kept in sync with .zshrc and fish conf.d/globals.fish)
$env.PATH = ([
    ($env.HOME | path join '.local' 'bin')
    ($env.HOME | path join 'bin')
    ($env.GOPATH | path join 'bin')
    ($env.PNPM_HOME | path join 'bin')
    ($env.HOME | path join '.krew' 'bin')
    ($env.HOME | path join '.lmstudio' 'bin')
    '/opt/homebrew/bin'
    '/opt/homebrew/sbin'
    '/Applications/Visual Studio Code.app/Contents/Resources/app/bin'
] ++ $env.PATH | uniq)

# terminal colours
tinty apply base16-catppuccin-mocha

# abbreviations
$env.config.abbreviations = {
    xopen: '^open'
    xcat: '^cat'
    xcd: '^cd'

    # General abbreviations.
    cd: 'z'
    cp: 'cp -i'
    dud: 'du -d 1 -h'
    h: 'history'
    cat: 'bat --style=-numbers'
    mv: 'mv -i'
    p: '^procs -f'
    t: 'tail -f'
    ps: 'procs'
    q: "q -d ','"
    tf: 'tofu'
    vi: 'nvim'
    vim: 'nvim'
    g: 'git'

    # Git abbreviations.
    ga: 'git add'
    gaa: 'git add --all'
    gst: 'git status'
    gc: 'git commit --verbose'
    gb: 'git branch'
    gca: 'git commit --verbose --all'
    gco: 'git checkout'
    gcb: 'git checkout -b'
    grb: 'git rebase'
    grba: 'git rebase --abort'
    grbc: 'git rebase --continue'
    grbi: 'git rebase --interactive'
    gm: 'git merge'
    gma: 'git merge --abort'
    gmc: 'git merge --continue'
    gd: 'git diff'
    gp: 'git push'
    gl: 'git pull'
    gpu: 'git push upstream'
    ggp: 'git push origin'

    # Kubernetes abbreviations.
    k: 'kubectl'
    kcx: 'kubectx'
    kns: 'kubens'
    s: 'stern'
    kaf: 'kubectl apply -f'
    keti: 'kubectl exec -t -i'
    kgp: 'kubectl get pods'
    kpf: 'kubectl port-forward'
    kdel: 'kubectl delete'
}
