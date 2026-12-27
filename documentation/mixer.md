# How the mixer works

Run `macmix` with no arguments to open the mixer. The [README](../README.md#the-mixer)
lists the keys and mouse actions.

## Staying in sync

Changes from the menu bar, the volume keys, or another app appear on their own,
and so do devices you plug in or connect. The mixer also checks for changes on
a timer, in case Core Audio stops sending notices.

## Keys pressed during a change

Keys you press while a change is still being written **wait their turn**. Volume
keys add up, and `m`, `Enter`, or `r` run once the write finishes, on the
output that was focused when you pressed them. You can move focus to another
output while a change is being written. If the write or a device refresh fails,
MacMix shows the error and drops any waiting `m`, `Enter`, or `r`, so press
them again.

Turning the volume up, by key, wheel or drag, also **unmutes** the output, like
the volume keys on a Mac keyboard. Turning it down does not.

If you quit while changes are still waiting, the mixer writes them first and then
closes. Press `q` again to skip the ones that have not started.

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
windows drop the bars and show the focused output in words. A window narrower
than 10 columns asks you to make it bigger. The footer and help view list only
the keys that work on the focused output.

## Colour

With `NO_COLOR` set, or in a terminal without colour, empty parts of a bar
show as `░`. A muted bar is drawn with `▒`, and the focused output has a heavy
frame, so nothing depends on colour alone. The colours follow the terminal's
light or dark background.
