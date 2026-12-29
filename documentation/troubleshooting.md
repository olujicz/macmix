# Troubleshooting

**"has a fixed volume"** means macOS cannot set that output's volume. This is
common with HDMI and DisplayPort monitors. Use the monitor's own buttons or
menu.

**"cannot be muted from software"** means the output has no mute control that
macOS can reach. Turn the volume down with `macmix volume 0` instead, if the
output allows it.

**"no output matches"** means no connected output has all of your words in its
name. Run `macmix list` to see the exact names. A Bluetooth device only appears
after you connect it in **Control Center** or **System Settings > Bluetooth**.

**"matches …"** means your words fit more than one output. Add a word from the
name you want, or use its number from `macmix list`.

**"The mixer needs a terminal"** means `macmix` ran without a command while its
input or output was a pipe or a file, as in a script. Use a
[command](commands.md) there, such as `macmix status`.

**"command not found"** means the folder with the binary is not on your
`PATH`. Homebrew uses `/opt/homebrew/bin`, and a [source build](install.md#build-from-source)
uses `~/.local/bin`.

**`macmix --version` prints `(devel)` after a Homebrew install** when your shell
finds an older source build first. `which -a macmix` lists every copy. Delete
the one you don't want.

**A hotkey does nothing** usually means the hotkey tool can't find `macmix`.
Use the full path, as in [Hotkeys](scripting.md#hotkeys).
