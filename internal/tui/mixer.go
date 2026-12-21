package tui

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/compat"
	"github.com/charmbracelet/x/ansi"
	"github.com/olujicz/macmix/internal/audio"
)

const (
	volumeStep       = 5
	fineVolumeStep   = 1
	coarseVolumeStep = 25
	commandLimit     = 3 * time.Second
	// watchedPollInterval is a safety net behind the backend's change
	// notifications; unwatchedPollInterval is the only source of updates when
	// the backend cannot watch at all.
	watchedPollInterval   = 5 * time.Second
	unwatchedPollInterval = 1 * time.Second
	confirmationDuration  = 1200 * time.Millisecond
	columnWidth           = 18
	// barWidth is fixed. A terminal cell is about twice as tall as it is
	// wide, so a wider bar stops reading as a vertical slider. Spare room is
	// better spent on height, which also buys resolution.
	barWidth = 10
	// barHeight is the default bar and the height a short terminal shrinks
	// from; maxBarHeight is how tall a bar grows on a roomy terminal.
	barHeight    = 10
	maxBarHeight = 16
	// barFillLevels is how many sub-steps a single bar row can show. Eighth
	// blocks give a row worth ten percent a resolution of 1.25%.
	barFillLevels    = 8
	scaleGutterWidth = 4
	minBarHeight     = 3
	amberVolume      = 81
	redVolume        = 95
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#0F766E"), Dark: lipgloss.Color("#8BD5D0")})

	mutedStyle = lipgloss.NewStyle().
			Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#64748B"), Dark: lipgloss.Color("#94A3B8")})

	defaultStyle = lipgloss.NewStyle().
			Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#15803D"), Dark: lipgloss.Color("#4ADE80")})

	focusStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#0369A1"), Dark: lipgloss.Color("#67E8F9")})

	focusFrameStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#0369A1"), Dark: lipgloss.Color("#67E8F9")})

	keyStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#0369A1"), Dark: lipgloss.Color("#67E8F9")})

	barFilledStyle = lipgloss.NewStyle().
			Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#15803D"), Dark: lipgloss.Color("#4ADE80")})

	barAmberStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#B45309"), Dark: lipgloss.Color("#FBBF24")})

	barRedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#B91C1C"), Dark: lipgloss.Color("#F87171")})

	barMutedFilledStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#7C3AED"), Dark: lipgloss.Color("#C084FC")})

	// barTrackColor backs every cell of a live bar. A partial row is drawn as a
	// partial-height block over this colour, so the unfilled part of that cell
	// matches the empty track above it instead of letting the terminal
	// background show through a hole.
	barTrackColor = compat.AdaptiveColor{Light: lipgloss.Color("#E2E8F0"), Dark: lipgloss.Color("#1E293B")}

	// barMutedPartialColor is what barMutedFilledStyle's "▒" resolves to once
	// it is blended 50/50 with barMutedTrackColor behind it. A partial block
	// is solid, so drawing it in the undiluted fill colour would make the
	// topmost row read brighter than the patterned rows below it.
	barMutedPartialStyle = lipgloss.NewStyle().
				Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#B491F5"), Dark: lipgloss.Color("#774AB0")})

	// barMutedTrackColor keeps the muted tint on the unfilled part of a bar.
	barMutedTrackColor = compat.AdaptiveColor{Light: lipgloss.Color("#EDE9FE"), Dark: lipgloss.Color("#2E1065")}

	barTrackStyle = lipgloss.NewStyle().Background(barTrackColor)

	barMutedTrackStyle = lipgloss.NewStyle().Background(barMutedTrackColor)

	barFixedStyle = lipgloss.NewStyle().
			Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#475569"), Dark: lipgloss.Color("#94A3B8")})

	focusSummaryStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#0E7490"), Dark: lipgloss.Color("#67E8F9")})

	barFrameStyle = lipgloss.NewStyle().
			Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#64748B"), Dark: lipgloss.Color("#64748B")})

	mutedStatusStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#7C3AED"), Dark: lipgloss.Color("#C084FC")})

	busyFrameStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#B45309"), Dark: lipgloss.Color("#FBBF24")})

	errorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#B91C1C"), Dark: lipgloss.Color("#F87171")})

	noticeStyle = lipgloss.NewStyle().
			Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#B45309"), Dark: lipgloss.Color("#FBBF24")})

	helpStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(compat.AdaptiveColor{Light: lipgloss.Color("#0369A1"), Dark: lipgloss.Color("#67E8F9")}).
			Padding(1, 2)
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
	Switch: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("Enter", "switch"),
	),
	Mute: key.NewBinding(
		key.WithKeys("m"),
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
		{k.FocusPrevious, k.FocusNext, k.Switch},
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

type statusLevel uint8

const (
	statusNone statusLevel = iota
	statusNotice
	statusWarning
)

type model struct {
	client   audio.Backend
	devices  []audio.Device
	selected int
	width    int
	height   int
	loading  bool
	busyUID  string
	showHelp bool
	err      error
	notice   string
	level    statusLevel
	helpView help.Model
	watching bool
	changes  <-chan struct{}
	// listFailed records that the current error came from a failed device
	// list, so the next successful refresh clears it. Action errors stay until
	// the user acts again; a background poll must not erase them unread.
	listFailed bool
	// queued holds the most recent volume target per output that could not be
	// sent because another backend call was still in flight. Coalescing here
	// keeps held keys and wheel scrolling responsive without racing Core
	// Audio, and keying by output means moving focus mid-flight cannot drop a
	// pending change.
	queued volumeQueue
	// volumeBaselines keeps the last confirmed value for outputs with an
	// optimistic edit, so a failed write can restore the display honestly.
	volumeBaselines map[string]float64
	inFlightVolume  *volumeRequest
}

type volumeRequest struct {
	uid     string
	percent int
}

type volumeQueue []volumeRequest

// push replaces the pending target for an output, or adds one, preserving the
// order in which outputs were first touched.
func (q volumeQueue) push(request volumeRequest) volumeQueue {
	for index := range q {
		if q[index].uid == request.uid {
			q[index].percent = request.percent
			return q
		}
	}
	return append(q, request)
}

func (q volumeQueue) pop() (volumeRequest, volumeQueue, bool) {
	if len(q) == 0 {
		return volumeRequest{}, q, false
	}
	return q[0], q[1:], true
}

type devicesMsg struct {
	devices []audio.Device
	err     error
	status  error
}

type actionMsg struct {
	err    error
	notice string
	volume *volumeRequest
}

type clearNoticeMsg struct {
	notice string
}

// watchStartedMsg carries the result of subscribing to backend changes.
type watchStartedMsg struct {
	changes <-chan struct{}
	err     error
}

// externalChangeMsg reports that the audio configuration changed outside
// MacMix — the menu bar, media keys, or a device coming and going.
type externalChangeMsg struct{}

type watchEndedMsg struct{}

type pollMsg struct{}

func newModel(client audio.Backend) model {
	helpView := help.New()
	helpView.Styles = newHelpStyles()
	return model{client: client, loading: true, helpView: helpView}
}

// NewModel creates the mixer TUI backed by an audio.Backend.
func NewModel(client audio.Backend) tea.Model { return newModel(client) }

func (m *model) clearStatus() {
	m.err = nil
	m.notice = ""
	m.level = statusNone
}

func (m *model) setNotice(message string, level statusLevel) {
	m.err = nil
	m.notice = message
	m.level = level
}

func visibleOutputs(devices []audio.Device) []audio.Device {
	outputs := make([]audio.Device, 0, len(devices))
	for _, device := range devices {
		if device.IsAlive && device.Output != nil {
			outputs = append(outputs, device)
		}
	}
	return outputs
}

func volumePercent(volume *float64) int {
	if volume == nil {
		return -1
	}
	percent := int(math.Round(*volume * 100))
	if percent < 0 {
		return 0
	}
	if percent > 100 {
		return 100
	}
	return percent
}

func adjustedVolume(current, delta int) int {
	result := current + delta
	if result < 0 {
		return 0
	}
	if result > 100 {
		return 100
	}
	return result
}

// verticalBarFill reports how full each bar row is, from 0 to barFillLevels.
func verticalBarFill(percent, height int) []int {
	if height < 1 {
		return nil
	}
	units := 0
	if percent > 0 {
		units = int(math.Round(float64(percent) * float64(height) * barFillLevels / 100))
	}
	if units > height*barFillLevels {
		units = height * barFillLevels
	}

	rows := make([]int, height)
	for index := range rows {
		fromBottom := height - 1 - index
		switch {
		case fromBottom < units/barFillLevels:
			rows[index] = barFillLevels
		case fromBottom == units/barFillLevels:
			rows[index] = units % barFillLevels
		}
	}
	return rows
}

func verticalBar(percent, height int) []bool {
	fills := verticalBarFill(percent, height)
	rows := make([]bool, len(fills))
	for index, fill := range fills {
		rows[index] = fill > 0
	}
	return rows
}

// barPartialGlyphs are the partial-height blocks for fills 1 to
// barFillLevels-1. They fill a cell from its bottom edge upwards.
const barPartialGlyphs = "▁▂▃▄▅▆▇"

// barGlyph returns the glyph for a row at the given fill. A partial glyph
// covers only part of its cell, so it must always be drawn over barTrackColor.
func barGlyph(fill int, muted bool) string {
	if fill >= barFillLevels {
		if muted {
			return "▒"
		}
		return "█"
	}
	return string([]rune(barPartialGlyphs)[fill-1])
}

func volumeBand(percent, row, height int) string {
	if height <= 0 || row < 0 || row >= height {
		return "green"
	}
	if percent < amberVolume {
		return "green"
	}
	filled := int(math.Round(float64(percent) * float64(height) / 100))
	if filled > height {
		filled = height
	}
	topFilled := height - filled
	level := (height - row) * 100 / height
	if row == topFilled {
		level = percent
	}
	switch {
	case level >= redVolume:
		return "red"
	case level >= amberVolume:
		return "amber"
	default:
		return "green"
	}
}

func volumeBarStyle(percent, row, height int) lipgloss.Style {
	switch volumeBand(percent, row, height) {
	case "red":
		return barRedStyle
	case "amber":
		return barAmberStyle
	default:
		return barFilledStyle
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(m.refreshCmd(), m.watchCmd(), m.pollCmd(), func() tea.Msg {
		return tea.RequestBackgroundColor()
	})
}

// watchCmd subscribes to backend change notifications when the backend
// supports them. Watching is optional, so a backend without it is not an
// error — the poll covers that case.
func (m model) watchCmd() tea.Cmd {
	watcher, ok := m.client.(audio.Watcher)
	if !ok {
		return nil
	}
	return func() tea.Msg {
		changes, err := watcher.Watch(context.Background())
		return watchStartedMsg{changes: changes, err: err}
	}
}

func waitForChangeCmd(changes <-chan struct{}) tea.Cmd {
	if changes == nil {
		return nil
	}
	return func() tea.Msg {
		if _, ok := <-changes; !ok {
			return watchEndedMsg{}
		}
		return externalChangeMsg{}
	}
}

func (m model) pollCmd() tea.Cmd {
	interval := unwatchedPollInterval
	if m.watching {
		interval = watchedPollInterval
	}
	return tea.Tick(interval, func(time.Time) tea.Msg { return pollMsg{} })
}

// backgroundRefresh reloads devices only when nothing the user started is
// still in flight, so an external change can never overwrite an optimistic
// preview or drop a queued write.
func (m *model) backgroundRefresh() tea.Cmd {
	if m.loading || len(m.queued) > 0 || m.busyUID != "" {
		return nil
	}
	m.loading = true
	return m.refreshCmd()
}

func (m model) refreshCmd() tea.Cmd {
	return m.refreshCmdWithStatus(nil)
}

func (m model) refreshCmdWithStatus(status error) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), commandLimit)
		defer cancel()
		devices, err := client.List(ctx)
		return devicesMsg{devices: devices, err: err, status: status}
	}
}

