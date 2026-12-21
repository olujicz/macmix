//go:build darwin && cgo

package coreaudio

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/olujicz/macmix/internal/audio"
)

func TestCoreAudioListReturnsUsableOutputRecords(t *testing.T) {
	devices, err := (coreAudioBackend{}).List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	for _, device := range devices {
		if strings.TrimSpace(device.UID) == "" {
			t.Error("List() returned a device with an empty UID")
		}
		if strings.TrimSpace(device.Name) == "" {
			t.Errorf("List() returned %q with an empty name", device.UID)
		}
		if !device.IsAlive {
			t.Errorf("List() returned dead device %q", device.UID)
		}
		if device.Output == nil || device.Output.Channels < 1 {
			t.Errorf("List() returned %q without output channels: %#v", device.UID, device.Output)
		}
	}
}

func TestCoreAudioMutationsRejectUnknownUIDWithoutChangingAudio(t *testing.T) {
	backend := coreAudioBackend{}
	for name, operation := range map[string]func(context.Context) error{
		"volume": func(ctx context.Context) error {
			return backend.SetVolume(ctx, "macmix-invalid-device", 50)
		},
		"mute": func(ctx context.Context) error {
			return backend.SetMute(ctx, "macmix-invalid-device", true)
		},
		"default": func(ctx context.Context) error {
			return backend.SetDefaultOutput(ctx, "macmix-invalid-device")
		},
	} {
		t.Run(name, func(t *testing.T) {
			if err := operation(context.Background()); err == nil {
				t.Fatal("operation returned nil error for an unknown UID")
			}
		})
	}
}

func TestClampPercent(t *testing.T) {
	for input, want := range map[int]int{-5: 0, 0: 0, 45: 45, 100: 100, 105: 100} {
		if got := audio.ClampPercent(input); got != want {
			t.Errorf("audio.ClampPercent(%d) = %d, want %d", input, got, want)
		}
	}
}

func TestUsableSoftwareControlRequiresAWritableProperty(t *testing.T) {
	for _, testCase := range []struct {
		hasProperty int
		settable    int
		want        bool
	}{
		{hasProperty: 0, settable: 0, want: false},
		{hasProperty: 1, settable: 0, want: false},
		{hasProperty: 0, settable: 1, want: false},
		{hasProperty: 1, settable: 1, want: true},
	} {
		if got := usableSoftwareControl(testCase.hasProperty, testCase.settable); got != testCase.want {
			t.Errorf("usableSoftwareControl(%d, %d) = %t, want %t",
				testCase.hasProperty, testCase.settable, got, testCase.want)
		}
	}
}
func TestCoreAudioMethodsHonorCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	backend := coreAudioBackend{}
	if err := backend.SetVolume(ctx, "unused", 50); !errors.Is(err, context.Canceled) {
		t.Fatalf("SetVolume(canceled) error = %v, want context.Canceled", err)
	}
	if err := backend.SetMute(ctx, "unused", true); !errors.Is(err, context.Canceled) {
		t.Fatalf("SetMute(canceled) error = %v, want context.Canceled", err)
	}
	if err := backend.SetDefaultOutput(ctx, "unused"); !errors.Is(err, context.Canceled) {
		t.Fatalf("SetDefaultOutput(canceled) error = %v, want context.Canceled", err)
	}
}
