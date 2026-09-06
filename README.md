# [MacMix](https://github.com/olujicz/macmix)

MacMix is a small, alsamixer-inspired terminal mixer for macOS. It lists
audio outputs, lets you adjust volume, mute outputs, and switch the default
output. MacMix talks to native Core Audio directly; `audictl` is not a runtime
dependency.

## Requirements

- macOS with CGO enabled
- Xcode Command Line Tools
- Go 1.26
- [`mise`](https://mise.jdx.dev/) and [`just`](https://just.systems/)

The repository pins the Go toolchain in `mise.toml`. After installing mise,
run:

```sh
mise install
```

## Build, install, and test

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
- `Enter`: make the focused output the default
- `m`: mute or unmute the focused output
- `r`: refresh devices
- `?`: show help
- `q` / `Ctrl+C`: quit
- `Esc`: quit, or close the help view

Mouse controls:

- Mouse wheel up/down: adjust the focused output by 5%
- Left-click a column: focus that output

## Behavior

MacMix refreshes on startup, when you press `r`, after a successful action,
when Core Audio reports a device or setting change, and on a polling tick. If
the backend cannot provide change notifications, polling continues. These
updates include changes made through the menu bar or media keys, default-output
switches, and devices being plugged in. A background refresh waits while an
initial load, queued volume write, or other output action is pending, so it
does not overwrite the optimistic preview. Volume changes are coalesced per
output and focus remains responsive while a write is in flight.

Fixed-level outputs remain visible. Volume and mute availability are
independent: when Core Audio does not expose software volume, MacMix shows the
unavailable volume UI, such as `n/a` and a disabled bar; when it does not
expose mute, the status shows `MUTE N/A`. Each unavailable action shows a
warning instead of silently affecting another output.

The layout adapts to narrow and short terminals. At supported widths, all
outputs remain usable; narrower terminals use a focused-output view and compact
summary, while a terminal below the minimum required width shows a resize
prompt. Bar height adapts to available space, and the help/footer content
wraps or reduces to essential bindings when needed. The selected output gets an
accent frame and scale markers, fixed-level outputs are marked with `⊘`, and
changing the default output shows a short confirmation. The header includes the
live output count, and the focused output's level and state remain visible above
the meters. Status messages use semantic markers as well as text, while the
footer and help view show only controls available for the focused output. The
mute action is labeled `mute` or `unmute` as appropriate.

## Architecture

- `cmd/macmix`: application entry point and program setup.
- `internal/audio`: backend-neutral device types and audio interfaces.
- `internal/coreaudio`: native Darwin/Core Audio backend and unsupported-platform
  fallback.
- `internal/tui`: Bubble Tea model, commands, input handling, and rendering.

## License

MacMix is available under the [MIT License](LICENSE).
