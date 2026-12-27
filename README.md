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
[latest release](https://github.com/olujicz/macmix/releases/latest), or
[build from source](documentation/install.md#build-from-source).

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
macmix                         # open the mixer
macmix up                      # 5% louder
macmix down                    # 5% quieter
macmix mute                    # mute; unmute turns it back on
macmix use airpods             # play through your AirPods
macmix volume 30 -d speakers   # set another output without switching to it
macmix help                    # every command
```

[Commands](documentation/commands.md) lists every command and flag, and the ways
to name an output.

## The mixer

Run `macmix` with no arguments to open the mixer. Each output gets a column
with a volume bar. The focused output has a heavy frame, and the line under the
title shows its level, mute state, and channel count.

| Key | Action |
|---|---|
| `↑` `↓` | Volume up or down 5% |
| `←` `→` | Focus another output |
| `Enter` | Make the focused output the default |
| `m` | Mute or unmute the focused output |
| `?` | Show help |
| `q` | Quit |

You can also scroll to change the volume, click a column to focus it, and drag
the bar. The mixer **stays in sync** with the menu bar, the volume keys, and
other apps.

[How the mixer works](documentation/mixer.md) has every key and mouse action,
and covers small windows and terminals without colour.

## Scripts and hotkeys

`macmix volume` prints a bare number, `--json` prints the full state, and the
exit code says whether the command worked:

```sh
macmix list --json | jq -r '.[] | select(.muted) | .name'   # every muted output
```

[Scripts and hotkeys](documentation/scripting.md) has the JSON fields, the exit
codes, and examples for tmux, fish, and Hammerspoon.

## Help

- [Troubleshooting](documentation/troubleshooting.md) explains the error
  messages and common problems.
- [Tab completion](documentation/install.md#tab-completion) covers fish, zsh,
  and bash.

## Contributing and security

Read [CONTRIBUTING.md](CONTRIBUTING.md) to build, test, and change MacMix, and
[SECURITY.md](SECURITY.md) to report a security problem.

## License

MacMix is available under the [MIT License](LICENSE).
