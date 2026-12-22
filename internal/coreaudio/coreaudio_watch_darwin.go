//go:build darwin && cgo

package coreaudio

// This file carries the //export callback, so cgo compiles its preamble as a
// second translation unit. It must therefore declare the watch entry points
// rather than define them; the definitions live in coreaudio_darwin.go.

/*
#include <CoreAudio/CoreAudio.h>
#include <stdint.h>
#include <stdlib.h>

OSStatus macmix_read_device_ids(AudioDeviceID **ids, uint32_t *count);
OSStatus macmix_watch_system(char **error_message);
void macmix_unwatch_system(void);
OSStatus macmix_watch_device(AudioDeviceID device, int *channels);
void macmix_unwatch_device(AudioDeviceID device, int channels);
*/
import "C"

import (
	"context"
	"slices"
	"sync"
	"unsafe"

	"github.com/olujicz/macmix/internal/audio"
)

var _ audio.Watcher = coreAudioBackend{}

type coreAudioSubscriber struct {
	changes chan struct{}
	done    chan struct{}

	mu     sync.Mutex
	closed bool
	once   sync.Once
}

func (subscriber *coreAudioSubscriber) notify() {
	// TryLock is intentional: this function runs on a Core Audio callback
	// thread. Missing one notification is safe because polling remains active.
	if !subscriber.mu.TryLock() {
		return
	}
	defer subscriber.mu.Unlock()
	if subscriber.closed {
		return
	}
	select {
	case subscriber.changes <- struct{}{}:
	default:
	}
}

func (subscriber *coreAudioSubscriber) close() {
	subscriber.mu.Lock()
	defer subscriber.mu.Unlock()
	if subscriber.closed {
		return
	}
	subscriber.closed = true
	close(subscriber.done)
	close(subscriber.changes)
}

// coreAudioWatchers fans Core Audio property notifications out to every
// subscriber. sync.Map keeps the callback off a blocking subscriber-set lock;
// registryMu guards the listener registry and is never taken by the callback.
var coreAudioWatchers = struct {
	subscribed sync.Map

	registryMu  sync.Mutex
	lifecycleMu sync.Mutex
	watching    int
	// systemWatched is set while the device-list listeners are registered.
	systemWatched bool
	// devices holds each watched device's ID and the number of channels its
	// listeners cover.
	devices map[uint32]int
}{devices: make(map[uint32]int)}

//export macmixNotifyChange
func macmixNotifyChange() {
	coreAudioWatchers.subscribed.Range(func(_, value any) bool {
		value.(*coreAudioSubscriber).notify()
		return true
	})
}

// Watch registers Core Audio property listeners for the device list, the
// default output, and every device's level, and reports each change on the
// returned channel.
func (coreAudioBackend) Watch(ctx context.Context) (<-chan struct{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	coreAudioWatchers.lifecycleMu.Lock()
	defer coreAudioWatchers.lifecycleMu.Unlock()
	coreAudioWatchers.registryMu.Lock()
	if !coreAudioWatchers.systemWatched {
		var message *C.char
		if C.macmix_watch_system(&message) != C.noErr {
			coreAudioWatchers.registryMu.Unlock()
			return nil, takeCoreAudioError("watch devices", message)
		}
		coreAudioWatchers.systemWatched = true
	}
	coreAudioWatchers.watching++
	syncDeviceWatchesLocked()

	subscriber := &coreAudioSubscriber{
		changes: make(chan struct{}, 1),
		done:    make(chan struct{}),
	}
	coreAudioWatchers.subscribed.Store(subscriber, subscriber)
	coreAudioWatchers.registryMu.Unlock()

	go func() {
		select {
		case <-ctx.Done():
		case <-subscriber.done:
		}
		releaseCoreAudioSubscriber(subscriber)
	}()
	return subscriber.changes, nil
}

func releaseCoreAudioSubscriber(subscriber *coreAudioSubscriber) {
	subscriber.once.Do(func() {
		coreAudioWatchers.subscribed.Delete(subscriber)
		subscriber.close()

		coreAudioWatchers.registryMu.Lock()
		defer coreAudioWatchers.registryMu.Unlock()
		if coreAudioWatchers.watching > 0 {
			coreAudioWatchers.watching--
		}
		if coreAudioWatchers.watching == 0 {
			removeListenersLocked()
		}
	})
}

// Close releases every Core Audio listener MacMix registered.
func (coreAudioBackend) Close() error {
	coreAudioWatchers.lifecycleMu.Lock()
	defer coreAudioWatchers.lifecycleMu.Unlock()
	stopAllCoreAudioWatches()
	return nil
}

func stopAllCoreAudioWatches() {
	coreAudioWatchers.subscribed.Range(func(_, value any) bool {
		releaseCoreAudioSubscriber(value.(*coreAudioSubscriber))
		return true
	})
	coreAudioWatchers.registryMu.Lock()
	coreAudioWatchers.watching = 0
	removeListenersLocked()
	coreAudioWatchers.registryMu.Unlock()
}

// removeListenersLocked releases every registered listener. The caller holds
// registryMu.
func removeListenersLocked() {
	reconcileDeviceWatches(coreAudioWatchers.devices, nil, watchDevice, unwatchDevice)
	if coreAudioWatchers.systemWatched {
		C.macmix_unwatch_system()
		coreAudioWatchers.systemWatched = false
	}
}

// syncDeviceWatches keeps the per-device listeners in step with the device
// list. It is a no-op while nothing is watching.
func syncDeviceWatches() {
	coreAudioWatchers.registryMu.Lock()
	defer coreAudioWatchers.registryMu.Unlock()
	if coreAudioWatchers.watching > 0 {
		syncDeviceWatchesLocked()
	}
}

// syncDeviceWatchesLocked is syncDeviceWatches for a caller that already holds
// registryMu. If the device list cannot be read, the listeners stay as they
// are until the next sync.
func syncDeviceWatchesLocked() {
	var ids *C.AudioDeviceID
	var count C.uint32_t
	if C.macmix_read_device_ids(&ids, &count) != C.noErr {
		return
	}
	defer C.free(unsafe.Pointer(ids))
	current := make([]uint32, 0, int(count))
	for _, id := range unsafe.Slice(ids, int(count)) {
		current = append(current, uint32(id))
	}
	reconcileDeviceWatches(coreAudioWatchers.devices, current, watchDevice, unwatchDevice)
}

func watchDevice(id uint32) (channels int, ok bool) {
	var covered C.int
	status := C.macmix_watch_device(C.AudioDeviceID(id), &covered)
	return int(covered), status == C.noErr
}

func unwatchDevice(id uint32, channels int) {
	C.macmix_unwatch_device(C.AudioDeviceID(id), C.int(channels))
}

// reconcileDeviceWatches makes watched match the current devices. A device
// that cannot be watched is left out and tried again on the next sync, so one
// bad device never costs the others their live updates; the poll covers it
// until then.
func reconcileDeviceWatches(
	watched map[uint32]int,
	current []uint32,
	watch func(id uint32) (channels int, ok bool),
	unwatch func(id uint32, channels int),
) {
	for id, channels := range watched {
		if !slices.Contains(current, id) {
			unwatch(id, channels)
			delete(watched, id)
		}
	}
	for _, id := range current {
		if _, ok := watched[id]; ok {
			continue
		}
		if channels, ok := watch(id); ok {
			watched[id] = channels
		}
	}
}
