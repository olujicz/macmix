package tui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/olujicz/macmix/internal/audio"
)

// Device list and volume arithmetic

func TestVisibleOutputsKeepsLiveOutputDevicesOnly(t *testing.T) {
	devices := []audio.Device{
		{UID: "speakers", Name: "Mac mini Speakers", IsAlive: true, Output: &audio.OutputState{}},
		{UID: "mic", Name: "Microphone", IsAlive: true, Output: nil},
		{UID: "gone", Name: "Disconnected DAC", IsAlive: false, Output: &audio.OutputState{}},
	}

	var m model
	m.setDevices(devices)
	if len(m.devices) != 1 || m.devices[0].UID != "speakers" {
		t.Fatalf("devices = %#v, want only speakers", m.devices)
	}
}

func TestAdjustVolumeClampsToSystemVolumeBounds(t *testing.T) {
	for _, test := range []struct {
		start float64
		delta int
		want  int
	}{
		{start: 0.98, delta: 5, want: 100},
		{start: 0.02, delta: -5, want: 0},
	} {
		m := model{
			client:  &fakeBackend{},
			devices: []audio.Device{output("speakers", vol(test.start))},
		}
		m.adjustFocusedVolume(test.delta)
		if got := shownPercent(m.devices[0]); got != test.want {
			t.Errorf("%v%% %+d = %d%%, want %d%%", test.start*100, test.delta, got, test.want)
		}
	}
}

// Actions target the focused output

func TestAdjustFocusedVolumeUsesSelectedOutput(t *testing.T) {
	fake := &fakeBackend{}
	m := model{
		client:   fake,
		selected: 1,
		devices: []audio.Device{
			output("default-output", asDefault(), vol(0.5)),
			output("focused-output", withName("Focused Output"), vol(0.2)),
		},
	}

	cmd := m.adjustFocusedVolume(volumeStep)
	if cmd == nil {
		t.Fatal("adjustFocusedVolume() returned nil command")
	}
	result, ok := cmd().(actionMsg)
	if !ok || result.err != nil {
		t.Fatalf("adjustFocusedVolume() result = %#v, want successful action", result)
	}

	if fake.setVolumeUID != "focused-output" {
		t.Fatalf("SetVolume() UID = %q, want focused-output", fake.setVolumeUID)
	}
	if fake.setVolume != 25 {
		t.Fatalf("SetVolume() percent = %d, want 25", fake.setVolume)
	}
}

func TestToggleFocusedMuteUsesSelectedOutput(t *testing.T) {
	fake := &fakeBackend{}
	m := model{
		client:   fake,
		selected: 1,
		devices: []audio.Device{
			output("default-output", asDefault()),
			output("focused-output", withName("Focused Output"), withMute(false)),
		},
	}

	cmd := m.toggleMuteAt(m.selected)
	if cmd == nil {
		t.Fatal("toggleMuteAt() returned nil command")
	}
	result, ok := cmd().(actionMsg)
	if !ok || result.err != nil {
		t.Fatalf("toggleMuteAt() result = %#v, want successful action", result)
	}

	if fake.muteUID != "focused-output" || !fake.mutedTo {
		t.Fatalf("SetMute() = %q, %t, want focused-output muted", fake.muteUID, fake.mutedTo)
	}
}

func TestSwitchFocusedOutputUsesSelectedOutput(t *testing.T) {
	fake := &fakeBackend{}
	m := model{
		client:   fake,
		selected: 1,
		devices: []audio.Device{
			output("default-output", asDefault()),
			output("focused-output", withName("Focused Output")),
		},
	}

	cmd := m.switchOutputAt(m.selected)
	if cmd == nil {
		t.Fatal("switchOutputAt() returned nil command")
	}
	result, ok := cmd().(actionMsg)
	if !ok || result.err != nil {
		t.Fatalf("switchOutputAt() result = %#v, want successful action", result)
	}
	if fake.setDefaultUID != "focused-output" {
		t.Fatalf("SetDefaultOutput() UID = %q, want focused-output", fake.setDefaultUID)
	}
}