func (m model) actionCmd(action func(context.Context) error) tea.Cmd {
	return m.actionCmdWithNotice(action, "")
}

func (m model) actionCmdWithNotice(action func(context.Context) error, notice string) tea.Cmd {
	return m.actionCmdWithVolume(action, notice, nil)
}

func (m model) actionCmdWithVolume(
	action func(context.Context) error, notice string, volume *volumeRequest,
) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), commandLimit)
		defer cancel()
		return actionMsg{err: action(ctx), notice: notice, volume: volume}
	}
}

func (m *model) setDevices(devices []audio.Device) {
	selectedUID := ""
	if m.selected >= 0 && m.selected < len(m.devices) {
		selectedUID = m.devices[m.selected].UID
	}

	m.devices = visibleOutputs(devices)
	if len(m.devices) == 0 {
		m.selected = 0
		return
	}

	for index, device := range m.devices {
		if device.UID == selectedUID {
			m.selected = index
			return
		}
	}

	for index, device := range m.devices {
		if device.IsDefaultOutput {
			m.selected = index
			return
		}
	}
	m.selected = min(m.selected, len(m.devices)-1)
}

func (m model) defaultOutput() (audio.Device, bool) {
	for _, device := range m.devices {
		if device.IsDefaultOutput {
			return device, true
		}
	}
	return audio.Device{}, false
}

func (m model) focusedOutput() (audio.Device, bool) {
	if m.selected < 0 || m.selected >= len(m.devices) {
		return audio.Device{}, false
	}
	return m.devices[m.selected], true
}

