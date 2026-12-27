# Contributing to MacMix

Report a bug or suggest a feature in [GitHub
issues](https://github.com/olujicz/macmix/issues/new/choose). Report security
problems privately, as [SECURITY.md](SECURITY.md) describes.

Before you open a pull request, run `just check`. In the description, say what
changed, which tests you ran, and whether the change touches real audio.

## Prerequisites

MacMix targets macOS with CGO enabled and requires the Xcode Command Line
Tools, Go 1.26, [`mise`](https://mise.jdx.dev/), and
[`just`](https://just.systems/). Install the pinned Go toolchain and
golangci-lint with:

```sh
mise install
```

## Build and install

```sh
just install  # build and install to ~/.local/bin/macmix
just build    # build ./bin/macmix
just run      # run without installing; pass arguments, as in: just run list
```

Set `MACMIX_INSTALL_DIR` to install somewhere else:

```sh
MACMIX_INSTALL_DIR=/path/to/bin just install
```

## Code layout

- `cmd/macmix`: the entry point. It opens the mixer with no arguments and
  hands any arguments to `internal/cli`.
- `internal/cli`: the one-shot commands, such as `macmix up` and `macmix use`.
- `internal/audio`: backend-neutral device types and audio interfaces.
- `internal/coreaudio`: the native Core Audio backend and the
  unsupported-platform fallback.
- `internal/tui`: the Bubble Tea mixer: model, input handling, and rendering.

When you change a command, flag, or alias, update the `internal/cli` tests,
the help text in `internal/cli/render.go`, the three completion scripts in
`internal/cli/completion.go`, and the README. When you change how the
mixer works, update its tests, the README, and `documentation/mixer.md`.

## Development checks

Run these commands from the repository root:

```sh
just check
just build
just run
```

`just check` runs everything CI runs: the gofmt check, `go mod tidy -diff`,
`go vet`, golangci-lint (configured in `.golangci.yml`), and the tests with the
race detector. Each step also has its own recipe: `fmt-check`, `tidy-check`,
`vet`, `lint`, and `test-race`. The golangci-lint version is pinned in
`mise.toml` and in `.github/workflows/ci.yml`; change both together.

For focused work, run the smallest relevant package or test, for example:

```sh
go test ./internal/tui -run TestViewFitsConfiguredTerminalBounds
go test ./internal/audio
go test ./internal/coreaudio
```

Format Go sources with `just fmt`. Many lint findings fix themselves with:

```sh
golangci-lint run --fix ./...
```

## Audio and test safety

The normal runtime path uses native Core Audio and must not shell out to
external tools.

The default tests use deterministic backends and do not change real audio.
Tests that exercise live Core Audio are opt-in because they can change the
machine's output volume:

```sh
MACMIX_LIVE_AUDIO=1 just test -run TestCoreAudioNotifiesOnExternalVolumeChange
```

Only use that command when you intend to modify the selected machine's audio
state.