func TestSwitchActionShowsTimedConfirmation(t *testing.T) {
	m := model{
		client:  &fakeBackend{},
		devices: []audio.Device{output("focused-output", withName("Focused Output"))},
	}

	result := m.switchOutputAt(m.selected)().(actionMsg)
	if result.notice != "Default output: Focused Output" {
		t.Fatalf("switch action notice = %q, want confirmation text", result.notice)
	}

	withNotice, _ := update(t, m, result)
	if withNotice.notice != result.notice || withNotice.level != statusNotice {
		t.Fatalf("updated notice = %q at level %d, want timed confirmation", withNotice.notice, withNotice.level)
	}

	expired, _ := update(t, withNotice, clearNoticeMsg{notice: result.notice})
	if expired.notice != "" {
		t.Fatalf("expired notice = %q, want confirmation cleared", expired.notice)
	}
}

func TestSwitchOnAlreadyDefaultOutputShowsNoticeWithoutBackendCall(t *testing.T) {
	fake := &fakeBackend{}
	m := model{
		client:  fake,
		devices: []audio.Device{output("speakers", withName("Speakers"), asDefault())},
	}

	cmd := m.switchOutputAt(m.selected)
	if fake.setDefaultUID != "" {
		t.Fatalf("SetDefaultOutput() called with %q, want no backend call", fake.setDefaultUID)
	}
	if !strings.Contains(m.notice, "Already default: Speakers") {
		t.Fatalf("notice = %q, want already-default notice", m.notice)
	}
	if cmd == nil {
		t.Fatal("expected timed clear command for already-default notice")
	}
}

// Unavailable controls

func TestUnavailableVolumeUsesNeutralNotice(t *testing.T) {
	m := model{devices: []audio.Device{named("HDMI Display", fixedLevel())}}

	if cmd := m.adjustFocusedVolume(volumeStep); cmd != nil {
		t.Fatal("adjustFocusedVolume() returned a command for a fixed-level output")
	}
	if m.err != nil {
		t.Fatalf("fixed-level volume error = %v, want neutral notice", m.err)
	}
	if !strings.Contains(m.notice, "Volume unavailable") {
		t.Fatalf("notice = %q, want volume-unavailable guidance", m.notice)
	}
	if got := m.renderStatusLine(); !strings.Contains(got, "Volume unavailable") {
		t.Fatalf("status line = %q, want visible guidance", got)
	}
}

func TestUnavailableMuteUsesNeutralNotice(t *testing.T) {
	m := model{devices: []audio.Device{named("HDMI Display", fixedLevel())}}

	if cmd := m.toggleMuteAt(m.selected); cmd != nil {
		t.Fatal("toggleMuteAt() returned a command without mute state")
	}
	if m.err != nil {
		t.Fatalf("mute unavailable error = %v, want neutral notice", m.err)
	}
	if !strings.Contains(m.notice, "Mute unavailable") {
		t.Fatalf("notice = %q, want mute-unavailable guidance", m.notice)
	}
}

// Keyboard and mouse input

func TestHelpKeyTogglesOverlayAndEscapeClosesIt(t *testing.T) {
	withHelp, _ := update(t, model{}, typed('?'))
	if !withHelp.showHelp {
		t.Fatal("? did not open help overlay")
	}
	if !strings.Contains(withHelp.renderHelp(), "Keyboard shortcuts") {
		t.Fatalf("help = %q, want keyboard shortcut heading", withHelp.renderHelp())
	}

	closed, _ := update(t, withHelp, keyPress(tea.KeyEscape))
	if closed.showHelp {
		t.Fatal("Escape did not close help overlay")
	}
}

func TestInputSetsFocusedVolume(t *testing.T) {
	for _, test := range []struct {
		name string
		msg  tea.Msg
		want int
	}{
		{name: "digit 3", msg: typed('3'), want: 30},
		{name: "home", msg: keyPress(tea.KeyHome), want: 100},
		{name: "end", msg: keyPress(tea.KeyEnd), want: 0},
		{name: "wheel up", msg: tea.MouseWheelMsg{Button: tea.MouseWheelUp}, want: 55},
	} {
		t.Run(test.name, func(t *testing.T) {
			fake := &fakeBackend{}
			m := model{
				client:  fake,
				devices: []audio.Device{output("speakers", vol(0.5))},
			}
			_, cmd := update(t, m, test.msg)
			if cmd == nil {
				t.Fatalf("%s did not change the volume", test.name)
			}
			cmd()
			if fake.setVolume != test.want {
				t.Errorf("%s SetVolume() = %d, want %d", test.name, fake.setVolume, test.want)
			}
		})
	}
}

