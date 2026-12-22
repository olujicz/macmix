// Package audio defines the backend-neutral types MacMix's mixer and CLI use
// to list and control audio outputs.
package audio

import (
	"context"
	"math"
)

// Backend controls and reports audio outputs.
type Backend interface {
	List(context.Context) ([]Device, error)
	SetDefaultOutput(context.Context, string) error
	SetVolume(context.Context, string, int) error
	// SetMute mutes or unmutes an output. It takes the wanted state rather
	// than toggling, so a mute pressed while the state changes elsewhere can
	// never land as an unmute.
	SetMute(ctx context.Context, uid string, muted bool) error
}

// Watcher is an optional Backend capability. A backend that
// implements it reports when the audio configuration changed underneath us —
// a device appearing or going away, the default output moving, or a level
// changing outside MacMix. A backend that cannot watch simply does not
// implement it, and the model falls back to polling.
type Watcher interface {
	// Watch returns a channel that receives a value on every change.
	// Notifications are coalesced: a receiver that is slow sees one
	// notification, not a backlog. Watching stops when ctx is done.
	Watch(ctx context.Context) (<-chan struct{}, error)
}

// OutputState is an output's channel count, volume and mute state. Volume and
// Muted are nil when the device does not expose them, as on a fixed-level
// output.
type OutputState struct {
	Channels int
	Volume   *float64
	Muted    *bool
}

// Device is one audio device as the backend reports it. Output is nil for a
// device with no output stream.
type Device struct {
	UID             string
	Name            string
	IsDefaultOutput bool
	IsAlive         bool
	Output          *OutputState
}

// Outputs returns the live output devices, in order, with every name passed
// through PrintableName. Device names are untrusted, so anything that shows
// devices should take them in through here.
func Outputs(devices []Device) []Device {
	outputs := make([]Device, 0, len(devices))
	for _, device := range devices {
		if device.IsAlive && device.Output != nil {
			device.Name = PrintableName(device.Name)
			outputs = append(outputs, device)
		}
	}
	return outputs
}

// Volume is the device's level as a whole percentage from 0 through 100. It
// reports false when there is no software volume, as on a fixed-level output.
func (d Device) Volume() (percent int, ok bool) {
	if d.Output == nil || d.Output.Volume == nil {
		return 0, false
	}
	return ClampPercent(int(math.Round(*d.Output.Volume * 100))), true
}

// Muted is the device's mute state. It reports false for ok when the device
// has no software mute.
func (d Device) Muted() (muted, ok bool) {
	if d.Output == nil || d.Output.Muted == nil {
		return false, false
	}
	return *d.Output.Muted, true
}

// ClampPercent clamps a volume percentage to the range 0 through 100.
func ClampPercent(percent int) int {
	if percent < 0 {
		return 0
	}
	if percent > 100 {
		return 100
	}
	return percent
}
