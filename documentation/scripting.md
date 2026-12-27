# Scripts and hotkeys

## Read the volume

`macmix volume` prints the volume as a bare number, such as `35`. Add `--json`
to a command for the full state:

```console
$ macmix status --json
{
  "name": "External Headphones",
  "uid": "BuiltInHeadphoneOutputDevice",
  "default": true,
  "volume": 35,
  "muted": true,
  "channels": 2
}
```

`macmix list --json` prints an array of the same objects, each with an
`index` that matches the number in `macmix list`.

| Field | Value |
|---|---|
| `index` | The output's number, in `list` only |
| `name` | The output's name |
| `uid` | The output's unique ID, which `use` and `-d` accept |
| `default` | `true` for the default output |
| `volume` | 0 to 100, or `null` when macOS cannot set the volume |
| `muted` | `true` or `false`, or `null` when there is no software mute |
| `channels` | The number of audio channels |

Numbers from `macmix list` can change when you connect or remove a device, so
use a name or a UID in scripts.

## Exit codes

- **0**: the command worked.
- **1**: the change failed, for example on a fixed-volume output.
- **2**: the command line is wrong, such as a typo, a bad level, or an output
  name that fits no output or several.

With `--quiet`, any command that works prints nothing, even `list` and
`volume`, which suits hotkey tools. Errors still print.

## Examples

List the names of every muted output:

```sh
macmix list --json | jq -r '.[] | select(.muted) | .name'
```

Show the volume in the tmux status bar, in `~/.tmux.conf`:

```tmux
set -g status-right '#(macmix volume)%'
```

Add short fish abbreviations, in `~/.config/fish/config.fish`:

```fish
abbr -a vu 'macmix up'
abbr -a vd 'macmix down'
```

## Hotkeys

Hotkey tools such as Hammerspoon, skhd, or Shortcuts don't read your shell's
`PATH`, so give them the full path to the binary. `command -v macmix` prints
it.

In Hammerspoon, for example, with the binary where `go install` puts it by
default (Homebrew uses `/opt/homebrew/bin/macmix` on Apple silicon and
`/usr/local/bin/macmix` on Intel):

```lua
local macmix = os.getenv("HOME") .. "/go/bin/macmix"
hs.hotkey.bind({"ctrl", "alt"}, "up", function() hs.execute(macmix .. " up -q") end)
hs.hotkey.bind({"ctrl", "alt"}, "down", function() hs.execute(macmix .. " down -q") end)
```
