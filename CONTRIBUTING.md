# Contributing to MacMix

Report a bug or suggest a feature in [GitHub
issues](https://github.com/olujicz/macmix/issues/new/choose). Report security
problems privately, as [SECURITY.md](SECURITY.md) describes.

Before you open a pull request, run `just check`. In the description, say what
changed, which tests you ran, and whether the change touches real audio.

## Prerequisites

MacMix targets macOS 15 or later on Apple silicon. You need the Xcode Command
Line Tools, [`just`](https://just.systems/), and the
[Blood](https://github.com/anomalyco/blood) compiler. The
[install guide](documentation/install.md#build-from-source) has the command that
installs Blood. `package.blood` pins its version, and
`just` finds it in `~/.blood/bin` even when that is not on your `PATH`.

Blood is pre-alpha, and its syntax changes between versions. `blood guide`
documents the version you have.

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

Everything is in `src/`:

- `main.blood`: the entry point. It opens the mixer with no arguments and
  hands any arguments to the commands.
- `audio.blood`: device types and the `Backend` service that the mixer and the
  commands use.
- `coreaudio.blood`: the native Core Audio backend and its change
  notifications.
- `cli.blood`: the one-shot commands, such as `macmix up` and `macmix use`,
  and the help text.
- `completion.blood`: the fish, zsh, and bash completion scripts.
- `tui/`: the mixer, split into `state.blood` (what it knows and the calls it
  queues), `draw.blood` (layout, lines, and colours), `input.blood` (keys and
  mouse), and `run.blood` (the running program and its tasks).
- `version.blood`: the version that `macmix version` prints.
- `*_tests.blood`: the tests for the file of the same name. The fake backends
  that the other tests share are in `audio_tests.blood`.

When you change a command, flag, or alias, update `cli_tests.blood`, the help
text, the three completion scripts, and `documentation/commands.md`. When you
change how the mixer works, update its tests and `documentation/mixer.md`. Update
the README too if it shows what you changed.

If users will notice the change, add a line under `Unreleased` in
[CHANGELOG.md](CHANGELOG.md).

## Development checks

```sh
just check
```

This runs the checks CI runs: `blood check` for types and ownership,
`blood lint`, and the tests with the thread sanitizer. Each step also has its
own recipe: `typecheck`, `lint`, and `test-race`.

On pull requests CI runs them on Linux, which skips the tests that call Core
Audio, so run `just check` on a Mac before you push. After a merge to `main`, CI
also runs every test and builds the release binary on a Mac. To do that for a
branch in this repository, run `gh workflow run ci.yml --ref BRANCH`.

For focused work, run the tests whose names contain some text:

```sh
just test -k terminal
```

To move to a newer Blood, change `toolchain` in `package.blood`, run
`blood pkg update`, and update the version in `documentation/install.md` and the
installer commit in `.github/actions/setup-blood/action.yml`.

## Releases

Pushing a version tag starts `.github/workflows/release.yml`. It tests and
builds a binary for Apple silicon, signs and notarizes it, and publishes it as
a GitHub release, with that version's section of `CHANGELOG.md` as the notes.
To try the build locally, without signing, run
`just dist 1.2.3`.

For maintainers:

1. In `CHANGELOG.md`, move the `Unreleased` entries under a new heading, such as
   `## 1.2.3 - 2027-01-31`, and merge that to `main`. The workflow stops if the
   version has no notes. To preview them, run `scripts/release-notes.sh 1.2.3`.

2. Tag a commit on `main` and push the tag:

   ```sh
   git tag v1.2.3
   git push origin v1.2.3
   ```

3. Approve the `release` environment when the workflow asks for it.

4. When the release is published, update `Formula/macmix.rb` in
   [olujicz/homebrew-tap](https://github.com/olujicz/homebrew-tap): put the new
   version in `url`, and the checksum from the release's `.sha256` file in
   `sha256`.

Never replace a published archive. Fix a bad release with a new version.

## Audio and test safety

The normal runtime path uses native Core Audio and must not shell out to
external tools.

The tests use fake backends or only read the real devices, so they never change
your audio. Nothing tests a real volume change automatically: if you touch
`coreaudio.blood`, try it by hand on an output you don't mind changing, and say
so in the pull request.
