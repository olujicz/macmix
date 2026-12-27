# MacMix

[![Latest release](https://img.shields.io/github/v/release/olujicz/macmix)](https://github.com/olujicz/macmix/releases/latest)
[![CI](https://github.com/olujicz/macmix/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/olujicz/macmix/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/github/license/olujicz/macmix)](LICENSE)

MacMix is a terminal audio mixer for macOS. Run `macmix` to open a full-screen
mixer in the style of alsamixer, or change the sound with one command, such as
`macmix up` or `macmix use airpods`.

![The MacMix mixer with four outputs, each with a narrow volume bar. AirPods Pro is focused at 65%, USB Audio Interface is muted, and Studio Display has a fixed volume.](documentation/mixer.png)

- Change the volume, mute, and pick the default output in one mixer.
- Set the volume of any output without switching to it.
- Name an output by part of its name: `airpods` is enough.
- Use it in scripts and hotkeys, with JSON output and clear exit codes.

MacMix controls output devices, such as speakers and headphones. It does not set
the volume of single apps. It talks to Core Audio, the macOS sound system,
directly and needs no helper tools.

## Install

MacMix needs a Mac with Apple silicon and macOS 15 or later. It is built and
tested on macOS 27, and untested on versions before that.

### Homebrew

```sh
brew trust --formula olujicz/tap/macmix   # Homebrew 7 and later
brew install olujicz/tap/macmix
```

This installs a signed and notarized binary, with tab completion for fish, zsh,
and bash. To update, run `brew upgrade macmix`. To uninstall, run
`brew uninstall macmix`.

You can also download the same binary from the
[latest release](https://github.com/olujicz/macmix/releases/latest).

### Build from source

You need the Xcode Command Line Tools (`xcode-select --install`) and the
[Blood](https://github.com/anomalyco/blood) compiler. Install the Blood version
that MacMix uses:

```sh
curl -fsSLO https://raw.githubusercontent.com/anomalyco/blood/v0.0.25/tools/install/install.sh
sh install.sh --version 0.0.25
export PATH="$HOME/.blood/bin:$PATH"
```

Then build MacMix into `~/.local/bin`:

```sh
git clone https://github.com/olujicz/macmix.git
cd macmix
mkdir -p ~/.local/bin
blood build -o ~/.local/bin/macmix
```

Make sure `~/.local/bin` is on your `PATH`, then check the install with
`macmix --version`. A build from source prints `(devel)`.

To update, run `git pull` and the `blood build` command again. To uninstall,
delete the binary.

## Quick start

List your outputs. The `●` marks the default:

```text
$ macmix list
1   MacBook Pro Speakers  █████████░░░░░░░░░░░  45%
2 ● AirPods Pro           █████████████░░░░░░░  65%
3   USB Audio Interface   ██████░░░░░░░░░░░░░░  30%  muted
4   Studio Display        fixed volume
```

Then try a few commands:

```sh
macmix                 # open the mixer
macmix up              # 5% louder
macmix down            # 5% quieter
macmix mute            # mute; unmute turns it back on
macmix use airpods     # play through your AirPods
macmix help            # every command
```

With [tab completion](#tab-completion), your shell fills in commands and output
names for you.

## The mixer

Run `macmix` with no arguments to open the mixer. Each output gets a column
with a volume bar. The focused output has a heavy frame, and the line under the
title shows its level, mute state, and channel count.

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

Turning the volume up unmutes the output, as the `up` command does. If you quit
while a change is still being written, MacMix finishes it first; press `q` again
to skip any that are still waiting.

With the mouse:

- Scroll to change the focused output's volume by 5%.
- Click a column to focus that output.
- Click or drag on the focused output's bar to set the volume directly.

The mixer **stays in sync** with the menu bar, the volume keys, and other apps.
Outputs marked `fixed` have a **fixed volume** that macOS cannot change. This is
common with HDMI and DisplayPort monitors.

[How the mixer works](documentation/mixer.md) covers waiting keys, left/right
balance, small windows, and terminals without colour.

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

## Tab completion

Completion fills in commands, flags, and the names of the outputs connected
right now. Homebrew installs the scripts for you. If completion doesn't work,
[set up Homebrew's completions](https://docs.brew.sh/Shell-Completion) in your
shell.

If you built MacMix from source, turn completion on yourself:

```sh
# fish
macmix completion fish > ~/.config/fish/completions/macmix.fish

# zsh: add to ~/.zshrc
autoload -Uz compinit && compinit   # skip if your ~/.zshrc already runs compinit
source <(macmix completion zsh)

# bash: add to ~/.bashrc, or to ~/.bash_profile for the macOS Terminal
eval "$(macmix completion bash)"
```

After you update a source build, run the fish command again so new commands
appear. The zsh and bash lines load the current script each time a shell starts.

## Scripts and hotkeys

`macmix volume` prints a bare number, `--json` prints the full state, and the
exit code says whether the command worked:

```sh
macmix list --json | jq -r '.[] | select(.muted) | .name'   # every muted output
```

[Scripts and hotkeys](documentation/scripting.md) has the JSON fields, the exit
codes, and examples for tmux, fish, and Hammerspoon.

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
`PATH`. Homebrew uses `/opt/homebrew/bin`, and the source build above uses
`~/.local/bin`.

**`macmix --version` prints `(devel)` after a Homebrew install** when your shell
finds an older source build first. `which -a macmix` lists every copy. Delete
the one you don't want.

**A hotkey does nothing** usually means the hotkey tool can't find `macmix`.
Use the full path, as in [Hotkeys](documentation/scripting.md#hotkeys).

## Contributing and security

Read [CONTRIBUTING.md](CONTRIBUTING.md) to build, test, and change MacMix, and
[SECURITY.md](SECURITY.md) to report a security problem.

## License

MacMix is available under the [MIT License](LICENSE).
