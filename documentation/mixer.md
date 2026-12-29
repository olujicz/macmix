# How the mixer works

Run `macmix` with no arguments to open the mixer. Each output gets a column
with a volume bar. The focused output has a heavy frame, and the line under the
title shows its level, mute state, and channel count.

## Keys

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

## Mouse

- Scroll to change the focused output's volume by 5%.
- Click a column to focus that output.
- Click or drag on the focused output's bar to set the volume directly.

## Staying in sync

Changes from the menu bar, the volume keys, or another app appear on their own,
and so do devices you plug in or connect. The mixer also checks for changes on
a timer, in case Core Audio stops sending notices.

If the focused output disappears, focus moves to another one and the status line
says so. For about a second, volume keys, `m`, `Enter`, scrolling and the bar do
nothing, so a key you were still holding cannot change the new output. Moving
focus yourself ends that at once.

## Keys pressed during a change

Keys you press while a change is still being written **wait their turn**. Volume
keys add up, and `m`, `Enter`, or `r` run once the write finishes, on the
output that was focused when you pressed them. `m` asks for the opposite of the
mute state on screen, even if another app changes it in the meantime. You can move focus to another
output while a change is being written. If the write or a device refresh fails,
MacMix shows the error and drops any waiting `m`, `Enter`, or `r`, so press
them again.

Turning the volume up, by key, wheel or drag, also **unmutes** the output, like
the volume keys on a Mac keyboard. Turning it down does not.

If you quit while changes are still waiting, the mixer writes them first and then
closes. Until then the status line says so, and other keys and the mouse do
nothing. Press `q` again to skip the ones that have not started. If one fails, or
Core Audio does not answer within a second of closing, the mixer prints the error
in your shell and exits with code 1.

## Outputs without a volume or mute control

Some outputs, such as many HDMI and DisplayPort monitors, have a **fixed
volume** that macOS cannot change. The mixer still lists them, marked `fixed`
with a hatched bar. An output without a software mute shows `mute n/a`. Pressing a key that an output does not support shows a warning
and never changes another output.

## Left/right balance

On outputs that only have a volume per channel, MacMix moves the loudest
channel to the new level and scales the others with it. That keeps a
left/right balance you set in **Audio MIDI Setup**, until you take every
channel to 0%.

## Window size

The layout fits the terminal. When not every output fits, the columns scroll
sideways as you move focus, and arrows count the outputs off screen. If the
default output is one of those, the title shows its name and level. Short
windows drop the bars and show the focused output in words, down to a single
row, and so do windows narrower than 10 columns. The bars keep their height as
you move focus. The footer and help view list only the keys that work on the
focused output. A small help view shows the main keys on as few lines as it can.

## Colour

With `NO_COLOR` set, or in a terminal without colour, empty parts of a bar
show as `░`. A muted bar is drawn with `▒`, and the focused output has a heavy
frame, so nothing depends on colour alone. The colours follow the terminal's
light or dark background.
