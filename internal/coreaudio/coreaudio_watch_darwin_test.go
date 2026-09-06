//go:build darwin && cgo

package coreaudio

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/olujicz/macmix/internal/audio"
)

// The Core Audio backend must offer the optional watch capability, and
// registering and releasing listeners must be safe to repeat.
func TestCoreAudioBackendWatchesAndReleasesListeners(t *testing.T) {
	backend := NewBackend()
	watcher, ok := backend.(audio.Watcher)
	if !ok {
		t.Fatal("Core Audio backend does not implement audio.Watcher")
	}
	closer, ok := backend.(interface{ Close() error })
	if !ok {
		t.Fatal("Core Audio backend cannot release its listeners")
	}
	defer closer.Close()

	ctx, cancel := context.WithCancel(context.Background())
	changes, err := watcher.Watch(ctx)
	if err != nil {
		t.Skipf("Core Audio is unavailable on this host: %v", err)
	}
	if changes == nil {
		t.Fatal("Watch returned no change channel")
	}

	// Listing re-syncs the per-device listeners; it must stay safe to repeat.
	for range 3 {
		if _, err := backend.List(ctx); err != nil {
			t.Fatalf("List while watching: %v", err)
		}
	}

	cancel()
	deadline := time.After(3 * time.Second)
	for {
		select {
		case _, open := <-changes:
			if !open {
				// Closing twice must not panic.
				if err := closer.Close(); err != nil {
					t.Fatalf("Close: %v", err)
				}
				return
			}
		case <-deadline:
			t.Fatal("change channel was not closed after the watch was cancelled")
		}
	}
}

func TestCoreAudioCloseEndsAWatchWithBackgroundContext(t *testing.T) {
	backend := NewBackend()
	watcher := backend.(audio.Watcher)
	closer := backend.(interface{ Close() error })

	changes, err := watcher.Watch(context.Background())
	if err != nil {
		t.Skipf("Core Audio is unavailable on this host: %v", err)
	}
	if err := closer.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	select {
	case _, open := <-changes:
		if open {
			t.Fatal("change channel remained open after Close")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("change channel was not closed by Close")
	}
}

func TestCoreAudioNotificationDoesNotWaitForSubscriberTeardown(t *testing.T) {
	subscriber := &coreAudioSubscriber{
		changes: make(chan struct{}, 1),
		done:    make(chan struct{}),
	}
	coreAudioWatchers.subscribed.Store(subscriber, subscriber)
	defer func() {
		coreAudioWatchers.subscribed.Delete(subscriber)
		subscriber.mu.Unlock()
		subscriber.close()
	}()

	subscriber.mu.Lock()
	finished := make(chan struct{})
	go func() {
		macmixNotifyChange()
		close(finished)
	}()

	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("Core Audio notification waited for subscriber teardown")
	}
}

// This one moves the machine's actual output volume, so it stays opt-in.
// Run it with:
// MACMIX_LIVE_AUDIO=1 just test -run TestCoreAudioNotifiesOnExternalVolumeChange
func TestCoreAudioNotifiesOnExternalVolumeChange(t *testing.T) {
	if os.Getenv("MACMIX_LIVE_AUDIO") != "1" {
		t.Skip("set MACMIX_LIVE_AUDIO=1 to run tests that change the system volume")
	}

	current, err := exec.Command("osascript", "-e", "output volume of (get volume settings)").Output()
	if err != nil {
		t.Skipf("cannot read the system volume: %v", err)
	}
	original := strings.TrimSpace(string(current))
	setSystemVolume := func(value string) {
		exec.Command("osascript", "-e", "set volume output volume "+value).Run()
	}
	defer setSystemVolume(original)

	backend := NewBackend()
	defer backend.(interface{ Close() error }).Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	changes, err := backend.(audio.Watcher).Watch(ctx)
	if err != nil {
		t.Skipf("Core Audio is unavailable on this host: %v", err)
	}
	if _, err := backend.List(ctx); err != nil {
		t.Fatalf("List: %v", err)
	}

	target := "37"
	if original == target {
		target = "43"
	}
	setSystemVolume(target)

	select {
	case <-changes:
	case <-time.After(5 * time.Second):
		t.Fatal("no notification within 5s of an external volume change")
	}
}
