# Commands

Every command acts on the **default output**, the one macOS plays sound
through, unless you add `-d` to pick another.

| Command | What it does |
|---|---|
| `macmix up [step]` | Turn the volume up by `step` percent, 5 if you leave it out |
| `macmix down [step]` | Turn the volume down |
| `macmix volume` | Print the volume as a bare number, such as `35` |
| `macmix volume 40` | Set the volume to 40% (`40%` works too) |
| `macmix volume +10` | Change the volume by 10%; `-10` lowers it |
| `macmix volume max` | Set the volume to 100% |
| `macmix mute` | Mute |
| `macmix unmute` | Unmute |
| `macmix toggle` | Mute if sound is on, unmute if it is off |
| `macmix status` | Show the default output, its volume, and whether it is muted |
| `macmix list` | List every output, numbered, with `●` on the default |
| `macmix use <output>` | Make another output the default |
| `macmix completion <shell>` | Print a completion script for `fish`, `zsh`, or `bash` |
| `macmix help` | Show help |
| `macmix version` | Print the version |

Short forms: `st` for `status`, `ls` for `list`, `vol` for `volume`, and
`switch` for `use`. `macmix volume up` and `macmix volume down` work as well.

A few things behave the way the keys on a Mac keyboard do:

- Turning the volume **up unmutes** the output. Turning it down does not.
- `mute` and `unmute` set the state, so running one twice changes nothing.
- The volume stops at 0% and 100%, so `macmix up 50` at 80% gives 100%.

## Naming an output

You can name an output three ways:

- By its **number** from `macmix list`: `macmix use 2`.
- By **any words** from its name, in any case: `macmix use airpods` or
  `macmix use pro speak`. You don't need quotes around several words.
- By its **full name**, or by its unique ID (UID) from `macmix list --json`.

If your words fit more than one output, MacMix lists the ones that match and
changes nothing. The same goes for a number that is also another output's name
or UID. Add a word, or use the number. The numbers can change when
you connect or remove a device, so use a name in scripts.

## Changing another output

Add `-d` (or `--device`) to change an output without making it the default.
`use` takes one output, so don't combine `macmix use tv` with `-d`:

```sh
macmix volume 30 -d tv      # set the TV to 30% while you keep listening here
macmix mute -d speakers
```

Flags can go anywhere on the line, so `macmix -d tv volume 30` works too.

## Flags

| Flag | What it does |
|---|---|
| `-d`, `--device <output>` | Act on this output instead of the default |
| `-j`, `--json` | Print JSON instead of text |
| `-q`, `--quiet` | Print nothing when the command works |
| `--names` | With `list`: print only the names, one per line |
| `-h`, `--help` | Show help |
| `-v`, `--version` | Print the version |

[Scripts and hotkeys](scripting.md) covers the JSON fields and exit codes.