func (m *model) moveFocus(delta int) {
	if len(m.devices) == 0 {
		return
	}
	m.selected = (m.selected + delta + len(m.devices)) % len(m.devices)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch message := msg.(type) {
	case tea.BackgroundColorMsg:
		compat.HasDarkBackground = message.IsDark()
		m.helpView.Styles = newHelpStyles()

	case tea.WindowSizeMsg:
		m.width = message.Width
		m.height = message.Height

	case devicesMsg:
		m.loading = false
		m.busyUID = ""
		if message.err == nil {
			if message.status != nil {
				m.err = message.status
			} else if m.listFailed {
				m.err = nil
			}
			m.listFailed = false
			m.setDevices(message.devices)
			m.reapplyPendingVolumes()
			if message.status == nil && m.notice == "" {
				m.level = statusNone
			}
			if cmd := m.dequeueVolume(); cmd != nil {
				return m, cmd
			}
		} else {
			m.err = message.err
			m.listFailed = true
			m.notice = ""
			m.level = statusNone
			if cmd := m.dequeueVolume(); cmd != nil {
				return m, cmd
			}
		}

	case actionMsg:
		m.err = message.err
		if message.err != nil {
			m.restorePendingVolumes()
			if m.inFlightVolume != nil && !m.hasQueuedVolumeFor(m.inFlightVolume.uid) {
				delete(m.volumeBaselines, m.inFlightVolume.uid)
			}
			m.inFlightVolume = nil
			if len(m.queued) == 0 {
				m.volumeBaselines = nil
			}
			m.notice = ""
			m.level = statusNone
			m.loading = true
			m.busyUID = ""
			return m, m.refreshCmdWithStatus(message.err)
		}
		if message.volume != nil {
			m.finishVolumeRequest(*message.volume)
		}
		if message.notice == "" {
			if cmd := m.dequeueVolume(); cmd != nil {
				return m, cmd
			}
		}
		m.notice = message.notice
		m.level = statusNone
		if message.notice != "" {
			m.level = statusNotice
		}
		m.loading = true
		commands := []tea.Cmd{m.refreshCmd()}
		if message.notice != "" {
			notice := message.notice
			commands = append(commands, tea.Tick(confirmationDuration, func(time.Time) tea.Msg {
				return clearNoticeMsg{notice: notice}
			}))
		}
		return m, tea.Batch(commands...)

	case watchStartedMsg:
		// A backend that cannot watch is not a failure; the poll already
		// covers it, so this never reaches the status line.
		if message.err == nil && message.changes != nil {
			m.watching = true
			m.changes = message.changes
			return m, waitForChangeCmd(message.changes)
		}

	case watchEndedMsg:
		// The poll loop is already running and picks up the faster interval
		// on its next tick; starting another would double the refreshes.
		// Refresh once now in case a change slipped through as the watch ended.
		m.watching = false
		m.changes = nil
		return m, m.backgroundRefresh()

	case externalChangeMsg:
		return m, tea.Batch(waitForChangeCmd(m.changes), m.backgroundRefresh())

	case pollMsg:
		return m, tea.Batch(m.pollCmd(), m.backgroundRefresh())

	case clearNoticeMsg:
		if m.notice == message.notice {
			m.notice = ""
			m.level = statusNone
		}

	case tea.KeyPressMsg:
		if key.Matches(message, defaultKeyMap.Quit) {
			return m, tea.Quit
		}
		if m.err != nil || m.notice != "" {
			m.clearStatus()
		}
		if m.showHelp {
			if key.Matches(message, defaultKeyMap.Help, defaultKeyMap.Escape) {
				m.showHelp = false
			}
			return m, nil
		}
		if key.Matches(message, defaultKeyMap.Escape) {
			return m, tea.Quit
		}
		if key.Matches(message, defaultKeyMap.Help) {
			m.showHelp = true
			return m, nil
		}
		if m.loading && len(m.devices) == 0 {
			return m, nil
		}

		// Navigation and volume stay live while a backend call is in flight so
		// held keys are never silently dropped; only actions that would race
		// each other wait for the refresh.
		switch {
		case key.Matches(message, defaultKeyMap.FocusPrevious):
			m.moveFocus(-1)
			return m, nil
		case key.Matches(message, defaultKeyMap.FocusNext):
			m.moveFocus(1)
			return m, nil
		case key.Matches(message, defaultKeyMap.VolumeUp):
			return m, m.adjustFocusedVolume(volumeStep)
		case key.Matches(message, defaultKeyMap.VolumeDown):
			return m, m.adjustFocusedVolume(-volumeStep)
		case key.Matches(message, defaultKeyMap.VolumeFineUp):
			return m, m.adjustFocusedVolume(fineVolumeStep)
		case key.Matches(message, defaultKeyMap.VolumeFineDown):
			return m, m.adjustFocusedVolume(-fineVolumeStep)
		case key.Matches(message, defaultKeyMap.VolumeCoarseUp):
			return m, m.adjustFocusedVolume(coarseVolumeStep)
		case key.Matches(message, defaultKeyMap.VolumeCoarseDown):
			return m, m.adjustFocusedVolume(-coarseVolumeStep)
		case key.Matches(message, defaultKeyMap.VolumeMax):
			return m, m.setFocusedVolume(100)
		case key.Matches(message, defaultKeyMap.VolumeMin):
			return m, m.setFocusedVolume(0)
		case key.Matches(message, defaultKeyMap.SetLevel):
			if percent, ok := levelForKey(message.String()); ok {
				return m, m.setFocusedVolume(percent)
			}
			return m, nil
		}

		if m.loading {
			return m, nil
		}

		switch {
		case key.Matches(message, defaultKeyMap.Refresh):
			m.loading = true
			m.busyUID = ""
			m.clearStatus()
			return m, m.refreshCmd()
		case key.Matches(message, defaultKeyMap.Mute):
			return m, m.toggleFocusedMute()
		case key.Matches(message, defaultKeyMap.Switch):
			return m, m.switchFocusedOutput()
		}

	case tea.MouseWheelMsg:
		if m.showHelp {
			return m, nil
		}
		m.clearStatus()
		switch message.Button {
		case tea.MouseWheelUp:
			return m, m.adjustFocusedVolume(volumeStep)
		case tea.MouseWheelDown:
			return m, m.adjustFocusedVolume(-volumeStep)
		}

	case tea.MouseClickMsg:
		if m.showHelp || message.Button != tea.MouseLeft {
			return m, nil
		}
		if index, ok := m.columnAtPoint(message.X, message.Y); ok {
			m.clearStatus()
			m.selected = index
		}
	}

	return m, nil
}

func levelForKey(value string) (int, bool) {
	if len(value) != 1 || value[0] < '0' || value[0] > '9' {
		return 0, false
	}
	return int(value[0]-'0') * 10, true
}

