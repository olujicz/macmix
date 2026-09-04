//go:build darwin && cgo

package coreaudio

// This file carries the //export callback, so cgo compiles its preamble as a
// second translation unit. It must therefore declare the watch entry points
// rather than define them; the definitions live in coreaudio_darwin.go.

/*
#include <CoreAudio/CoreAudio.h>

OSStatus macmix_start_watching(char **error_message);
OSStatus macmix_sync_device_watches(void);
void macmix_stop_watching(void);
*/
import "C"

import (
	"context"
	"sync"

	"github.com/olujicz/macmix/internal/audio"
)

var _ audio.Watcher = coreAudioBackend{}

// coreAudioWatchers fans Core Audio property notifications out to every
// subscriber. notifyMu guards the subscriber set and is the only lock a Core
// Audio thread ever takes; registryMu guards the C-side listener registry, so
// a callback can never block behind a call into Core Audio.
var coreAudioWatchers = struct {
	notifyMu   sync.Mutex
	subscribed map[chan struct{}]struct{}

	registryMu sync.Mutex
	watching   int
}{subscribed: map[chan struct{}]struct{}{}}

//export macmixNotifyChange
func macmixNotifyChange() {
	coreAudioWatchers.notifyMu.Lock()
	defer coreAudioWatchers.notifyMu.Unlock()
	for changes := range coreAudioWatchers.subscribed {
		// Coalesce: a subscriber that has not drained its last notification
		// does not need a second one, and the audio thread must not block.
		select {
		case changes <- struct{}{}:
		default:
		}
	}
}

// Watch registers Core Audio property listeners for the device list, the
// default output, and every device's level, and reports each change on the
// returned channel.
func (coreAudioBackend) Watch(ctx context.Context) (<-chan struct{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	coreAudioWatchers.registryMu.Lock()
	var message *C.char
	status := C.macmix_start_watching(&message)
	if status != 0 {
		coreAudioWatchers.registryMu.Unlock()
		return nil, takeCoreAudioError("watch devices", C.int(status), message)
	}
	coreAudioWatchers.watching++
	coreAudioWatchers.registryMu.Unlock()

	changes := make(chan struct{}, 1)
	coreAudioWatchers.notifyMu.Lock()
	coreAudioWatchers.subscribed[changes] = struct{}{}
	coreAudioWatchers.notifyMu.Unlock()

	go func() {
		<-ctx.Done()
		// Unsubscribe and close under the same lock the notifier sends
		// under, so a send can never race the close.
		coreAudioWatchers.notifyMu.Lock()
		delete(coreAudioWatchers.subscribed, changes)
		close(changes)
		coreAudioWatchers.notifyMu.Unlock()

		coreAudioWatchers.registryMu.Lock()
		defer coreAudioWatchers.registryMu.Unlock()
		coreAudioWatchers.watching--
		if coreAudioWatchers.watching <= 0 {
			coreAudioWatchers.watching = 0
			C.macmix_stop_watching()
		}
	}()
	return changes, nil
}

// Close releases every Core Audio listener MacMix registered.
func (coreAudioBackend) Close() error {
	coreAudioWatchers.registryMu.Lock()
	defer coreAudioWatchers.registryMu.Unlock()
	coreAudioWatchers.watching = 0
	C.macmix_stop_watching()
	return nil
}

// syncDeviceWatches keeps the per-device listeners in step with the device
// list. It is a no-op while nothing is watching.
func syncDeviceWatches() {
	coreAudioWatchers.registryMu.Lock()
	defer coreAudioWatchers.registryMu.Unlock()
	if coreAudioWatchers.watching == 0 {
		return
	}
	C.macmix_sync_device_watches()
}
