# [MacMix](https://github.com/olujicz/macmix)

MacMix controls your Mac's sound from the terminal. Open it for an
alsamixer-style mixer, or run one command such as `macmix up` or
`macmix use airpods` and get your prompt back. It talks to Core Audio
directly and needs no helper tools.

![The MacMix mixer with four outputs, each with a volume bar. AirPods Pro is focused at 65%, USB Audio Interface is muted, and Studio Display has a fixed volume.](documentation/mixer.png)

```text
$ macmix list
1   PHL 276E8V           fixed volume
2 ● External Headphones  ███████░░░░░░░░░░░░░  35%  muted
3   Mac mini Speakers    ████░░░░░░░░░░░░░░░░  20%
```

## Install

MacMix needs macOS, Go 1.26 or later, and the Xcode Command Line Tools
(`xcode-select --install`). It is built and tested on macOS 27. Go 1.26
itself needs macOS 12 or later; MacMix is untested on versions before 27.

```sh
go install github.com/olujicz/macmix/cmd/macmix@latest
```

Go puts the binary in `$(go env GOPATH)/bin`. Make sure that folder is on
your `PATH`, then check the install:

```sh
macmix --version
```

To build from a clone instead, run `just install`. It puts the binary in
`~/.local/bin`, or in the folder you name with `MACMIX_INSTALL_DIR`. See
[CONTRIBUTING.md](CONTRIBUTING.md) for the toolchain.

## Quick start

```sh
macmix                 # open the mixer
macmix up              # 5% louder
macmix down            # 5% quieter
macmix mute            # mute; unmute turns it back on
macmix use airpods     # play through your AirPods
macmix help            # every command
```

