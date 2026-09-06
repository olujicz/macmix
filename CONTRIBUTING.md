# Contributing to MacMix

## Prerequisites

MacMix targets macOS with CGO enabled and requires the Xcode Command Line
Tools, Go 1.26, [`mise`](https://mise.jdx.dev/), and
[`just`](https://just.systems/). Install the pinned Go toolchain with:

```sh
mise install
```

## Development checks

Run these commands from the repository root:

```sh
just check
just build
just run
```

For focused work, run the smallest relevant package or test, for example:

```sh
go test ./internal/tui -run TestViewFitsConfiguredTerminalBounds
go test ./internal/audio
go test ./internal/coreaudio
```

Format Go sources with `gofmt` and check formatting with:

```sh
gofmt -w ./cmd ./internal
gofmt -l ./cmd ./internal
```

## Audio and test safety

The normal runtime path uses native Core Audio and must not depend on
`audictl`. Do not add `audictl` as a runtime dependency or compatibility path.

The default tests use deterministic backends and do not change real audio.
Tests that exercise live Core Audio are opt-in because they can change the
machine's output volume:

```sh
MACMIX_LIVE_AUDIO=1 just test -run TestCoreAudioNotifiesOnExternalVolumeChange
```

Only use that command when you intend to modify the selected machine's audio
state.
