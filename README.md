# [MacMix](https://github.com/olujicz/macmix)

MacMix is a small, alsamixer-inspired terminal mixer for macOS. It lists
audio outputs, lets you adjust volume, mute outputs, and switch the default
output. MacMix talks to Core Audio directly and needs no helper tools.

## Install

MacMix needs macOS, Go 1.26 or later, and the Xcode Command Line Tools
(`xcode-select --install`) for cgo.

```sh
go install github.com/olujicz/macmix/cmd/macmix@latest
```

Then run `macmix` to open the mixer, or `macmix --version` to print the installed version. Make
sure `$(go env GOPATH)/bin` is on your `PATH`.

## Build from source

Development uses [`mise`](https://mise.jdx.dev/) for the pinned Go toolchain
and [`just`](https://just.systems/) for tasks:

```sh
mise install
```

From the repository root:

```sh
just install  # install to ~/.local/bin/macmix
just build    # build ./bin/macmix
just run      # run without installing
just test     # run the test suite
just check    # check formatting, vet, and test
```

Override the install location with `MACMIX_INSTALL_DIR`:

```sh
MACMIX_INSTALL_DIR=/path/to/bin just install
```

Run the installed binary with `macmix` when its install directory is on your
`PATH`, or invoke `~/.local/bin/macmix` directly.

The default test suite does not change the machine's audio state. Live Core
Audio tests are opt-in and can move the real output volume:

```sh
MACMIX_LIVE_AUDIO=1 just test -run TestCoreAudioNotifiesOnExternalVolumeChange
```

## Commands

Run `macmix` with no arguments to open the mixer. Add a command to change
something and exit, which suits shell aliases, scripts, and hotkey tools:

```sh
macmix up                # louder by 5%
macmix down 10           # quieter by 10%
macmix volume            # print the level, for example 35
macmix volume 40         # set 40%
macmix volume +10        # or -10
macmix mute              # also unmute and toggle
macmix status            # the output you are listening to
macmix list              # every output; ● marks the default
macmix use airpods       # switch the default output
```

Name an output by its number from `macmix list` or by any words from its
name, so `macmix use airpods`, `macmix use pro speak`, and `macmix use 2`
all work. A name that fits more than one output asks you to be more specific.

Commands act on the default output. Add `-d` (`--device`) to change
another output without switching to it:

```sh
macmix volume 30 -d tv
```

Turning the volume up also unmutes, like the volume keys on a Mac keyboard.
`mute` and `unmute` set the state rather than flip it, so running one twice
is safe. Short aliases: `st`, `ls`, `vol`, `switch`.

Other flags: `-j` (`--json`) prints JSON for scripts, `-q` (`--quiet`)
prints nothing when the command works, and `macmix help` lists everything.
A mistake in the command line exits with status 2; a Core Audio failure exits
with 1.

Tab completion, including live output names:

```sh
macmix completion fish > ~/.config/fish/completions/macmix.fish
echo 'source <(macmix completion zsh)' >> ~/.zshrc
echo 'source <(macmix completion bash)' >> ~/.bashrc
```

## Controls

Keyboard controls:

- `↑` / `k` / `+` / `=`: volume up by 5%
- `↓` / `j` / `-` / `_`: volume down by 5%
- `Shift+↑` / `K`: fine volume up by 1%
- `Shift+↓` / `J`: fine volume down by 1%
- `PgUp` / `PgDn`: volume up or down by 25%
- `Home` / `End`: set full volume or silence
- `0`–`9`: set volume to 0%–90%
- `←` / `h` / `Shift+Tab`: focus the previous output
- `→` / `l` / `Tab`: focus the next output
- `d`: focus the current default output
- `Enter`: make the focused output the default
- `m` / `Space`: mute or unmute the focused output
- `r`: refresh devices
- `?`: show help
- `q` / `Ctrl+C`: quit
- `Esc`: quit, or close the help view

Mouse controls:

- Mouse wheel up/down: adjust the focused output by 5%
- Left-click an unfocused column: focus that output
- Left-click or drag on the focused output's volume bar: set volume directly

## Behavior

MacMix refreshes on startup, when you press `r`, after a successful action,
when Core Audio reports a device or setting change, and on a polling tick. If
the backend cannot provide change notifications, polling continues. These
updates include changes made through the menu bar or media keys, default-output
switches, and devices being plugged in. A background refresh waits while an
initial load, queued volume write, or other output action is pending, so it
does not overwrite the optimistic preview. Volume changes are coalesced per
output and focus remains responsive while a write is in flight. Pressing `m`,
`Enter`, or `r` during a write queues the action; it runs against the output
that was focused when you pressed it, once the write finishes.

On outputs with per-channel volume only, MacMix moves the loudest channel to
the new level and scales the others with it, so a left/right balance set in
Audio MIDI Setup is kept. Taking every channel to 0% loses that balance.

Fixed-level outputs remain visible. Volume and mute availability are
independent: when Core Audio does not expose software volume, MacMix shows the
unavailable volume UI, such as `n/a` and a disabled bar; when it does not
expose mute, the status shows `MUTE N/A`. Each unavailable action shows a
warning instead of silently affecting another output.

The layout adapts to narrow and short terminals. At supported widths, all
outputs remain usable: wider terminals expand column widths so long names stay
readable and center the mixer stage vertically with a bottom-pinned footer,
medium widths use a horizontal sliding window with overflow indicators, narrower
terminals use a focused-output view and compact summary, while a terminal below
the minimum required width shows a resize prompt. Bar height adapts to available
space, and the help/footer content wraps or reduces to essential bindings when
needed. The selected output gets an accent frame and dim scale markers,
fixed-level outputs are marked with `⊘`, and changing the default output shows a
short confirmation. The header includes the live output count, and the focused
output's level, state, and channel count remain visible above the meters. Status
messages use semantic markers as well as text, while the footer and help view
show only controls available for the focused output. The mute action is labeled
`mute` or `unmute` as appropriate. With `NO_COLOR` set or on a terminal
without colour, empty bar tracks are drawn with `░` and the focused output gets
a heavy frame, so nothing depends on colour alone.

## Architecture

- `cmd/macmix`: application entry point; opens the mixer or runs a command.
- `internal/cli`: one-shot commands such as `macmix up` and `macmix use`.
- `internal/audio`: backend-neutral device types and audio interfaces.
- `internal/coreaudio`: native Darwin/Core Audio backend and unsupported-platform
  fallback.
- `internal/tui`: Bubble Tea model, commands, input handling, and rendering.

## License

MacMix is available under the [MIT License](LICENSE).