func TestFocusDefaultKeyJumpsToDefaultOutput(t *testing.T) {
	m := model{
		devices: []audio.Device{
			output("a", withName("A"), vol(0.5)),
			output("b", withName("B"), asDefault(), vol(0.5)),
			output("c", withName("C"), vol(0.5)),
		},
	}

	if focused, _ := update(t, m, typed('d')); focused.selected != 1 {
		t.Fatalf("selected = %d, want 1 (default output)", focused.selected)
	}
}

func TestFocusMovesWhileBackendCallIsInFlight(t *testing.T) {
	m := model{
		loading: true,
		devices: []audio.Device{output("a"), output("b")},
	}

	if moved, _ := update(t, m, keyPress(tea.KeyRight)); moved.selected != 1 {
		t.Fatalf("selected = %d, want focus to move while loading", moved.selected)
	}
}

func TestOptimisticMuteTogglesImmediatelyAndRestoresOnError(t *testing.T) {
	m := model{
		client:  &fakeBackend{setMuteErr: errors.New("busy")},
		devices: []audio.Device{output("speakers", withName("Speakers"), vol(0.5), withMute(false))},
	}

	m, cmd := update(t, m, keyPress(tea.KeySpace))
	if cmd == nil {
		t.Fatal("Space did not trigger mute toggle")
	}
	if !*m.devices[0].Output.Muted {
		t.Fatal("muted = false immediately after toggle, want optimistic true")
	}

	m, _ = update(t, m, cmd())
	if *m.devices[0].Output.Muted {
		t.Fatal("muted = true after failed SetMute, want restored false")
	}
}

// Action results and errors

func TestActionErrorPersistsUntilNextKeypress(t *testing.T) {
	wantErr := errors.New("audio device unavailable")
	withError, _ := update(t, model{client: &fakeBackend{}}, actionMsg{err: wantErr})
	if !withError.loading {
		t.Fatal("action error did not start a recovery refresh")
	}
	if withError.err == nil || withError.err.Error() != wantErr.Error() {
		t.Fatalf("action error = %v, want %v", withError.err, wantErr)
	}

	if next, _ := update(t, withError, keyPress(tea.KeyRight)); next.err != nil {
		t.Fatalf("error after next keypress = %v, want cleared", next.err)
	}
}

func TestFailedVolumeActionRestoresTheOptimisticPreview(t *testing.T) {
	m := model{
		client:  &fakeBackend{setVolumeErr: errors.New("volume write failed")},
		devices: []audio.Device{output("speakers", withName("Speakers"), vol(0.5))},
	}

	cmd := m.adjustFocusedVolume(volumeStep)
	if cmd == nil {
		t.Fatal("volume adjustment returned no command")
	}
	if got := shownPercent(m.devices[0]); got != 55 {
		t.Fatalf("optimistic volume = %d%%, want 55%% before completion", got)
	}

	failed, recovery := update(t, m, cmd().(actionMsg))
	if got := shownPercent(failed.devices[0]); got != 50 {
		t.Fatalf("volume after failed action = %d%%, want rollback to 50%%", got)
	}
	if len(failed.queued) != 0 {
		t.Fatalf("queued volume after failed action = %#v, want empty", failed.queued)
	}
	if recovery == nil {
		t.Fatal("failed volume action did not schedule a recovery refresh")
	}
}

func TestFailedVolumeActionKeepsLaterQueuedEdits(t *testing.T) {
	m := model{
		client:  &fakeBackend{setVolumeErr: errors.New("volume write failed")},
		devices: []audio.Device{output("speakers", withName("Speakers"), vol(0.5))},
	}

	first := m.adjustFocusedVolume(volumeStep)
	if first == nil {
		t.Fatal("initial volume adjustment returned no command")
	}
	if queued := m.adjustFocusedVolume(volumeStep); queued != nil {
		t.Fatal("queued volume adjustment issued a concurrent command")
	}
	if len(m.queued) != 1 || m.queued[0].percent != 60 {
		t.Fatalf("queued volume = %#v, want a retained 60%% edit", m.queued)
	}

	failed, recovery := update(t, m, first().(actionMsg))
	if recovery == nil {
		t.Fatal("failed volume action did not schedule recovery")
	}
	if len(failed.queued) != 1 || failed.queued[0].percent != 60 {
		t.Fatalf("queued volume after failure = %#v, want retained 60%% edit", failed.queued)
	}
	if got := shownPercent(failed.devices[0]); got != 50 {
		t.Fatalf("volume after failed action = %d%%, want rollback to 50%%", got)
	}
}