func (m *model) adjustFocusedVolume(delta int) tea.Cmd {
	return m.applyFocusedVolume(func(current int) int {
		return adjustedVolume(current, delta)
	})
}

func (m *model) setFocusedVolume(target int) tea.Cmd {
	return m.applyFocusedVolume(func(int) int {
		return audio.ClampPercent(target)
	})
}

func (m *model) applyFocusedVolume(next func(current int) int) tea.Cmd {
	device, ok := m.focusedOutput()
	if !ok || device.Output == nil {
		m.setNotice("Volume unavailable for the focused output", statusWarning)
		return nil
	}
	current := volumePercent(device.Output.Volume)
	if current < 0 {
		m.setNotice(fmt.Sprintf("Volume unavailable for %s", device.Name), statusWarning)
		return nil
	}

	target := next(current)
	m.clearStatus()
	if target == current && !m.loading {
		return nil
	}

	// Show the new level immediately so repeated presses stay in step with the
	// keyboard instead of the round trip to Core Audio.
	m.rememberVolumeBaseline(device)
	m.previewFocusedVolume(target)
	m.busyUID = device.UID
	if m.loading {
		m.queued = m.queued.push(volumeRequest{uid: device.UID, percent: target})
		return nil
	}

	m.loading = true
	request := volumeRequest{uid: device.UID, percent: target}
	m.inFlightVolume = &request
	return m.actionCmdWithVolume(func(ctx context.Context) error {
		return m.client.SetVolume(ctx, request.uid, request.percent)
	}, "", &request)
}

// previewFocusedVolume applies an optimistic level to the focused output. The
// next refresh replaces it with whatever Core Audio actually reports.
func (m *model) previewFocusedVolume(percent int) {
	device, ok := m.focusedOutput()
	if !ok || device.Output == nil || device.Output.Volume == nil {
		return
	}
	state := *device.Output
	scalar := float64(percent) / 100
	state.Volume = &scalar
	device.Output = &state
	m.devices[m.selected] = device
}

func (m *model) rememberVolumeBaseline(device audio.Device) {
	if device.Output == nil || device.Output.Volume == nil {
		return
	}
	if m.volumeBaselines == nil {
		m.volumeBaselines = make(map[string]float64)
	}
	if _, ok := m.volumeBaselines[device.UID]; !ok {
		m.volumeBaselines[device.UID] = *device.Output.Volume
	}
}

func (m *model) restorePendingVolumes() {
	for index, device := range m.devices {
		baseline, ok := m.volumeBaselines[device.UID]
		if !ok || device.Output == nil {
			continue
		}
		state := *device.Output
		state.Volume = &baseline
		device.Output = &state
		m.devices[index] = device
	}
}

func (m model) hasQueuedVolumeFor(uid string) bool {
	for _, request := range m.queued {
		if request.uid == uid {
			return true
		}
	}
	return false
}

func (m *model) finishVolumeRequest(request volumeRequest) {
	if m.inFlightVolume != nil && *m.inFlightVolume == request {
		m.inFlightVolume = nil
	}
	if !m.hasQueuedVolumeFor(request.uid) {
		delete(m.volumeBaselines, request.uid)
	}
}

func (m *model) reapplyPendingVolumes() {
	targets := make(map[string]int)
	if m.inFlightVolume != nil {
		targets[m.inFlightVolume.uid] = m.inFlightVolume.percent
	}
	for _, request := range m.queued {
		targets[request.uid] = request.percent
	}
	for index, device := range m.devices {
		target, ok := targets[device.UID]
		if !ok || device.Output == nil || device.Output.Volume == nil {
			continue
		}
		state := *device.Output
		scalar := float64(target) / 100
		state.Volume = &scalar
		device.Output = &state
		m.devices[index] = device
	}
}

// dequeueVolume sends the latest coalesced volume target, if any, so only one
// SetVolume call is ever in flight.
func (m *model) dequeueVolume() tea.Cmd {
	request, remaining, ok := m.queued.pop()
	if !ok {
		return nil
	}
	m.queued = remaining
	m.loading = true
	m.busyUID = request.uid
	m.inFlightVolume = &request
	return m.actionCmdWithVolume(func(ctx context.Context) error {
		return m.client.SetVolume(ctx, request.uid, request.percent)
	}, "", &request)
}

func (m *model) toggleFocusedMute() tea.Cmd {
	device, ok := m.focusedOutput()
	if !ok || device.Output == nil || device.Output.Muted == nil {
		name := device.Name
		if !ok || name == "" {
			name = "the focused output"
		}
		m.setNotice(fmt.Sprintf("Mute unavailable for %s", name), statusWarning)
		return nil
	}
	m.loading = true
	m.busyUID = device.UID
	m.clearStatus()
	uid := device.UID
	return m.actionCmd(func(ctx context.Context) error {
		return m.client.ToggleMute(ctx, uid)
	})
}

func (m *model) switchFocusedOutput() tea.Cmd {
	device, ok := m.focusedOutput()
	if !ok {
		m.setNotice("No output is focused", statusWarning)
		return nil
	}
	m.loading = true
	m.busyUID = device.UID
	m.clearStatus()
	uid := device.UID
	confirmation := fmt.Sprintf("Default output: %s", device.Name)
	return m.actionCmdWithNotice(func(ctx context.Context) error {
		return m.client.SetDefaultOutput(ctx, uid)
	}, confirmation)
}

func (m model) View() tea.View {
	if m.height > 0 && m.height < 8 {
		if m.showHelp {
			return m.renderMinimalHelpView()
		}
		return m.renderMinimalView()
	}

	var builder strings.Builder

	builder.WriteString(centerBlock(m.renderHeader(), m.width))
	builder.WriteString("\n")
	builder.WriteString(m.renderDivider())
	if len(m.devices) > 0 && !m.compactLayout() && !m.terminalTooNarrow() {
		builder.WriteString("\n")
		builder.WriteString(centerBlock(m.renderFocusSummary(), m.width))
	}
	builder.WriteString("\n\n")

	if m.showHelp {
		builder.WriteString(centerBlock(m.renderHelp(), m.width))
		builder.WriteString("\n\n")
		builder.WriteString(centerBlock(m.renderHelpFooter(), m.width))
		return m.renderView(builder.String())
	}

	mainContent := ""
	if m.loading && len(m.devices) == 0 {
		mainContent = "Loading audio devices…"
	} else if len(m.devices) == 0 {
		mainContent = "No live output devices found."
	} else if m.compactLayout() {
		mainContent = m.renderCompactTerminal()
	} else if m.terminalTooNarrow() {
		mainContent = m.renderNarrowTerminal()
	} else {
		mainContent = m.renderColumns()
	}
	builder.WriteString(centerBlock(truncateBlock(mainContent, m.width), m.width))

	builder.WriteString("\n")
	builder.WriteString(centerBlock(m.renderStatusLine(), m.width))

	builder.WriteString("\n\n")
	builder.WriteString(centerBlock(m.renderFooter(), m.width))
	return m.renderView(builder.String())
}

