# MacMix

MacMix is a small alsamixer-inspired output mixer for macOS. It uses the
native Core Audio backend and does not require `audictl`. The TUI is built
with Bubble Tea v2, Bubbles v2, and Lip Gloss v2, including runtime-aware
light and dark terminal styling.

## Build and install

The project uses [`just`](https://just.systems). Run `just` on its own to list
every recipe.

```sh
just install   # build and install into ~/.local/bin
just run       # start the mixer without installing it
just build     # compile into ./bin/macmix
just test      # run the test suite
just check     # fmt, vet, and test — run this before handing off changes
```

Set `MACMIX_INSTALL_DIR` to install somewhere other than `~/.local/bin`.

Once installed, run it with:

```sh
macmix
```

The Go toolchain is pinned in `mise.toml`, so `mise install` provides the
version `go.mod` expects.

## Controls

- `↑` / `↓`, `k` / `j`: adjust the focused output volume in 5% steps
- `⇧↑` / `⇧↓`, `K` / `J`: adjust in 1% steps
- `PgUp` / `PgDn`: adjust the focused output volume in 25% steps
- `Home` / `End`: full volume or silence
- `0`–`9`: set the focused output to 0%–90%
- `←` / `→`, `h` / `l`, `Tab` / `Shift+Tab`: move focus
- `Enter`: make the focused output the default
- `m`: mute or unmute the focused output
- `r`: refresh devices
- `?`: show help
- `q`: quit
- `Esc`: quit, or close the help view

The mouse works too: the wheel adjusts the focused output, and clicking a
column focuses it.

MacMix follows the system: changing the volume from the menu bar or the media
keys, switching the default output, or plugging in headphones updates the
display on its own. It registers Core Audio property listeners for that, and
falls back to polling when a backend cannot provide them.

Fixed-level outputs remain visible and show `n/a` when Core Audio does not
expose software volume control. Volume and mute actions report unavailable
controls without treating them as backend errors. On narrower terminals,
MacMix switches to a focused-output view so every output remains usable.
The bar height adapts to the terminal, growing on a roomy one and shrinking on
a short one. Spare room goes to height rather than width: a terminal cell is
about twice as tall as it is wide, so a wider bar would stop reading as a
vertical slider, and only height adds resolution. When there is not enough
room for a useful bar, MacMix keeps a compact focused-output summary and hides
secondary chrome.
The help view follows the same rule and shows only essential bindings
when space is limited. The selected output is marked by an accent frame and
scale markers, fixed-level outputs are marked with `⊘`, and the footer wraps
without hiding actions on narrower terminals. Switching the default output
shows a short confirmation message. The header includes the live output count,
and the main view keeps the focused output, level, and state visible above the
meters. Status messages pair semantic markers with text so they remain clear
without color. Refreshes and writes show concise contextual operation text, and
the footer and help view only show volume and mute controls available for the
focused output. The mute action is labeled `mute` or `unmute` as appropriate.

Volume bars draw their topmost row as a partial-height block, so a bar row
worth 10% still resolves to 1.25%. Every cell of a live bar is painted with the
track colour, including the part of a cell a partial block does not cover — an
unpainted partial block would let the terminal background show through and tear
a visible gap between the fill and the track above it. A muted bar's partial
row uses the colour its patterned fill blends to, so the top of the fill does
not read as a bright line. Volume changes appear on screen immediately and are coalesced into a
single in-flight Core Audio call, so held keys and wheel scrolling never drop
input; focus movement also stays live while a call is in flight.