// Rolling back a failed write returns to the last level that was written, not
// to the one from before the whole run of key presses.
func TestFailedWriteRollsBackToTheLastWrittenVolume(t *testing.T) {
	fake := &fakeBackend{}
	m := model{client: fake, devices: []audio.Device{output("speakers", alive(), vol(0.5))}}

	m, first := update(t, m, keyPress(tea.KeyUp))
	m, _ = update(t, m, keyPress(tea.KeyUp))
	m, second := update(t, m, first())
	if second == nil {
		t.Fatal("the queued volume was not sent")
	}
	fake.setVolumeErr = errors.New("write failed")
	m, _ = update(t, m, second(), devicesMsg{err: errors.New("list devices failed")})
	if got := shownPercent(m.devices[0]); got != 55 {
		t.Fatalf("volume after rollback = %d%%, want the written 55%%", got)
	}
}

func TestFailedWriteDropsQueuedActionsAndKeepsTheError(t *testing.T) {
	writeErr := errors.New("write failed")
	m := model{
		client:  &fakeBackend{},
		loading: true,
		actions: []queuedAction{{kind: actionSwitch, uid: "speakers"}},
		devices: []audio.Device{output("speakers", alive())},
	}
	failed, _ := update(t, m, actionMsg{err: writeErr})
	if len(failed.actions) != 0 {
		t.Fatal("queued actions survived a failed write")
	}
	next, cmd := update(t, failed, devicesMsg{devices: m.devices})
	if cmd != nil || next.err == nil {
		t.Fatalf("after failed write: cmd=%v err=%v, want the error kept and nothing run", cmd != nil, next.err)
	}
}

// Volume queue

func TestVolumeKeysStayResponsiveWhileBackendCallIsInFlight(t *testing.T) {
	fake := &fakeBackend{}
	m := model{
		client:  fake,
		loading: true,
		devices: []audio.Device{output("speakers", withName("Speakers"), vol(0.5))},
	}

	queued, cmd := update(t, m, keyPress(tea.KeyUp))
	if cmd != nil {
		t.Fatal("volume key issued a second concurrent backend call")
	}
	if len(queued.queued) != 1 || queued.queued[0].percent != 55 || queued.queued[0].uid != "speakers" {
		t.Fatalf("queued volume = %#v, want a coalesced 55%% request for speakers", queued.queued)
	}
	if got := shownPercent(queued.devices[0]); got != 55 {
		t.Fatalf("previewed volume = %d%%, want the optimistic 55%%", got)
	}

	flushed, cmd := update(t, queued, actionMsg{})
	if cmd == nil {
		t.Fatal("completed action did not flush the queued volume")
	}
	if result, ok := cmd().(actionMsg); !ok {
		t.Fatalf("queued volume command produced %#v, want an action result", result)
	}
	if fake.setVolume != 55 || fake.setVolumeUID != "speakers" {
		t.Fatalf("SetVolume(%q, %d), want speakers at 55", fake.setVolumeUID, fake.setVolume)
	}
	if len(flushed.queued) != 0 {
		t.Fatal("queued volume was not cleared after being sent")
	}
}

// Moving focus while a call is in flight must not discard the pending change
// for the output left behind — the optimistic preview already shows its new
// level, so dropping the write would make the display lie.
func TestQueuedVolumeIsKeptPerOutput(t *testing.T) {
	fake := &fakeBackend{}
	m := model{
		client:  fake,
		loading: true,
		devices: []audio.Device{output("speakers", vol(0.5)), output("headphones", vol(0.5))},
	}

	pending, _ := update(t, m, keyPress(tea.KeyUp), keyPress(tea.KeyRight), keyPress(tea.KeyUp))
	if len(pending.queued) != 2 {
		t.Fatalf("queued = %#v, want a pending change for each output", pending.queued)
	}

	// Drain the queue the way completed actions do.
	for range 2 {
		next, cmd := update(t, pending, actionMsg{})
		pending = next
		if cmd == nil {
			t.Fatal("queued volume was not flushed")
		}
		cmd()
	}

	if got := fake.writes; len(got) != 2 || got[0] != (volumeRequest{"speakers", 55}) || got[1] != (volumeRequest{"headphones", 55}) {
		t.Fatalf("SetVolume calls = %#v, want both outputs written in order", got)
	}
}