func (m model) renderView(content string) tea.View {
	view := tea.NewView(content)
	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion
	view.ReportFocus = true
	view.KeyboardEnhancements.ReportEventTypes = true
	view.WindowTitle = "MacMix"
	return view
}

func (m model) appendBoundedLines(lines *[]string, content string) {
	for _, line := range strings.Split(content, "\n") {
		if m.height > 0 && len(*lines) >= m.height {
			return
		}
		if m.width > 0 {
			line = truncate(line, m.width)
		}
		*lines = append(*lines, line)
	}
}

func centerBlock(content string, width int) string {
	if content == "" || width <= 0 {
		return content
	}

	lines := strings.Split(content, "\n")
	blockWidth := 0
	for _, line := range lines {
		blockWidth = max(blockWidth, lipgloss.Width(line))
	}
	if blockWidth >= width {
		return content
	}

	leftPadding := (width - blockWidth) / 2
	prefix := strings.Repeat(" ", leftPadding)
	for index := range lines {
		lines[index] = prefix + lines[index]
	}
	return strings.Join(lines, "\n")
}

func truncateBlock(content string, width int) string {
	if content == "" || width <= 0 {
		return content
	}
	lines := strings.Split(content, "\n")
	for index := range lines {
		lines[index] = truncate(lines[index], width)
	}
	return strings.Join(lines, "\n")
}

func (m model) renderMinimalView() tea.View {
	lines := make([]string, 0, m.height)
	m.appendBoundedLines(&lines, centerBlock(m.renderHeader(), m.width))
	if m.height >= 2 {
		m.appendBoundedLines(&lines, m.renderDivider())
	}

	if m.height >= 3 {
		if len(m.devices) > 0 {
			compact := strings.Split(centerBlock(m.renderCompactTerminal(), m.width), "\n")
			if m.height >= 5 {
				m.appendBoundedLines(&lines, compact[0])
			}
			m.appendBoundedLines(&lines, compact[len(compact)-1])
		} else if m.loading {
			m.appendBoundedLines(&lines, "Loading audio devices…")
		} else {
			m.appendBoundedLines(&lines, "No live output devices found.")
		}
	}
	if m.height >= 6 && (m.err != nil || m.notice != "") {
		m.appendBoundedLines(&lines, m.renderStatusLine())
	}
	if m.height >= 7 {
		m.appendBoundedLines(&lines, centerBlock(m.renderFooter(), m.width))
	}

	return m.renderView(strings.Join(lines, "\n"))
}

func (m model) renderMinimalHelpView() tea.View {
	lines := make([]string, 0, m.height)
	k := m.activeKeyMap()
	add := func(content string) {
		if m.width > 0 {
			content = truncate(content, m.width)
		}
		lines = append(lines, mutedStyle.Render(centerBlock(content, m.width)))
	}

	add("? close help · q quit")
	if m.height >= 2 {
		add(strings.Repeat("─", max(m.width, 1)))
	}
	if m.height >= 3 {
		actions := []string{"←→ focus", "Enter switch"}
		if k.VolumeUp.Enabled() {
			actions = append([]string{"↑↓ volume"}, actions...)
		}
		add(strings.Join(actions, " · "))
	}
	if m.height >= 4 {
		actions := []string{"r refresh", "Esc close"}
		if k.Mute.Enabled() {
			actions = append([]string{k.Mute.Help().Key + " " + k.Mute.Help().Desc}, actions...)
		}
		add(strings.Join(actions, " · "))
	}

	return m.renderView(strings.Join(lines, "\n"))
}

func renderActionStatus(err error) string {
	if err == nil {
		return ""
	}
	return errorStyle.Render("Error: " + err.Error())
}

func (m model) renderStatusLine() string {
	if m.err != nil {
		message := "× Error: " + m.err.Error()
		if m.width > 0 {
			message = truncate(message, m.width)
		}
		return errorStyle.Render(message)
	}
	if m.notice == "" {
		if m.loading && len(m.devices) > 0 {
			return m.renderOperationStatus()
		}
		return " "
	}

	message := "✓ " + m.notice
	style := defaultStyle
	if m.level == statusWarning {
		message = "! " + m.notice
		style = noticeStyle
	}
	if m.width > 0 {
		message = truncate(message, m.width)
	}
	return style.Render(message)
}

func (m model) renderOperationStatus() string {
	message := "Refreshing audio devices…"
	if m.busyUID != "" {
		message = "Saving audio changes…"
	}
	content := mutedStyle.Render(message)
	if m.width > 0 {
		content = truncate(content, m.width)
	}
	return content
}

func (m model) renderFocusSummary() string {
	device, ok := m.focusedOutput()
	if !ok {
		return mutedStyle.Render("No focused output")
	}

	percent := "n/a"
	state := "FIXED"
	stateStyle := barFixedStyle
	if device.Output != nil && device.Output.Volume != nil {
		percent = fmt.Sprintf("%d%%", volumePercent(device.Output.Volume))
		state = "READY"
		stateStyle = defaultStyle
		if device.Output.Muted == nil {
			state = "MUTE N/A"
			stateStyle = barFixedStyle
		} else if *device.Output.Muted {
			state = "MUTED"
			stateStyle = mutedStatusStyle
		}
	}
	if m.busyUID == device.UID {
		state = "SAVING…"
		stateStyle = busyFrameStyle
	}

	separator := mutedStyle.Render("  ·  ")
	percentText := defaultStyle.Render(percent)
	stateText := stateStyle.Render(state)
	defaultText := ""
	if device.IsDefaultOutput {
		defaultText = separator + defaultStyle.Render("DEFAULT")
	}
	nameWidth := lipgloss.Width(deviceDisplayName(device))
	if m.width > 0 {
		nameWidth = m.width - (lipgloss.Width("FOCUSED") + lipgloss.Width(separator) +
			lipgloss.Width(separator) + lipgloss.Width(percent) +
			lipgloss.Width(separator) + lipgloss.Width(state) + lipgloss.Width(defaultText))
	}
	name := truncateDeviceName(deviceDisplayName(device), nameWidth)
	if name == "" {
		name = "output"
	}

	content := focusSummaryStyle.Render("FOCUSED") + separator + focusStyle.Render(name) +
		separator + percentText + separator + stateText + defaultText
	if m.width > 0 {
		content = truncate(content, m.width)
	}
	return content
}

func (m model) helpModel(width int, showAll bool) help.Model {
	helpView := m.helpView
	if helpView.ShortSeparator == "" {
		helpView = help.New()
		helpView.Styles = newHelpStyles()
	}
	if width < 0 {
		width = 0
	}
	helpView.SetWidth(width)
	helpView.ShowAll = showAll
	return helpView
}

