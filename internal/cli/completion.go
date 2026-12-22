package cli

import (
	"fmt"
	"strings"
)

// completion prints a tab-completion script. Output names complete live from
// "macmix list --names", so a newly paired device shows up straight away.
func (r *runner) completion(args []string) error {
	if len(args) != 1 {
		return usagef("which shell? Use: macmix completion bash, zsh, or fish")
	}
	var script string
	switch strings.ToLower(args[0]) {
	case "bash":
		script = bashCompletion
	case "zsh":
		script = zshCompletion
	case "fish":
		script = fishCompletion
	default:
		return usagef("no completion for %q. Use bash, zsh, or fish", args[0])
	}
	_, err := fmt.Fprint(r.out, script)
	return err
}

const fishCompletion = `# macmix completion for fish. Install with:
#   macmix completion fish > ~/.config/fish/completions/macmix.fish
complete -c macmix -f

complete -c macmix -n __fish_use_subcommand -a status -d 'Show the current output'
complete -c macmix -n __fish_use_subcommand -a list -d 'List every output'
complete -c macmix -n __fish_use_subcommand -a volume -d 'Print or set the volume'
complete -c macmix -n __fish_use_subcommand -a up -d 'Turn the volume up'
complete -c macmix -n __fish_use_subcommand -a down -d 'Turn the volume down'
complete -c macmix -n __fish_use_subcommand -a mute -d 'Mute the output'
complete -c macmix -n __fish_use_subcommand -a unmute -d 'Unmute the output'
complete -c macmix -n __fish_use_subcommand -a toggle -d 'Toggle mute'
complete -c macmix -n __fish_use_subcommand -a use -d 'Switch to another output'
complete -c macmix -n __fish_use_subcommand -a completion -d 'Print a completion script'
complete -c macmix -n __fish_use_subcommand -a help -d 'Show help'
complete -c macmix -n __fish_use_subcommand -a version -d 'Print the version'

complete -c macmix -n '__fish_seen_subcommand_from use switch' -a '(macmix list --names 2>/dev/null)'
complete -c macmix -n '__fish_seen_subcommand_from volume vol' -a 'up down max'
complete -c macmix -n '__fish_seen_subcommand_from completion' -a 'bash zsh fish'

complete -c macmix -n '__fish_seen_subcommand_from list ls outputs' -l names -d 'Print only the names'
complete -c macmix -s d -l device -x -a '(macmix list --names 2>/dev/null)' -d 'Act on another output'
complete -c macmix -s j -l json -d 'Print JSON'
complete -c macmix -s q -l quiet -d 'Print nothing when it works'
complete -c macmix -s h -l help -d 'Show help'
complete -c macmix -s v -l version -d 'Print the version'
`

const zshCompletion = `#compdef macmix
# macmix completion for zsh. Install with:
#   macmix completion zsh > "${fpath[1]}/_macmix"
# or add to ~/.zshrc, after the line that runs compinit:
#   source <(macmix completion zsh)

_macmix_outputs() {
  local -a outputs
  outputs=("${(@f)$(macmix list --names 2>/dev/null)}")
  compadd -a outputs
}

_macmix() {
  local -a commands
  commands=(
    'status:show the current output'
    'list:list every output'
    'volume:print or set the volume'
    'up:turn the volume up'
    'down:turn the volume down'
    'mute:mute the output'
    'unmute:unmute the output'
    'toggle:toggle mute'
    'use:switch to another output'
    'completion:print a completion script'
    'help:show help'
    'version:print the version'
  )
  local curcontext="$curcontext" state line
  _arguments -C \
    '(-d --device)'{-d,--device}'[act on another output]:output:_macmix_outputs' \
    '(-j --json)'{-j,--json}'[print JSON]' \
    '(-q --quiet)'{-q,--quiet}'[print nothing when it works]' \
    '--names[with list, print only the names]' \
    '(-h --help)'{-h,--help}'[show help]' \
    '(-v --version)'{-v,--version}'[print the version]' \
    '1:command:->command' \
    '*::argument:->argument'
  case $state in
    command) _describe -t commands 'macmix command' commands ;;
    argument)
      case $words[1] in
        use|switch) _macmix_outputs ;;
        volume|vol) compadd up down max ;;
        completion) compadd bash zsh fish ;;
      esac
      ;;
  esac
}

if [ "$funcstack[1]" = "_macmix" ]; then
  _macmix "$@"
else
  compdef _macmix macmix
fi
`

const bashCompletion = `# macmix completion for bash. Add to ~/.bashrc:
#   eval "$(macmix completion bash)"
# The bash 3.2 that comes with macOS cannot load it with source <(...).
_macmix() {
  local cur=${COMP_WORDS[COMP_CWORD]} prev=${COMP_WORDS[COMP_CWORD-1]}
  local IFS=$'\n'
  case $prev in
    -d|--device|use|switch)
      # Output names come from devices, and a Bluetooth name is chosen by
      # whoever owns the device. compgen -W would expand $(...) inside one,
      # so match them by hand and quote what goes back to the line.
      local name
      COMPREPLY=()
      while IFS= read -r name; do
        [[ $name == "$cur"* ]] && COMPREPLY+=("$(printf '%q' "$name")")
      done < <(macmix list --names 2>/dev/null)
      return ;;
    volume|vol)
      COMPREPLY=($(compgen -W $'up\ndown\nmax' -- "$cur"))
      return ;;
    completion)
      COMPREPLY=($(compgen -W $'bash\nzsh\nfish' -- "$cur"))
      return ;;
  esac
  if [[ $cur == -* ]]; then
    case ${COMP_WORDS[1]} in
      list|ls|outputs) COMPREPLY=($(compgen -W '--names' -- "$cur")) ;;
    esac
    COMPREPLY+=($(compgen -W $'--device\n--json\n--quiet\n--help\n--version' -- "$cur"))
  elif [[ $COMP_CWORD -eq 1 ]]; then
    COMPREPLY=($(compgen -W $'status\nlist\nvolume\nup\ndown\nmute\nunmute\ntoggle\nuse\ncompletion\nhelp\nversion' -- "$cur"))
  fi
}
complete -F _macmix macmix
`