func TestQueuedVolumeWriteKeepsEarlierActionError(t *testing.T) {
	// The refresh after a failed write sends the edit queued for another output. The queued write succeeding
	// must not wipe the error before the user has seen it.
	wantErr := errors.New("volume write failed")
	devices := []audio.Device{output("speakers", alive(), vol(0.5)), output("headphones", alive(), vol(0.5))}
	m := model{
		client:          &fakeBackend{},
		loading:         true,
		devices:         devices,
		queued:          volumeQueue{{uid: "headphones", percent: 60}},
		volumeBaselines: map[string]float64{"headphones": 0.5},
	}

	refreshed, send := update(t, m, actionMsg{err: wantErr}, devicesMsg{devices: devices})
	if send == nil {
		t.Fatal("refresh did not send the queued volume")
	}
	if written, _ := update(t, refreshed, send()); !errors.Is(written.err, wantErr) {
		t.Fatalf("err after queued write = %v, want the earlier failure kept", written.err)
	}
}

func TestRefreshReappliesQueuedVolumeBeforeFlushingIt(t *testing.T) {
	fake := &fakeBackend{}
	m := model{
		client:          fake,
		loading:         true,
		devices:         []audio.Device{output("speakers", alive(), vol(0.5))},
		queued:          volumeQueue{{uid: "speakers", percent: 60}},
		volumeBaselines: map[string]float64{"speakers": 0.5},
	}

	refreshed, cmd := update(t, m, devicesMsg{devices: []audio.Device{output("speakers", alive(), vol(0.5))}})
	if got := shownPercent(refreshed.devices[0]); got != 60 {
		t.Fatalf("volume after refresh = %d%%, want queued 60%% preview", got)
	}
	if cmd == nil {
		t.Fatal("refresh did not flush the queued volume")
	}
	if result := cmd().(actionMsg); result.err != nil || fake.setVolume != 60 {
		t.Fatalf("queued volume action = %#v, SetVolume=%d, want successful 60%% write", result, fake.setVolume)
	}
}

// Action queue

// Pressing mute or switch right after a volume key must not be lost while
// the volume write is in flight; it runs once the write and refresh finish.
func TestMuteAndSwitchQueueBehindAnInFlightVolumeWrite(t *testing.T) {
	fake := &fakeBackend{}
	devices := func() []audio.Device {
		return []audio.Device{
			output("speakers", withName("Speakers"), alive(), asDefault(), vol(0.5), withMute(false)),
			output("headphones", withName("Headphones"), alive(), vol(0.5), withMute(false)),
		}
	}
	m := model{client: fake, devices: devices()}

	m, cmd := update(t, m, keyPress(tea.KeyUp))
	if cmd == nil {
		t.Fatal("volume key did not start a write")
	}
	m, cmd = update(t, m, typed('m'))
	if cmd != nil {
		t.Fatal("mute started a second concurrent backend call")
	}
	pending, cmd := update(t, m, keyPress(tea.KeyRight), keyPress(tea.KeyEnter))
	if cmd != nil {
		t.Fatal("switch started a second concurrent backend call")
	}
	if len(pending.actions) != 2 {
		t.Fatalf("queued actions = %#v, want mute and switch", pending.actions)
	}
	if cmd := pending.backgroundRefresh(); cmd != nil {
		t.Fatal("background refresh ran while actions were queued")
	}

	// The volume write completes, then its refresh lands.
	next, cmd := update(t, pending,
		actionMsg{volume: &volumeRequest{uid: "speakers", percent: 55}},
		devicesMsg{devices: devices()},
	)
	if cmd == nil {
		t.Fatal("idle model did not run the queued mute")
	}
	cmd()
	if fake.muteUID != "speakers" {
		t.Fatalf("SetMute() UID = %q, want speakers (focused when m was pressed)", fake.muteUID)
	}
	if fake.setDefaultUID != "" {
		t.Fatal("switch ran before the mute finished")
	}

	_, cmd = update(t, next, actionMsg{}, devicesMsg{devices: devices()})
	if cmd == nil {
		t.Fatal("idle model did not run the queued switch")
	}
	cmd()
	if fake.setDefaultUID != "headphones" {
		t.Fatalf("SetDefaultOutput() UID = %q, want headphones", fake.setDefaultUID)
	}
}

