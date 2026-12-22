// Package tui is MacMix's interactive Bubble Tea mixer. It reaches audio
// hardware only through audio.Backend.
package tui

import (
	"context"
	"strconv"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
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
	maxColumnWidth        = 24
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

type statusLevel uint8

const (
	statusNone statusLevel = iota
	statusNotice
	statusWarning
)

type model struct {
	client      audio.Backend
	devices     []audio.Device
	selected    int
	windowStart int
	width       int
	height      int
	loading     bool
	busyUID     string
	showHelp    bool
	draggingBar bool
	// dragUID is the output a bar drag started on. The drag ends when focus
	// is no longer there, so it can never write to another output.
	dragUID  string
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
	// optimisticMute records the previous mute state during an optimistic
	// toggle so a failed write can restore it honestly.
	optimisticMute *muteBaseline
	// actions holds refresh, mute, and switch presses that arrived while a
	// backend call was in flight. They run in order once the model is idle,
	// each against the output that was focused when its key was pressed.
	actions []queuedAction
	// plainColor is set when the terminal cannot show colour (NO_COLOR, an
	// ASCII profile, or no TTY), so cues that rely on colour need a glyph.
	plainColor bool
}

type actionKind uint8

const (
	actionRefresh actionKind = iota + 1
	actionMute
	actionSwitch
)

type queuedAction struct {
	kind actionKind
	uid  string
}

type muteBaseline struct {
	uid      string
	previous bool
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

// volumePercent is a volume as a whole percentage, or -1 when there is none.
func volumePercent(volume *float64) int {
	percent, ok := audio.Percent(volume)
	if !ok {
		return -1
	}
	return percent
}

// percentLabel is the volume text shown for an output, such as "45%", or
// "n/a" for a fixed-level output.
func percentLabel(device audio.Device) string {
	if device.Output != nil {
		if percent, ok := audio.Percent(device.Output.Volume); ok {
			return strconv.Itoa(percent) + "%"
		}
	}
	return "n/a"
}

// withVolume returns a copy of device showing volume, a 0–1 scalar. The copy
// owns its OutputState, so the backend's list is never written through.
func withVolume(device audio.Device, volume float64) audio.Device {
	state := *device.Output
	state.Volume = &volume
	device.Output = &state
	return device
}

// withMuted returns a copy of device showing the given mute state.
func withMuted(device audio.Device, muted bool) audio.Device {
	state := *device.Output
	state.Muted = &muted
	device.Output = &state
	return device
}

func (m model) Init() tea.Cmd {
	return tea.Batch(m.refreshCmd(), m.watchCmd(), m.pollCmd(), tea.RequestBackgroundColor)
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

// hasPendingWork reports whether a backend call the user started is in
// flight or queued, or an output is still saving.
func (m model) hasPendingWork() bool {
	return m.loading || len(m.queued) > 0 || len(m.actions) > 0 || m.busyUID != ""
}

// backgroundRefresh reloads devices only when nothing the user started is
// still in flight, so an external change can never overwrite an optimistic
// preview or drop a queued write.
func (m *model) backgroundRefresh() tea.Cmd {
	if m.hasPendingWork() {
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

// actionCmd runs a backend call. notice is shown when it succeeds; volume
// marks the call as that volume write.
func actionCmd(action func(context.Context) error, notice string, volume *volumeRequest) tea.Cmd {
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

	// Names are cleaned once here so the columns, header, and status notices
	// never print a device's escape sequences.
	m.devices = audio.Outputs(devices)
	if len(m.devices) == 0 {
		m.selected = 0
		m.windowStart = 0
		return
	}

	// Keep focus on the same output; failing that, the default output.
	switch {
	case m.indexOfUID(selectedUID) >= 0:
		m.selected = m.indexOfUID(selectedUID)
	case m.defaultIndex() >= 0:
		m.selected = m.defaultIndex()
	default:
		m.selected = min(m.selected, len(m.devices)-1)
	}
	m.syncWindowStart()
}

func (m *model) syncWindowStart() {
	start, _ := m.visibleRange()
	m.windowStart = start
}

// defaultIndex is the position of the default output, or -1.
func (m model) defaultIndex() int {
	for index, device := range m.devices {
		if device.IsDefaultOutput {
			return index
		}
	}
	return -1
}

func (m model) defaultOutput() (audio.Device, bool) {
	if index := m.defaultIndex(); index >= 0 {
		return m.devices[index], true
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
	m.syncWindowStart()
}

func (m *model) focusDefaultOutput() {
	index := m.defaultIndex()
	if index < 0 {
		m.setNotice("No default output available", statusWarning)
		return
	}
	m.selected = index
	m.syncWindowStart()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch message := msg.(type) {
	case tea.BackgroundColorMsg:
		hasDarkBackground = message.IsDark()
		m.helpView.Styles = newHelpStyles()

	case tea.ColorProfileMsg:
		m.plainColor = message.Profile == colorprofile.NoTTY || message.Profile == colorprofile.Ascii

	case tea.WindowSizeMsg:
		m.width = message.Width
		m.height = message.Height
		m.syncWindowStart()

	case devicesMsg:
		return m.handleDevices(message)

	case actionMsg:
		return m.handleAction(message)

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
		return m.handleKey(message)

	case tea.MouseWheelMsg:
		return m.handleMouseWheel(message)

	case tea.MouseClickMsg:
		return m.handleMouseClick(message)

	case tea.MouseMotionMsg:
		return m.handleMouseMotion(message)

	case tea.MouseReleaseMsg:
		m.draggingBar = false
	}

	return m, nil
}

func (m model) handleDevices(message devicesMsg) (tea.Model, tea.Cmd) {
	m.loading = false
	m.busyUID = ""
	if message.err != nil {
		// An action error the user has not dismissed matters more than this
		// one, which comes back on the next poll if it persists.
		switch {
		case message.status != nil:
			m.err = message.status
			m.listFailed = false
		case m.err == nil || m.listFailed:
			m.err = message.err
			m.listFailed = true
		}
		m.notice = ""
		m.level = statusNone
		return m, m.dequeueNext()
	}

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
	return m, m.dequeueNext()
}

func (m model) handleAction(message actionMsg) (tea.Model, tea.Cmd) {
	if message.err != nil {
		return m, m.recoverFromFailedAction(message.err)
	}

	// Success leaves m.err alone: every action clears the status when it
	// starts, so an error still set here came from an earlier failure whose
	// refresh sent this queued write, and must stay until read.
	m.optimisticMute = nil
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
	m.loading = true
	if message.notice == "" {
		return m, m.refreshCmd()
	}
	m.level = statusNotice
	return m, tea.Batch(m.refreshCmd(), clearNoticeAfter(message.notice))
}

// recoverFromFailedAction rolls back the optimistic previews and refreshes,
// carrying err as the status so the refresh shows it.
func (m *model) recoverFromFailedAction(err error) tea.Cmd {
	m.err = err
	m.restorePendingVolumes()
	m.restoreOptimisticMute()
	if m.inFlightVolume != nil && !m.hasQueuedVolumeFor(m.inFlightVolume.uid) {
		delete(m.volumeBaselines, m.inFlightVolume.uid)
	}
	m.inFlightVolume = nil
	if len(m.queued) == 0 {
		m.volumeBaselines = nil
	}
	// Actions queued behind a failed call are dropped: running them
	// would clear the error before the user has seen it.
	m.actions = nil
	m.notice = ""
	m.level = statusNone
	m.loading = true
	m.busyUID = ""
	return m.refreshCmdWithStatus(err)
}

func (m model) handleKey(message tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	keys := defaultKeyMap
	if key.Matches(message, keys.Quit) {
		return m, tea.Quit
	}
	if m.err != nil || m.notice != "" {
		m.clearStatus()
	}
	if m.showHelp {
		if key.Matches(message, keys.Help, keys.Escape) {
			m.showHelp = false
		}
		return m, nil
	}
	switch {
	case key.Matches(message, keys.Escape):
		return m, tea.Quit
	case key.Matches(message, keys.Help):
		m.showHelp = true
		return m, nil
	case m.loading && len(m.devices) == 0:
		return m, nil
	}

	// Navigation and volume stay live while a backend call is in flight so
	// held keys are never silently dropped. Volume coalesces into m.queued;
	// refresh, mute, and switch queue behind it and run once idle.
	if cmd, handled := m.handleFocusOrVolumeKey(message); handled {
		return m, cmd
	}

	var action queuedAction
	switch {
	case key.Matches(message, keys.Refresh):
		action = queuedAction{kind: actionRefresh}
	case key.Matches(message, keys.Mute):
		action = queuedAction{kind: actionMute, uid: m.focusedUID()}
	case key.Matches(message, keys.Switch):
		action = queuedAction{kind: actionSwitch, uid: m.focusedUID()}
	default:
		return m, nil
	}
	if m.loading {
		m.queueAction(action)
		return m, nil
	}
	return m, m.runAction(action)
}

// handleFocusOrVolumeKey runs a focus or volume key. It reports false for any
// other key.
func (m *model) handleFocusOrVolumeKey(message tea.KeyPressMsg) (tea.Cmd, bool) {
	keys := defaultKeyMap
	switch {
	case key.Matches(message, keys.FocusPrevious):
		m.moveFocus(-1)
		return nil, true
	case key.Matches(message, keys.FocusNext):
		m.moveFocus(1)
		return nil, true
	case key.Matches(message, keys.FocusDefault):
		m.focusDefaultOutput()
		return nil, true
	case key.Matches(message, keys.VolumeUp):
		return m.adjustFocusedVolume(volumeStep), true
	case key.Matches(message, keys.VolumeDown):
		return m.adjustFocusedVolume(-volumeStep), true
	case key.Matches(message, keys.VolumeFineUp):
		return m.adjustFocusedVolume(fineVolumeStep), true
	case key.Matches(message, keys.VolumeFineDown):
		return m.adjustFocusedVolume(-fineVolumeStep), true
	case key.Matches(message, keys.VolumeCoarseUp):
		return m.adjustFocusedVolume(coarseVolumeStep), true
	case key.Matches(message, keys.VolumeCoarseDown):
		return m.adjustFocusedVolume(-coarseVolumeStep), true
	case key.Matches(message, keys.VolumeMax):
		return m.setFocusedVolume(100), true
	case key.Matches(message, keys.VolumeMin):
		return m.setFocusedVolume(0), true
	case key.Matches(message, keys.SetLevel):
		if percent, ok := levelForKey(message.String()); ok {
			return m.setFocusedVolume(percent), true
		}
		return nil, true
	}
	return nil, false
}

func (m model) handleMouseWheel(message tea.MouseWheelMsg) (tea.Model, tea.Cmd) {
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
	return m, nil
}

func (m model) handleMouseClick(message tea.MouseClickMsg) (tea.Model, tea.Cmd) {
	if m.showHelp || message.Button != tea.MouseLeft {
		return m, nil
	}
	m.draggingBar = false
	hit, ok := m.hitTestColumn(message.X, message.Y)
	if !ok {
		return m, nil
	}
	m.clearStatus()
	if hit.index != m.selected {
		m.selected = hit.index
		m.syncWindowStart()
		return m, nil
	}
	if !hit.onBar {
		return m, nil
	}
	m.draggingBar = true
	m.dragUID = m.focusedUID()
	return m, m.setFocusedVolume(percentForBarRow(hit.barRow, hit.barRows))
}

func (m model) handleMouseMotion(message tea.MouseMotionMsg) (tea.Model, tea.Cmd) {
	if m.showHelp || !m.draggingBar || message.Button != tea.MouseLeft {
		return m, nil
	}
	if m.focusedUID() != m.dragUID {
		m.draggingBar = false
		return m, nil
	}
	barTop, barRows, ok := m.barVerticalBounds()
	if !ok {
		return m, nil
	}
	row := max(0, min(barRows-1, message.Y-barTop))
	return m, m.setFocusedVolume(percentForBarRow(row, barRows))
}

func levelForKey(value string) (int, bool) {
	if len(value) != 1 || value[0] < '0' || value[0] > '9' {
		return 0, false
	}
	return int(value[0]-'0') * 10, true
}

func (m *model) adjustFocusedVolume(delta int) tea.Cmd {
	return m.applyFocusedVolume(func(current int) int {
		return audio.ClampPercent(current + delta)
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
		m.setNotice("Volume unavailable for "+device.Name, statusWarning)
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
	// While a call is in flight the queue holds the target until it is idle;
	// otherwise the queue is empty and this sends the target straight away.
	m.queued = m.queued.push(volumeRequest{uid: device.UID, percent: target})
	if m.loading {
		return nil
	}
	return m.dequeueVolume()
}

// previewFocusedVolume applies an optimistic level to the focused output. The
// next refresh replaces it with whatever Core Audio actually reports.
func (m *model) previewFocusedVolume(percent int) {
	device, ok := m.focusedOutput()
	if !ok || device.Output == nil || device.Output.Volume == nil {
		return
	}
	m.devices[m.selected] = withVolume(device, float64(percent)/100)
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
		m.devices[index] = withVolume(device, baseline)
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
		m.devices[index] = withVolume(device, float64(target)/100)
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
	client := m.client
	return actionCmd(func(ctx context.Context) error {
		return client.SetVolume(ctx, request.uid, request.percent)
	}, "", &request)
}

// dequeueNext sends the next queued volume write or, with none waiting, runs
// the queued actions.
func (m *model) dequeueNext() tea.Cmd {
	if cmd := m.dequeueVolume(); cmd != nil {
		return cmd
	}
	return m.dequeueActions()
}

// clearNoticeAfter clears notice once it has been on screen long enough to
// read, unless another status has replaced it.
func clearNoticeAfter(notice string) tea.Cmd {
	return tea.Tick(confirmationDuration, func(time.Time) tea.Msg {
		return clearNoticeMsg{notice: notice}
	})
}

func (m *model) restoreOptimisticMute() {
	if m.optimisticMute == nil {
		return
	}
	for index, device := range m.devices {
		if device.UID != m.optimisticMute.uid || device.Output == nil || device.Output.Muted == nil {
			continue
		}
		m.devices[index] = withMuted(device, m.optimisticMute.previous)
		break
	}
	m.optimisticMute = nil
}

func (m model) focusedUID() string {
	device, _ := m.focusedOutput()
	return device.UID
}

func (m model) indexOfUID(uid string) int {
	for index, device := range m.devices {
		if device.UID == uid {
			return index
		}
	}
	return -1
}

// queueAction records a refresh, mute, or switch pressed while a backend call
// is in flight. Back-to-back refreshes collapse into one.
func (m *model) queueAction(action queuedAction) {
	if action.kind == actionRefresh && len(m.actions) > 0 && m.actions[len(m.actions)-1].kind == actionRefresh {
		return
	}
	m.actions = append(m.actions, action)
}

// dequeueActions runs queued actions in order until one starts a backend
// call. An action that finishes on the spot, such as switching to the output
// that is already default, lets the next one run straight away.
func (m *model) dequeueActions() tea.Cmd {
	var commands []tea.Cmd
	for len(m.actions) > 0 && !m.loading {
		action := m.actions[0]
		m.actions = m.actions[1:]
		if cmd := m.runAction(action); cmd != nil {
			commands = append(commands, cmd)
		}
	}
	if len(m.actions) == 0 {
		m.actions = nil
	}
	return tea.Batch(commands...)
}

func (m *model) runAction(action queuedAction) tea.Cmd {
	switch action.kind {
	case actionRefresh:
		m.loading = true
		m.busyUID = ""
		m.clearStatus()
		return m.refreshCmd()
	case actionMute:
		return m.toggleMuteAt(m.indexOfUID(action.uid))
	case actionSwitch:
		return m.switchOutputAt(m.indexOfUID(action.uid))
	}
	return nil
}

// toggleMuteAt flips mute on the output at index, showing the new state
// before Core Audio confirms it.
func (m *model) toggleMuteAt(index int) tea.Cmd {
	var device audio.Device
	ok := index >= 0 && index < len(m.devices)
	if ok {
		device = m.devices[index]
	}
	if !ok || device.Output == nil || device.Output.Muted == nil {
		name := device.Name
		if !ok || name == "" {
			name = "the focused output"
		}
		m.setNotice("Mute unavailable for "+name, statusWarning)
		return nil
	}
	previous := *device.Output.Muted
	m.optimisticMute = &muteBaseline{uid: device.UID, previous: previous}
	m.devices[index] = withMuted(device, !previous)

	m.loading = true
	m.busyUID = device.UID
	m.clearStatus()
	// Write the state the user now sees rather than toggling, so a mute that
	// changed elsewhere since the last refresh cannot flip it the wrong way.
	uid, client, muted := device.UID, m.client, !previous
	return actionCmd(func(ctx context.Context) error {
		return client.SetMute(ctx, uid, muted)
	}, "", nil)
}

func (m *model) switchOutputAt(index int) tea.Cmd {
	if index < 0 || index >= len(m.devices) {
		m.setNotice("No output is focused", statusWarning)
		return nil
	}
	device := m.devices[index]
	if device.IsDefaultOutput {
		notice := "Already default: " + device.Name
		m.setNotice(notice, statusNotice)
		return clearNoticeAfter(notice)
	}
	m.loading = true
	m.busyUID = device.UID
	m.clearStatus()
	uid, client := device.UID, m.client
	return actionCmd(func(ctx context.Context) error {
		return client.SetDefaultOutput(ctx, uid)
	}, "Default output: "+device.Name, nil)
}
