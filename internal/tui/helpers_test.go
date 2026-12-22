package tui

import (
	"context"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/olujicz/macmix/internal/audio"
)

// fakeBackend records every call the model makes. Each write method can be
// made to fail through its error field. It deliberately does not implement
// audio.Watcher; watchingBackend adds that capability.
type fakeBackend struct {
	setDefaultUID string
	setVolumeUID  string
	setVolume     int
	muteUID       string
	mutedTo       bool
	writes        []volumeRequest

	listErr       error
	setDefaultErr error
	setVolumeErr  error
	setMuteErr    error
}

func (f *fakeBackend) List(context.Context) ([]audio.Device, error) { return nil, f.listErr }

func (f *fakeBackend) SetDefaultOutput(_ context.Context, uid string) error {
	f.setDefaultUID = uid
	return f.setDefaultErr
}

func (f *fakeBackend) SetVolume(_ context.Context, uid string, percent int) error {
	f.setVolumeUID = uid
	f.setVolume = percent
	f.writes = append(f.writes, volumeRequest{uid: uid, percent: percent})
	return f.setVolumeErr
}

func (f *fakeBackend) SetMute(_ context.Context, uid string, muted bool) error {
	f.muteUID = uid
	f.mutedTo = muted
	return f.setMuteErr
}

// watchingBackend is a fakeBackend that also implements the optional
// audio.Watcher capability.
type watchingBackend struct {
	fakeBackend
	changes chan struct{}
	watched int
}

func (w *watchingBackend) Watch(context.Context) (<-chan struct{}, error) {
	w.watched++
	return w.changes, nil
}

// deviceOption adjusts a device built by output or named.
type deviceOption func(*audio.Device)

// output builds an output device with the given UID. With no options it has
// no volume or mute control, like a fixed-level output.
func output(uid string, opts ...deviceOption) audio.Device {
	device := audio.Device{UID: uid, Output: &audio.OutputState{}}
	for _, opt := range opts {
		opt(&device)
	}
	return device
}

// named builds an output device with a name and no UID, for rendering tests.
func named(name string, opts ...deviceOption) audio.Device {
	return output("", append([]deviceOption{withName(name)}, opts...)...)
}

func withName(name string) deviceOption {
	return func(d *audio.Device) { d.Name = name }
}

// vol sets a software volume as a 0–1 scalar.
func vol(volume float64) deviceOption {
	return func(d *audio.Device) { d.Output.Volume = &volume }
}

// withMute sets a known mute state.
func withMute(muted bool) deviceOption {
	return func(d *audio.Device) { d.Output.Muted = &muted }
}

// stereo reports two channels, as Core Audio does for most outputs.
func stereo() deviceOption {
	return func(d *audio.Device) { d.Output.Channels = 2 }
}

// fixedLevel is a stereo output with no software volume or mute.
func fixedLevel() deviceOption {
	return func(d *audio.Device) {
		d.Output.Channels = 2
		d.Output.Volume = nil
		d.Output.Muted = nil
	}
}

func asDefault() deviceOption {
	return func(d *audio.Device) { d.IsDefaultOutput = true }
}

func alive() deviceOption {
	return func(d *audio.Device) { d.IsAlive = true }
}

// update feeds msgs through Update in order and returns the resulting model
// and the command produced by the last message.
func update(t *testing.T, m model, msgs ...tea.Msg) (model, tea.Cmd) {
	t.Helper()
	var cmd tea.Cmd
	for _, msg := range msgs {
		next, c := m.Update(msg)
		updated, ok := next.(model)
		if !ok {
			t.Fatalf("Update(%#v) returned %T, want model", msg, next)
		}
		m, cmd = updated, c
	}
	return m, cmd
}

// shownPercent is the volume a device shows, or -1 when it has none.
func shownPercent(device audio.Device) int {
	percent, ok := device.Volume()
	if !ok {
		return -1
	}
	return percent
}

// keyPress is a press of a named key such as tea.KeyUp.
func keyPress(code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: code}
}

// typed is a press of a printable key, carrying its text.
func typed(r rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: r, Text: string(r)}
}

// columnGeometry returns the column width and the left edge of the centred
// column block, computed the way the layout does.
func columnGeometry(m model) (width, left int) {
	count := len(m.devices)
	width = m.columnWidthFor(count)
	block := count*width + 2*(count-1)
	return width, (m.width - block) / 2
}

// backgroundsIn joins every background colour in a rendered string, so two
// renders can be compared on background alone. The leading delimiter keeps a
// foreground such as "38;2;148;163;184" from matching on its own "48;".
func backgroundsIn(rendered string) string {
	colors := []string{}
	for _, match := range backgroundColor.FindAllStringSubmatch(rendered, -1) {
		colors = append(colors, match[1])
	}
	return strings.Join(colors, " ")
}

var backgroundColor = regexp.MustCompile(`(?:\x1b\[|;)(48;(?:2;\d+;\d+;\d+|5;\d+))`)

// relativeLuminance is enough to compare how bright two bar colours render.
func relativeLuminance(t *testing.T, style lipgloss.Style) float64 {
	t.Helper()
	color := style.GetForeground()
	if color == nil {
		t.Fatal("style has no foreground to measure")
	}
	r, g, b, _ := color.RGBA()
	return 0.2126*float64(r) + 0.7152*float64(g) + 0.0722*float64(b)
}

// foregroundOf returns the foreground colour spec a style emits, anchored to
// the start of an escape sequence. The spec is matched rather than the whole
// sequence because a bar cell combines the foreground and background into one.
func foregroundOf(t *testing.T, style lipgloss.Style) string {
	t.Helper()
	rendered := style.Render("x")
	match := foregroundColor.FindStringSubmatch(rendered)
	if match == nil {
		t.Fatalf("style rendered no foreground colour: %q", rendered)
	}
	return match[1]
}

var foregroundColor = regexp.MustCompile(`\x1b\[(?:[0-9;]*;)?(38;(?:2;\d+;\d+;\d+|5;\d+))`)
