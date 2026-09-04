package audio

import "context"

// Backend controls and reports audio outputs.
type Backend interface {
	List(context.Context) ([]Device, error)
	SetDefaultOutput(context.Context, string) error
	SetVolume(context.Context, string, int) error
	ToggleMute(context.Context, string) error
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

type OutputState struct {
	Channels int
	Volume   *float64
	Muted    *bool
}

type Device struct {
	UID             string
	Name            string
	IsDefaultOutput bool
	IsAlive         bool
	Output          *OutputState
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