func (m model) renderHelp() string {
	// The help overlay has a fixed amount of chrome around it. On a short
	// terminal, keep the overlay useful and bounded instead of letting the
	// full keymap push the footer below the viewport.
	if m.height > 0 && m.height < 16 {
		content := "? close · q quit"
		if m.height <= 10 || (m.width > 0 && m.width < 7) {
			if m.width > 0 {
				content = truncate(content, m.width)
			}
			return mutedStyle.Render(content)
		}
		content = truncate(content, m.width-6)
		return helpStyle.Render(content)
	}

	width := m.width - 6
	mouseHint := "Mouse  wheel adjusts volume · click focuses an output"
	if !m.activeKeyMap().VolumeUp.Enabled() {
		mouseHint = "Mouse  click focuses an output"
	}
	content := strings.Join([]string{
		titleStyle.Render("Keyboard shortcuts"),
		"",
		m.renderShortcutGroups(width),
		"",
		mutedStyle.Render(truncate(mouseHint, width)),
	}, "\n")
	return helpStyle.Render(content)
}

// renderShortcutGroups lays the central key map out as columns, wrapping onto
// further rows once a row would overflow. The help widget ellipsizes anything
// that does not fit on one row, which silently hides whole groups of bindings.
func (m model) renderShortcutGroups(width int) string {
	// Measure with an unbounded help model so the widget's own truncation
	// cannot mask an overflowing row.
	measure := m.helpModel(0, true)
	groups := m.activeKeyMap().FullHelp()

	rows := make([]string, 0, len(groups))
	row := make([][]key.Binding, 0, len(groups))
	flush := func() {
		if len(row) > 0 {
			rows = append(rows, measure.FullHelpView(row))
			row = row[:0]
		}
	}
	for _, group := range groups {
		candidate := append(append([][]key.Binding{}, row...), group)
		if width > 0 && len(row) > 0 && lipgloss.Width(measure.FullHelpView(candidate)) > width {
			flush()
		}
		row = append(row, group)
	}
	flush()
	return strings.Join(rows, "\n")
}

func (m model) renderHelpFooter() string {
	k := m.activeKeyMap()
	content := k.Help.Help().Key + " / " + k.Escape.Help().Key +
		" close help  " + k.Quit.Help().Key + " quit"
	if m.width > 0 {
		content = truncate(content, m.width)
	}
	return keyStyle.Render(content)
}

func (m model) minimumWidthFor(deviceCount int) int {
	if deviceCount <= 0 {
		return 0
	}
	return deviceCount*(barWidth+4) + 2*(deviceCount-1)
}

func (m model) terminalTooNarrow() bool {
	return m.width > 0 && len(m.devices) > 0 && m.width < m.minimumWidthFor(len(m.devices))
}

func (m model) minimumHeightFor(barRows int) int {
	if barRows < minBarHeight {
		barRows = minBarHeight
	}
	overhead := 10 + m.footerLineCount() - 1
	if m.terminalTooNarrow() || m.hasFocusSummary() {
		overhead++
	}
	return overhead + barRows
}

func (m model) footerLineCount() int {
	count := len(strings.Split(m.renderFooter(), "\n"))
	if count < 1 {
		return 1
	}
	return count
}

func (m model) compactLayout() bool {
	return m.height > 0 && len(m.devices) > 0 && m.height < m.minimumHeightFor(minBarHeight)
}

func (m model) barHeightForLayout() int {
	if m.height <= 0 {
		return barHeight
	}
	available := m.height - (10 + m.footerLineCount() - 1)
	if m.terminalTooNarrow() || m.hasFocusSummary() {
		available--
	}
	if available < minBarHeight {
		return minBarHeight
	}
	return min(maxBarHeight, available)
}

func (m model) hasFocusSummary() bool {
	return len(m.devices) > 0 && !m.terminalTooNarrow()
}

func (m model) renderNarrowTerminal() string {
	if m.width > 0 && m.width < m.minimumWidthFor(1) {
		message := fmt.Sprintf("Resize terminal — mixer needs %d columns", m.minimumWidthFor(1))
		return mutedStyle.Render(truncate(message, m.width))
	}

	device, ok := m.focusedOutput()
	if !ok {
		return mutedStyle.Render("No focused output")
	}
	columnWidth := columnWidth
	if m.width > 0 && m.width < columnWidth {
		columnWidth = m.width
	}
	barRows := m.barHeightForLayout()
	position := fmt.Sprintf("Output %d/%d · ←/→ select", m.selected+1, len(m.devices))
	return strings.Join([]string{
		mutedStyle.Render(truncate(position, m.width)),
		m.renderDeviceColumnsAtHeight([]audio.Device{device}, 0, columnWidth, barRows),
	}, "\n")
}

func (m model) renderCompactTerminal() string {
	device, ok := m.focusedOutput()
	if !ok {
		return mutedStyle.Render("No focused output")
	}
	percent := "n/a"
	if device.Output != nil {
		if value := volumePercent(device.Output.Volume); value >= 0 {
			percent = fmt.Sprintf("%d%%", value)
		}
	}
	position := fmt.Sprintf("Output %d/%d · ←/→", m.selected+1, len(m.devices))
	name := deviceDisplayName(device)
	summary := name + " · " + percent
	if m.width > 0 {
		position = truncate(position, m.width)
		nameWidth := m.width - lipgloss.Width(" · "+percent)
		if nameWidth < 1 {
			summary = truncate(summary, m.width)
		} else {
			summary = truncateDeviceName(name, nameWidth) + " · " + percent
		}
	}
	return strings.Join([]string{
		mutedStyle.Render(position),
		focusStyle.Render(summary),
	}, "\n")
}

func (m model) renderHeader() string {
	if m.width > 0 && m.width < m.minimumWidthFor(1) {
		return titleStyle.Render(truncate(" MACMIX  │  terminal too narrow", m.width))
	}

	device, ok := m.defaultOutput()
	name := "unavailable"
	percent := "n/a"
	mutedState := "mute n/a"
	if ok {
		name = deviceDisplayName(device)
		if device.Output != nil {
			if value := volumePercent(device.Output.Volume); value >= 0 {
				percent = fmt.Sprintf("%d%%", value)
			}
			if device.Output.Muted != nil {
				mutedState = "unmuted"
				if *device.Output.Muted {
					mutedState = "muted"
				}
			}
		}
	}

	label := "DEFAULT:"
	countLabel := fmt.Sprintf("%d OUTPUTS", len(m.devices))
	if len(m.devices) == 1 {
		countLabel = "1 OUTPUT"
	}
	prefix := " MACMIX  │  " + countLabel + "  │  DEFAULT: "
	suffix := "  │  " + percent + "  " + mutedState

	nameStyle := defaultStyle
	if !ok {
		nameStyle = mutedStyle
	}
	stateStyle := mutedStyle
	if mutedState == "unmuted" {
		stateStyle = defaultStyle
	} else if mutedState == "muted" {
		stateStyle = mutedStatusStyle
	}

	if m.width > 0 {
		nameWidth := m.width - lipgloss.Width(prefix) - lipgloss.Width(suffix)
		if nameWidth < 4 || lipgloss.Width(prefix)+nameWidth+lipgloss.Width(suffix) > m.width {
			label = "DEF:"
			prefix = " MACMIX  │  " + countLabel + "  │  DEF: "
			nameWidth = m.width - lipgloss.Width(prefix) - lipgloss.Width(suffix)
		}
		if nameWidth < 4 {
			compact := fmt.Sprintf(" MACMIX │ %s %s", percent, mutedState)
			return titleStyle.Render(truncate(compact, m.width))
		}
		name = truncateDeviceName(name, nameWidth)
	}

	return titleStyle.Render(" MACMIX ") +
		mutedStyle.Render("│") +
		"  " + mutedStyle.Render(countLabel) +
		"  " + mutedStyle.Render("│") +
		"  " + mutedStyle.Render(label) + " " + nameStyle.Render(name) +
		"  " + mutedStyle.Render("│") +
		"  " + defaultStyle.Render(percent) + "  " + stateStyle.Render(mutedState)
}

