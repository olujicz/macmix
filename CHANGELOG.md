# Changelog

What changed for users in each MacMix release. The release workflow publishes
each version's section as its GitHub release notes, so keep every bullet on one
line: GitHub shows a line break inside a bullet as a real one.

## Unreleased

## 0.2.1 - 2026-12-29

### Fixed

- Clicking the blank space beside a volume bar no longer changes the volume. It used to jump to that row's level, up to 100%.
- Commands no longer ignore a second output name: `macmix use hdmi -d airpods` is now an error.
- An output whose name or UID is all digits can be selected by it. If the same digits are also another output's list number, the command reports an error.
- Turning up a muted output in the mixer now also unmutes it when an earlier change fails. The volume used to go up while the output stayed silent.
- Tab completion in bash now finishes output names that are quoted or contain escaped characters. Names with a typographic apostrophe also work in the bash 3.2 that comes with macOS.
- Very small terminals now show the name of the focused output.

## 0.2.0 - 2026-12-27

### Added

- A full-screen terminal mixer: change the volume, mute, and pick the default output with the keyboard or mouse.
- One-shot commands, such as `macmix up`, `macmix mute` and `macmix use airpods`, which can target any output by part of its name.
- JSON output and exit codes for scripts and hotkeys.
- Tab completion for fish, zsh and bash.
- A signed and notarized binary for Macs with Apple silicon and macOS 15 or later.
