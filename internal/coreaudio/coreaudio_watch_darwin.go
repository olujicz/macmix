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
// registryMu guards the C-side listener registry and is never taken by the
// callback.
var coreAudioWatchers = struct {
	subscribed sync.Map

	registryMu  sync.Mutex
	lifecycleMu sync.Mutex
	watching    int
}{}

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
	var message *C.char
	status := C.macmix_start_watching(&message)
	if status != 0 {
		coreAudioWatchers.registryMu.Unlock()
		return nil, takeCoreAudioError("watch devices", C.int(status), message)
	}
	coreAudioWatchers.watching++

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
			C.macmix_stop_watching()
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
	C.macmix_stop_watching()
	coreAudioWatchers.registryMu.Unlock()
}

// syncDeviceWatches keeps the per-device listeners in step with the device
// list. It is a no-op while nothing is watching.
func syncDeviceWatches() C.OSStatus {
	coreAudioWatchers.registryMu.Lock()
	defer coreAudioWatchers.registryMu.Unlock()
	if coreAudioWatchers.watching == 0 {
		return C.noErr
	}
	return C.macmix_sync_device_watches()
}

func disableCoreAudioWatches() {
	coreAudioWatchers.lifecycleMu.Lock()
	defer coreAudioWatchers.lifecycleMu.Unlock()
	stopAllCoreAudioWatches()
}