func (m model) renderDivider() string {
	width := m.width
	if width <= 0 {
		width = lipgloss.Width(m.renderHeader())
	}
	if width < 1 {
		width = 1
	}
	return mutedStyle.Render(strings.Repeat("─", width))
}

func (m model) renderFooter() string {
	k := m.activeKeyMap()
	if m.width <= 0 || (m.width >= 90 && !m.hasContextualFooter()) {
		return m.helpModel(m.width, false).View(k)
	}

	compact := m.width < 30
	items := m.contextualFooterItems(compact)
	return wrapFooterItems(items, m.width)
}

func (m model) hasContextualFooter() bool {
	device, ok := m.focusedOutput()
	return ok && (!hasSoftwareVolume(device) || device.Output.Muted == nil)
}

func (m model) contextualFooterItems(compact bool) []footerItem {
	return footerItems(m.activeKeyMap(), compact)
}

type footerItem struct {
	label       string
	description string
}

func footerItems(k keyMap, compact bool) []footerItem {
	bindings := []key.Binding{
		k.volumeHelp(),
		k.focusHelp(),
		k.Switch,
		k.Mute,
		k.Refresh,
		k.Help,
		k.Quit,
	}
	items := make([]footerItem, 0, len(bindings))
	for _, binding := range bindings {
		if !binding.Enabled() {
			continue
		}
		help := binding.Help()
		label := help.Key
		description := help.Desc
		if compact {
			label = compactKeyLabel(label)
			description = ""
		}
		items = append(items, footerItem{label: label, description: description})
	}
	return items
}

func compactKeyLabel(label string) string {
	if index := strings.IndexByte(label, ' '); index >= 0 {
		return label[:index]
	}
	return label
}

