# Changelog

What changed for users in each MacMix release. The release workflow publishes
each version's section as its GitHub release notes, so keep every bullet on one
line: GitHub shows a line break inside a bullet as a real one.

## Unreleased

## 0.2.2 - 2026-12-29

### Fixed

- Pressing `m` while the mixer is busy no longer unmutes an output that another app has just muted.
- Quitting the mixer no longer hangs when Core Audio stops answering. It closes after a second and says if the last change may not have been made.
- A change that fails while the mixer is quitting is now printed in your shell, with exit code 1. It used to be lost.
- "Finishing changes…" stays on screen until the mixer closes, and the mouse no longer moves focus in the meantime.
- When the focused output disappears, the mixer says where focus went and ignores volume, mute and switch keys for about a second, so a held key cannot change the new output.
- A failed volume change no longer resets the level shown for other outputs that are still waiting to be changed.
- The help view no longer gets cut off in narrow windows. It now also lists `Space`, `Tab`, `+`, `-` and `Ctrl+C`, and leaves out keys that do nothing when there are no outputs.
- Running `macmix` without a terminal, as in `macmix | cat`, now says why it can't open the mixer. It used to exit with code 1 and no message.
- Volume bars turn red from 95% at every window height. They used to turn red at 94%, or at 81% in a short window.
- The line under the title now says when an output with a fixed volume is muted.
- Windows narrower than 10 columns show the focused output and its level instead of a message to resize. Keys changed the volume there without showing it.
- The volume bars no longer change height or disappear when you move focus in a window about 60 columns wide.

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