func TestRefreshQueuesWhileLoadingAndCollapses(t *testing.T) {
	m := model{
		client:  &fakeBackend{},
		loading: true,
		devices: []audio.Device{output("speakers", alive())},
	}
	queued, _ := update(t, m, typed('r'), typed('r'))
	if got := queued.actions; len(got) != 1 || got[0].kind != actionRefresh {
		t.Fatalf("queued actions = %#v, want one refresh", got)
	}
	next, cmd := update(t, queued, devicesMsg{devices: m.devices})
	if cmd == nil || !next.loading {
		t.Fatal("queued refresh did not run once idle")
	}
}

// Refresh, watch and poll

func TestWatchCmdSubscribesOnlyWhenTheBackendSupportsIt(t *testing.T) {
	watcher := &watchingBackend{changes: make(chan struct{}, 1)}
	cmd := model{client: watcher}.watchCmd()
	if cmd == nil {
		t.Fatal("a watching backend was not subscribed to")
	}
	started, ok := cmd().(watchStartedMsg)
	if !ok || started.err != nil || started.changes == nil {
		t.Fatalf("watch result = %#v, want a change channel", started)
	}
	if watcher.watched != 1 {
		t.Fatalf("Watch called %d times, want 1", watcher.watched)
	}

	// A backend without the optional capability must not be an error.
	if cmd := (model{client: &fakeBackend{}}).watchCmd(); cmd != nil {
		t.Fatal("a backend that cannot watch was subscribed to anyway")
	}
}

func TestWatchFailureFallsBackToPollingWithoutAnError(t *testing.T) {
	fallback, _ := update(t, model{}, watchStartedMsg{err: errors.New("no listeners available")})
	if fallback.err != nil {
		t.Fatalf("err = %v, want an optional capability to fail quietly", fallback.err)
	}
	if fallback.watching {
		t.Fatal("model reports watching after the subscription failed")
	}
	if fallback.pollCmd() == nil {
		t.Fatal("polling did not continue after the subscription failed")
	}
}

func TestClosedWatchFallsBackToFastPolling(t *testing.T) {
	changes := make(chan struct{})
	close(changes)

	message := waitForChangeCmd(changes)()
	if message == nil {
		t.Fatal("closed watch returned no message")
	}

	updated, cmd := update(t, model{watching: true, changes: changes}, message)
	if updated.watching {
		t.Fatal("model reports watching after the channel closed")
	}
	if cmd == nil {
		t.Fatal("no refresh after the watch channel closed")
	}
}

func TestIdleBackgroundMessagesReload(t *testing.T) {
	for _, test := range []struct {
		name string
		msg  tea.Msg
	}{
		{name: "external change", msg: externalChangeMsg{}},
		{name: "poll", msg: pollMsg{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := model{
				client:  &fakeBackend{},
				devices: []audio.Device{output("speakers", vol(0.5))},
			}
			updated, cmd := update(t, m, test.msg)
			if cmd == nil {
				t.Fatalf("%s produced no work (poll must also schedule its next tick)", test.name)
			}
			if !updated.loading {
				t.Fatalf("%s did not reload devices while idle", test.name)
			}
		})
	}
}

// A change arriving mid-edit must not reload, or the refresh would overwrite
// the optimistic preview and the queued write behind it.
func TestBackgroundRefreshDefersToPendingWork(t *testing.T) {
	base := model{
		client:  &fakeBackend{},
		devices: []audio.Device{output("speakers", vol(0.5))},
	}

	for name, m := range map[string]model{
		"in flight": {client: base.client, devices: base.devices, loading: true},
		"busy":      {client: base.client, devices: base.devices, busyUID: "speakers"},
		"queued": {client: base.client, devices: base.devices,
			queued: volumeQueue{{uid: "speakers", percent: 60}}},
	} {
		if cmd := m.backgroundRefresh(); cmd != nil {
			t.Errorf("%s: background refresh ran while user work was pending", name)
		}
	}

	if cmd := base.backgroundRefresh(); cmd == nil {
		t.Fatal("idle model did not accept a background refresh")
	}
}