func wrapFooterItems(items []footerItem, width int) string {
	if width <= 0 {
		return ""
	}

	separator := mutedStyle.Render(" • ")
	separatorWidth := lipgloss.Width(separator)
	lines := make([]string, 0, len(items))
	current := ""
	currentWidth := 0
	for _, item := range items {
		text := keyStyle.Render(item.label)
		if item.description != "" {
			text += " " + mutedStyle.Render(item.description)
		}
		textWidth := lipgloss.Width(text)
		if current != "" && currentWidth+separatorWidth+textWidth > width {
			lines = append(lines, current)
			current = ""
			currentWidth = 0
		}
		if current == "" {
			current = text
			currentWidth = textWidth
		} else {
			current += separator + text
			currentWidth += separatorWidth + textWidth
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return strings.Join(lines, "\n")
}

type statusToken struct {
	label string
	style lipgloss.Style
}

func renderStatusTokensAtOffset(tokens []statusToken, width, offset int) string {
	if width <= 0 {
		return ""
	}
	labels := make([]string, 0, len(tokens))
	for _, token := range tokens {
		labels = append(labels, token.label)
	}
	labelText := strings.Join(labels, " ")
	if lipgloss.Width(labelText) > width {
		for index := range tokens {
			switch tokens[index].label {
			case "DEFAULT":
				tokens[index].label = "DEF"
			case "FIXED":
				tokens[index].label = "FIX"
			case "MUTED":
				tokens[index].label = "MUTE"
			}
		}
		labels = labels[:0]
		for _, token := range tokens {
			labels = append(labels, token.label)
		}
		labelText = strings.Join(labels, " ")
	}
	if lipgloss.Width(labelText) > width {
		return centerWithOffset(truncate(labelText, width), width, offset)
	}

	parts := make([]string, 0, len(tokens))
	for _, token := range tokens {
		parts = append(parts, token.style.Render(token.label))
	}
	return centerWithOffset(strings.Join(parts, " "), width, offset)
}

func renderStatusRows(device audio.Device, width int) (role, state string) {
	return renderStatusRowsAtOffset(device, width, 0)
}

func renderStatusRowsAtOffset(device audio.Device, width, offset int) (role, state string) {
	roleTokens := make([]statusToken, 0, 2)
	if device.IsDefaultOutput {
		roleTokens = append(roleTokens, statusToken{label: "DEFAULT", style: defaultStyle})
	}
	if device.Output == nil || device.Output.Volume == nil {
		roleTokens = append(roleTokens, statusToken{label: "FIXED", style: barFixedStyle})
	}

	stateTokens := make([]statusToken, 0, 1)
	if device.Output == nil || device.Output.Muted == nil {
		stateTokens = append(stateTokens, statusToken{label: "MUTE N/A", style: barFixedStyle})
	} else if *device.Output.Muted {
		stateTokens = append(stateTokens, statusToken{label: "MUTED", style: mutedStatusStyle})
	}

	return renderStatusTokensAtOffset(roleTokens, width, offset), renderStatusTokensAtOffset(stateTokens, width, offset)
}

func hasSoftwareVolume(device audio.Device) bool {
	return device.Output != nil && device.Output.Volume != nil
}

func deviceDisplayName(device audio.Device) string {
	if !hasSoftwareVolume(device) {
		return "⊘ " + device.Name
	}
	return device.Name
}

// truncateDeviceName keeps both ends of a name so similar devices stay
// distinguishable. It measures in cells, so a wide-character name cannot
// overflow its column.
func truncateDeviceName(value string, width int) string {
	if width <= 0 {
		return ""
	}
	total := ansi.StringWidth(value)
	if total <= width {
		return value
	}
	if width <= 3 {
		return truncate(value, width)
	}

	remaining := width - 1
	left := (remaining + 1) / 2
	right := remaining - left
	head := ansi.Truncate(value, left, "")
	tail := ansi.TruncateLeft(value, total-right, "")
	return head + "…" + tail
}

func scaleMarker(row, height int) string {
	switch row {
	case 0:
		return "100"
	case height - 1:
		return "  0"
	case (height - 1) / 2:
		return " 50"
	default:
		return "   "
	}
}

func (m model) renderColumns() string {
	return m.renderDeviceColumnsAtHeight(m.devices, m.selected, m.columnWidthFor(len(m.devices)), m.barHeightForLayout())
}

func (m model) renderDeviceColumns(devices []audio.Device, selected, width int) string {
	return m.renderDeviceColumnsAtHeight(devices, selected, width, barHeight)
}

func (m model) renderDeviceColumnsAtHeight(devices []audio.Device, selected, width, barRows int) string {
	if barRows < 1 {
		barRows = 1
	}
	rows := make([]string, 0, barRows+6)

	titles := make([]string, 0, len(devices))
	for index, device := range devices {
		name := deviceDisplayName(device)
		titleValue := truncateDeviceName(name, width)
		title := centerForSlider(titleValue, width)
		if index == selected {
			title = focusStyle.Render(title)
		}
		titles = append(titles, title)
	}
	rows = append(rows, joinCells(titles))

	for row := 0; row < barRows; row++ {
		cells := make([]string, 0, len(devices))
		for index, device := range devices {
			busy := m.busyUID != "" && device.UID == m.busyUID
			cells = append(cells, m.renderBarCellAtHeight(device, row, index == selected, busy, width, barRows))
		}
		rows = append(rows, joinCells(cells))
	}

	volumes := make([]string, 0, len(devices))
	roles := make([]string, 0, len(devices))
	states := make([]string, 0, len(devices))
	for index, device := range devices {
		percent := "n/a"
		if device.Output != nil {
			if value := volumePercent(device.Output.Volume); value >= 0 {
				percent = fmt.Sprintf("%d%%", value)
			}
		}
		volume := centerForSlider(percent, width)
		if index == selected {
			volume = focusStyle.Render(volume)
		}
		volumes = append(volumes, volume)
		role, state := renderStatusRowsAtOffset(device, width, sliderOffset(width))
		roles = append(roles, role)
		states = append(states, state)
	}
	rows = append(rows, joinCells(volumes))
	rows = append(rows, joinCells(roles))
	rows = append(rows, joinCells(states))

	return strings.Join(rows, "\n")
}

func (m model) columnWidthFor(deviceCount int) int {
	if deviceCount <= 0 || m.width <= 0 {
		return columnWidth
	}

	available := (m.width - 2*(deviceCount-1)) / deviceCount
	minimum := barWidth + 4
	if available < minimum {
		return minimum
	}
	return min(available, columnWidth)
}

// hasScaleGutter reports whether a column has room for the scale markers
// alongside its bar.
func hasScaleGutter(width int) bool {
	return width >= barWidth+2+scaleGutterWidth
}

// columnAtPoint maps a terminal cell to a mixer column, mirroring the layout
// used by View: a header row, a divider, a blank line, then the centered
// column block.
func (m model) columnAtPoint(x, y int) (int, bool) {
	count := len(m.devices)
	if count == 0 || m.width <= 0 {
		return 0, false
	}
	if m.height > 0 && m.height < 8 {
		return 0, false
	}
	if m.compactLayout() || m.terminalTooNarrow() {
		return 0, false
	}

	const columnsTop = 4
	// Title row, the bar body, then the volume, role, and state rows.
	columnsHeight := m.barHeightForLayout() + 4
	if y < columnsTop || y >= columnsTop+columnsHeight {
		return 0, false
	}

	width := m.columnWidthFor(count)
	block := count*width + 2*(count-1)
	left := 0
	if m.width > block {
		left = (m.width - block) / 2
	}

	offset := x - left
	if offset < 0 {
		return 0, false
	}
	index := offset / (width + 2)
	if index >= count || offset%(width+2) >= width {
		return 0, false
	}
	return index, true
}

func (m model) renderBarCell(device audio.Device, row int, focused, busy bool, width int) string {
	return m.renderBarCellAtHeight(device, row, focused, busy, width, barHeight)
}

func (m model) renderBarCellAtHeight(device audio.Device, row int, focused, busy bool, width, height int) string {
	percent := -1
	if device.Output != nil {
		percent = volumePercent(device.Output.Volume)
	}
	fill := verticalBarFill(percent, height)[row]
	muted := device.Output != nil && device.Output.Muted != nil && *device.Output.Muted
	bar := barFixedStyle.Render(strings.Repeat("·", barWidth))
	if percent >= 0 {
		trackColor, style := barTrackColor, barTrackStyle
		if muted {
			trackColor, style = barMutedTrackColor, barMutedTrackStyle
		}
		glyph := " "
		if fill > 0 {
			fillStyle := volumeBarStyle(percent, row, height)
			if muted {
				fillStyle = barMutedFilledStyle
				if fill < barFillLevels {
					fillStyle = barMutedPartialStyle
				}
			}
			// The track colour also backs the fill, so a partial block blends
			// into the empty track directly above it.
			style = fillStyle.Background(trackColor)
			glyph = barGlyph(fill, muted)
		}
		bar = style.Render(strings.Repeat(glyph, barWidth))
	}

	left, right := "│", "│"
	if row == 0 {
		left, right = "┌", "┐"
	} else if row == height-1 {
		left, right = "└", "┘"
	}
	frameStyle := barFrameStyle
	if busy {
		frameStyle = busyFrameStyle
	} else if focused {
		frameStyle = focusFrameStyle
	}
	contents := frameStyle.Render(left) + bar + frameStyle.Render(right)
	if hasScaleGutter(width) {
		marker := "   "
		if focused && percent >= 0 {
			marker = scaleMarker(row, height)
		}
		contents = marker + " " + contents
	}
	cell := center(contents, width)
	return cell
}

func joinCells(cells []string) string {
	return strings.Join(cells, "  ")
}

func sliderOffset(width int) int {
	if !hasScaleGutter(width) {
		return 0
	}
	return scaleGutterWidth / 2
}

func centerForSlider(value string, width int) string {
	return centerWithOffset(value, width, sliderOffset(width))
}

func center(value string, width int) string {
	return centerWithOffset(value, width, 0)
}

func centerWithOffset(value string, width, offset int) string {
	value = truncate(value, width)
	padding := width - lipgloss.Width(value)
	left := min(padding, padding/2+offset)
	return strings.Repeat(" ", left) + value + strings.Repeat(" ", padding-left)
}

// truncate cuts to a cell width. It measures and slices in the same units, so
// it stays correct for wide characters and never cuts an escape sequence in
// half — both of which a rune-based slice gets wrong.
func truncate(value string, width int) string {
	if width <= 0 {
		return ""
	}
	if ansi.StringWidth(value) <= width {
		return value
	}
	return ansi.Truncate(value, width, "…")
}