Then [turn on tab completion](#tab-completion) so your shell fills in
commands and output names for you.

## Commands

Every command acts on the **default output**, the one macOS plays sound
through, unless you add `-d` to pick another.

| Command | What it does |
|---|---|
| `macmix up [step]` | Turn the volume up by `step` percent, 5 if you leave it out |
| `macmix down [step]` | Turn the volume down |
| `macmix volume` | Print the volume as a bare number, such as `35` |
| `macmix volume 40` | Set the volume to 40% (`40%` works too) |
| `macmix volume +10` | Change the volume by 10%; `-10` lowers it |
| `macmix volume max` | Set the volume to 100% |
| `macmix mute` | Mute |
| `macmix unmute` | Unmute |
| `macmix toggle` | Mute if sound is on, unmute if it is off |
| `macmix status` | Show the default output, its volume, and whether it is muted |
| `macmix list` | List every output, numbered, with `●` on the default |
| `macmix use <output>` | Make another output the default |
| `macmix completion <shell>` | Print a completion script for `fish`, `zsh`, or `bash` |
| `macmix help` | Show help |
| `macmix version` | Print the version |

Short forms: `st` for `status`, `ls` for `list`, `vol` for `volume`, and
`switch` for `use`. `macmix volume up` and `macmix volume down` work as well.

A few things behave the way the keys on a Mac keyboard do:

- Turning the volume **up unmutes** the output. Turning it down does not.
- `mute` and `unmute` set the state, so running one twice changes nothing.
- The volume stops at 0% and 100%, so `macmix up 50` at 80% gives 100%.

### Naming an output

You can name an output three ways:

- By its **number** from `macmix list`: `macmix use 2`.
- By **any words** from its name, in any case: `macmix use airpods` or
  `macmix use pro speak`. You don't need quotes around several words.
- By its **full name**, or by its unique ID (UID) from `macmix list --json`.

If your words fit more than one output, MacMix lists the ones that match and
changes nothing. Add a word, or use the number. The numbers can change when
you connect or remove a device, so use a name in scripts.

### Changing another output

Add `-d` (or `--device`) to change an output without making it the default:

```sh
macmix volume 30 -d tv      # set the TV to 30% while you keep listening here
macmix mute -d speakers
```

Flags can go anywhere on the line, so `macmix -d tv volume 30` works too.

### Flags

| Flag | What it does |
|---|---|
| `-d`, `--device <output>` | Act on this output instead of the default |
| `-j`, `--json` | Print JSON instead of text |
| `-q`, `--quiet` | Print nothing when the command works |
| `--names` | With `list`: print only the names, one per line |
| `-h`, `--help` | Show help |
| `-v`, `--version` | Print the version |

## Scripts and hotkeys

`macmix volume` prints a bare number, and `--json` prints the full state:

```sh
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
`index` that matches the number in `macmix list`. `volume` and `muted` are
`null` when the output has no software control for them.

Some examples:

```sh
# Names of every muted output
macmix list --json | jq -r '.[] | select(.muted) | .name'

# Volume in a tmux status bar
set -g status-right '#(macmix volume)%'

# Short fish abbreviations
abbr -a vu 'macmix up'
abbr -a vd 'macmix down'
```

The exit status tells a script what happened:

- **0**: the command worked.
- **1**: the change failed, for example on a fixed-volume output.
- **2**: the command line is wrong, such as a typo, a bad level, or an output
  name that fits no output or several.

With `--quiet`, any command that works prints nothing, even `list` and
`volume`, which suits hotkey tools. Errors still print.

Hotkey tools such as Hammerspoon, skhd, or Shortcuts don't read your shell's
`PATH`, so give them the full path to the binary. `command -v macmix` prints
it. In Hammerspoon, for example:

```lua
local macmix = os.getenv("HOME") .. "/.local/bin/macmix"
hs.hotkey.bind({"ctrl", "alt"}, "up", function() hs.execute(macmix .. " up -q") end)
hs.hotkey.bind({"ctrl", "alt"}, "down", function() hs.execute(macmix .. " down -q") end)
```

## Tab completion

Completion fills in commands, flags, and the names of the outputs connected
right now.

```sh
# fish
macmix completion fish > ~/.config/fish/completions/macmix.fish

# zsh: add to ~/.zshrc
autoload -Uz compinit && compinit   # skip if your ~/.zshrc already runs compinit
source <(macmix completion zsh)

# bash: add to ~/.bashrc, or to ~/.bash_profile for the macOS Terminal
eval "$(macmix completion bash)"
```

After you update MacMix, run the fish command again so new commands appear.
The zsh and bash lines load the current script each time a shell starts.

## The mixer

Run `macmix` with no arguments to open the mixer. Each output gets a column
with a volume bar. The focused output has a frame, and the header shows its
level, mute state, and channel count.

### Keys

| Key | Action |
|---|---|
| `↑` `k` `+` `=` | Volume up 5% |
| `↓` `j` `-` `_` | Volume down 5% |
| `Shift+↑` `K` | Volume up 1% |
| `Shift+↓` `J` | Volume down 1% |
| `PgUp` `PgDn` | Volume up or down 25% |
| `Home` `End` | Full volume, or silence |
| `0` to `9` | Set the volume to 0% to 90% |
| `←` `h` `Shift+Tab` | Focus the previous output |
| `→` `l` `Tab` | Focus the next output |
| `d` | Focus the default output |
| `Enter` | Make the focused output the default |
| `m` `Space` | Mute or unmute the focused output |
| `r` | Refresh the list of outputs |
| `?` | Show help |
| `q` `Ctrl+C` | Quit |
| `Esc` | Quit, or close the help view |

### Mouse

- Scroll to change the focused output's volume by 5%.
- Click a column to focus that output.
- Click or drag on the focused output's bar to set the volume directly.

### What the mixer shows

The mixer **stays in sync** with the rest of macOS. Changes from the menu bar,
the volume keys, or another app appear on their own, and so do devices you
plug in or connect. It also checks for changes on a timer, in case Core Audio
stops sending notices.

Keys you press while a change is still being written **wait their turn**. Volume
keys add up, and `m`, `Enter`, or `r` run once the write finishes, on the
output that was focused when you pressed them. You can move focus to another
output while a change is being written. If the write or a device refresh fails,
MacMix shows the error and drops any waiting `m`, `Enter`, or `r`, so press
them again.

Some outputs, such as many HDMI and DisplayPort monitors, have a **fixed
volume** that macOS cannot change. The mixer still lists them, marked `⊘`
with `n/a` and a disabled bar. An output without a software mute shows
`MUTE N/A`. Pressing a key that an output does not support shows a warning
and never changes another output.

On outputs that only have a volume per channel, MacMix moves the loudest
channel to the new level and scales the others with it. That keeps a
left/right balance you set in **Audio MIDI Setup**, until you take every
channel to 0%.

The layout fits the terminal. Wide windows give each output a wider column.
Medium windows scroll sideways and show arrows for outputs off screen. Narrow
windows show the focused output with a short summary of the rest. A window
too small to use asks you to make it bigger. The footer and help view list
only the keys that work on the focused output.

With `NO_COLOR` set, or in a terminal without colour, empty parts of a bar
show as `░`. The focused output gets a heavy frame, so nothing depends on
colour alone.

## Troubleshooting

**"has a fixed volume"** means macOS cannot set that output's volume. This is
common with HDMI and DisplayPort monitors. Use the monitor's own buttons or
menu.

**"cannot be muted from software"** means the output has no mute control that
macOS can reach. Turn the volume down with `macmix volume 0` instead, if the
output allows it.

**"no output matches"** means no connected output has all of your words in its
name. Run `macmix list` to see the exact names. A Bluetooth device only appears
after you connect it in **Control Center** or **System Settings > Bluetooth**.

**"matches …"** means your words fit more than one output. Add a word from the
name you want, or use its number from `macmix list`.

**"command not found"** means the folder with the binary is not on your
`PATH`. Add `$(go env GOPATH)/bin` (for `go install`) or `~/.local/bin` (for
`just install`).

**A hotkey does nothing** usually means the hotkey tool can't find `macmix`.
Use the full path, as in [Scripts and hotkeys](#scripts-and-hotkeys).

## Contributing and security

Read [CONTRIBUTING.md](CONTRIBUTING.md) to build, test, and change MacMix, and
[SECURITY.md](SECURITY.md) to report a security problem.

## License

MacMix is available under the [MIT License](LICENSE).