func TestPollBacksOffWhileWatching(t *testing.T) {
	if (model{watching: true}).pollCmd() == nil || (model{}).pollCmd() == nil {
		t.Fatal("polling stopped entirely")
	}
	if watchedPollInterval <= unwatchedPollInterval {
		t.Fatalf("watched poll interval %v, want slower than the unwatched %v",
			watchedPollInterval, unwatchedPollInterval)
	}
}

// A background refresh must not erase an action error before the user reads it.
func TestBackgroundRefreshKeepsActionError(t *testing.T) {
	devices := []audio.Device{output("speakers", vol(0.5))}
	actionErr := errors.New("set volume failed")
	m := model{client: &fakeBackend{}, devices: devices, err: actionErr}

	if refreshed, _ := update(t, m, devicesMsg{devices: devices}); !errors.Is(refreshed.err, actionErr) {
		t.Fatalf("err = %v, want the action error kept", refreshed.err)
	}
}

// An action error the user has not dismissed outlives failed device lists, even
// when an earlier list error was on screen before the action failed.
func TestFailedRefreshKeepsActionError(t *testing.T) {
	devices := []audio.Device{output("speakers", alive(), vol(0.5))}
	actionErr := errors.New("set volume failed")
	listErr := errors.New("list devices failed")

	m, _ := update(t, model{client: &fakeBackend{}, devices: devices},
		devicesMsg{err: listErr},
		actionMsg{err: actionErr},
	)
	for _, step := range []struct {
		name string
		msg  devicesMsg
	}{
		{"failed recovery refresh", devicesMsg{err: listErr}},
		{"failed poll", devicesMsg{err: listErr}},
		{"good refresh", devicesMsg{devices: devices}},
	} {
		m, _ = update(t, m, step.msg)
		if !errors.Is(m.err, actionErr) {
			t.Fatalf("err after the %s = %v, want the action error", step.name, m.err)
		}
	}
}

// An error dismissed while the recovery refresh is still running stays
// dismissed, whether that refresh works or fails.
func TestRecoveryRefreshKeepsActionErrorDismissed(t *testing.T) {
	devices := []audio.Device{output("speakers", alive(), vol(0.5)), output("headphones", alive(), vol(0.5))}
	listErr := errors.New("list devices failed")

	for name, want := range map[string]error{"refresh works": nil, "refresh fails": listErr} {
		m, recovery := update(t, model{client: &fakeBackend{listErr: want}, devices: devices},
			actionMsg{err: errors.New("set volume failed")})
		m, _ = update(t, m, keyPress(tea.KeyRight), recovery())
		if !errors.Is(m.err, want) {
			t.Errorf("%s: err = %v, want %v", name, m.err, want)
		}
	}
}

// A failed refresh drops the keys waiting behind it, as a failed write does;
// running them would clear the error before the user has seen it.
func TestFailedRefreshDropsQueuedActions(t *testing.T) {
	listErr := errors.New("list devices failed")
	m := model{
		client:  &fakeBackend{},
		loading: true,
		devices: []audio.Device{output("speakers", alive(), vol(0.5), withMute(false))},
	}

	failed, cmd := update(t, m, keyPress('m'), devicesMsg{err: listErr})
	if cmd != nil || len(failed.actions) != 0 {
		t.Fatalf("after failed refresh: cmd=%v actions=%v, want nothing run or waiting", cmd != nil, failed.actions)
	}
	if !errors.Is(failed.err, listErr) {
		t.Fatalf("err = %v, want the list error kept", failed.err)
	}
}

// A successful refresh clears an error that came from a failed device list.
func TestSuccessfulRefreshClearsListError(t *testing.T) {
	devices := []audio.Device{output("speakers", vol(0.5))}

	refreshed, _ := update(t, model{client: &fakeBackend{}},
		devicesMsg{err: errors.New("list devices failed")},
		devicesMsg{devices: devices},
	)
	if refreshed.err != nil {
		t.Fatalf("err = %v, want nil after a successful refresh", refreshed.err)
	}
}
