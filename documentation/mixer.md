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

## Outputs without a volume or mute control

Some outputs, such as many HDMI and DisplayPort monitors, have a **fixed
volume** that macOS cannot change. The mixer still lists them, marked `⊘`
with `n/a` and a disabled bar. An output without a software mute shows
`MUTE N/A`. Pressing a key that an output does not support shows a warning
and never changes another output.

## Left/right balance

On outputs that only have a volume per channel, MacMix moves the loudest
channel to the new level and scales the others with it. That keeps a
left/right balance you set in **Audio MIDI Setup**, until you take every
channel to 0%.

## Window size

The layout fits the terminal. Wide windows give each output a wider column.
Medium windows scroll sideways and show arrows for outputs off screen. Narrow
windows show the focused output with a short summary of the rest. A window
too small to use asks you to make it bigger. The footer and help view list
only the keys that work on the focused output.

## Colour

With `NO_COLOR` set, or in a terminal without colour, empty parts of a bar
show as `░`. The focused output gets a heavy frame, so nothing depends on
colour alone.
