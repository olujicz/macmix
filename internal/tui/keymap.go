package tui

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2/compat"
)

type keyMap struct {
	VolumeUp         key.Binding
	VolumeDown       key.Binding
	VolumeFineUp     key.Binding
	VolumeFineDown   key.Binding
	VolumeCoarseUp   key.Binding
	VolumeCoarseDown key.Binding
	VolumeMax        key.Binding
	VolumeMin        key.Binding
	SetLevel         key.Binding
	FocusPrevious    key.Binding
	FocusNext        key.Binding
	FocusDefault     key.Binding
	Switch           key.Binding
	Mute             key.Binding
	Refresh          key.Binding
	Help             key.Binding
	Quit             key.Binding
	Escape           key.Binding
}

var defaultKeyMap = keyMap{
	VolumeUp: key.NewBinding(
		key.WithKeys("up", "k", "+", "="),
		key.WithHelp("↑ / k", "volume up"),
	),
	VolumeDown: key.NewBinding(
		key.WithKeys("down", "j", "-", "_"),
		key.WithHelp("↓ / j", "volume down"),
	),
	VolumeFineUp: key.NewBinding(
		key.WithKeys("shift+up", "K"),
		key.WithHelp("⇧↑ / K", "fine up"),
	),
	VolumeFineDown: key.NewBinding(
		key.WithKeys("shift+down", "J"),
		key.WithHelp("⇧↓ / J", "fine down"),
	),
	VolumeCoarseUp: key.NewBinding(
		key.WithKeys("pgup"),
		key.WithHelp("PgUp", "coarse up"),
	),
	VolumeCoarseDown: key.NewBinding(
		key.WithKeys("pgdown"),
		key.WithHelp("PgDn", "coarse down"),
	),
	VolumeMax: key.NewBinding(
		key.WithKeys("home"),
		key.WithHelp("Home", "full volume"),
	),
	VolumeMin: key.NewBinding(
		key.WithKeys("end"),
		key.WithHelp("End", "silence"),
	),
	SetLevel: key.NewBinding(
		key.WithKeys("0", "1", "2", "3", "4", "5", "6", "7", "8", "9"),
		key.WithHelp("0 – 9", "set 0–90%"),
	),
	FocusPrevious: key.NewBinding(
		key.WithKeys("left", "h", "shift+tab"),
		key.WithHelp("← / h", "previous output"),
	),
	FocusNext: key.NewBinding(
		key.WithKeys("right", "l", "tab"),
		key.WithHelp("→ / l", "next output"),
	),
	FocusDefault: key.NewBinding(
		key.WithKeys("d"),
		key.WithHelp("d", "default output"),
	),
	Switch: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("Enter", "switch"),
	),
	Mute: key.NewBinding(
		key.WithKeys("m", "space"),
		key.WithHelp("m", "mute"),
	),
	Refresh: key.NewBinding(
		key.WithKeys("r"),
		key.WithHelp("r", "refresh"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "help"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
	Escape: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("Esc", "close help"),
	),
}

func combinedBinding(label, description string, bindings ...key.Binding) key.Binding {
	keys := make([]string, 0)
	for _, binding := range bindings {
		if !binding.Enabled() {
			continue
		}
		keys = append(keys, binding.Keys()...)
	}
	if len(keys) == 0 {
		return key.NewBinding(key.WithHelp(label, description), key.WithDisabled())
	}
	return key.NewBinding(key.WithKeys(keys...), key.WithHelp(label, description))
}

func (k keyMap) volumeHelp() key.Binding {
	return combinedBinding("↑↓ / k j", "volume", k.VolumeUp, k.VolumeDown)
}

func (k keyMap) focusHelp() key.Binding {
	return combinedBinding("←→ / h l", "focus", k.FocusPrevious, k.FocusNext)
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.volumeHelp(), k.focusHelp(), k.Switch, k.Mute, k.Refresh, k.Help, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.VolumeUp, k.VolumeDown, k.VolumeFineUp, k.VolumeFineDown},
		{k.VolumeCoarseUp, k.VolumeCoarseDown},
		{k.VolumeMax, k.VolumeMin, k.SetLevel},
		{k.FocusPrevious, k.FocusNext, k.FocusDefault, k.Switch},
		{k.Mute, k.Refresh, k.Help, k.Quit},
	}
}

func newHelpStyles() help.Styles {
	styles := help.DefaultStyles(compat.HasDarkBackground)
	styles.ShortKey = keyStyle
	styles.ShortDesc = mutedStyle
	styles.ShortSeparator = mutedStyle
	styles.Ellipsis = mutedStyle
	styles.FullKey = keyStyle
	styles.FullDesc = mutedStyle
	styles.FullSeparator = mutedStyle
	return styles
}

func (m model) activeKeyMap() keyMap {
	k := defaultKeyMap
	device, ok := m.focusedOutput()
	if !ok {
		return k
	}

	if !hasSoftwareVolume(device) {
		for _, binding := range []*key.Binding{
			&k.VolumeUp,
			&k.VolumeDown,
			&k.VolumeFineUp,
			&k.VolumeFineDown,
			&k.VolumeCoarseUp,
			&k.VolumeCoarseDown,
			&k.VolumeMax,
			&k.VolumeMin,
			&k.SetLevel,
		} {
			binding.Unbind()
		}
	}

	if device.Output == nil || device.Output.Muted == nil {
		k.Mute.Unbind()
	} else if *device.Output.Muted {
		k.Mute.SetHelp("m", "unmute")
	}

	return k
}
