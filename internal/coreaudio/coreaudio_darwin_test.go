//go:build darwin && cgo

package coreaudio

import (
	"context"
	"encoding/binary"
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

// A device unplugged between the size query and the read makes Core Audio
// return fewer IDs than were allocated; the rest of the buffer is garbage.
func TestDeviceCountComesFromTheReturnedSize(t *testing.T) {
	for _, tc := range []struct {
		name               string
		capacity, returned uint32
		want               int
		ok                 bool
	}{
		{name: "unchanged", capacity: 12, returned: 12, want: 3, ok: true},
		{name: "one device left", capacity: 12, returned: 8, want: 2, ok: true},
		{name: "all devices left", capacity: 12, returned: 0, want: 0, ok: true},
		{name: "partial ID", capacity: 12, returned: 10},
		{name: "more than allocated", capacity: 12, returned: 16},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := countDeviceIDs(tc.capacity, tc.returned)
			if got != tc.want || ok != tc.ok {
				t.Fatalf("countDeviceIDs(%d, %d) = %d, %t; want %d, %t", tc.capacity, tc.returned, got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestChannelCountStaysInsideTheReturnedBufferList(t *testing.T) {
	// bufferList lays out an AudioBufferList that claims a number of buffers
	// and holds one buffer per entry in channels.
	bufferList := func(claimed uint32, channels ...uint32) []byte {
		data := binary.NativeEndian.AppendUint32(nil, claimed)
		data = append(data, 0, 0, 0, 0) // padding before the first buffer
		for _, count := range channels {
			data = binary.NativeEndian.AppendUint32(data, count)
			data = append(data, make([]byte, 12)...) // byte size and data pointer
		}
		return data
	}
	for _, tc := range []struct {
		name string
		data []byte
		want int
		ok   bool
	}{
		{name: "one stereo buffer", data: bufferList(1, 2), want: 2, ok: true},
		{name: "two mono buffers", data: bufferList(2, 1, 1), want: 2, ok: true},
		{name: "no buffers", data: bufferList(0), want: 0, ok: true},
		{name: "count without buffers", data: bufferList(0)[:4], want: 0, ok: true},
		{name: "nothing returned", data: nil, want: 0, ok: true},
		{name: "claims more than it holds", data: bufferList(3, 2)},
		{name: "claims buffers but holds none", data: bufferList(1)[:4]},
		{name: "shorter than its header", data: []byte{1, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := countChannels(tc.data)
			if got != tc.want || ok != tc.ok {
				t.Fatalf("countChannels = %d, %t; want %d, %t", got, ok, tc.want, tc.ok)
			}
		})
	}
}

// A device's owner can choose its UID, and errors end up on the terminal.
func TestErrorsNeverCarryControlCharactersFromAUID(t *testing.T) {
	err := (coreAudioBackend{}).SetVolume(context.Background(), "macmix-invalid\x1b]0;pwned\x07", 50)
	if err == nil {
		t.Fatal("SetVolume returned nil error for an unknown UID")
	}
	if strings.ContainsAny(err.Error(), "\x1b\x07") || !strings.Contains(err.Error(), "macmix-invalid") {
		t.Fatalf("error = %q, want the UID without its control characters", err)
	}
}

// Volume and mute are read from the controls a write would change: the main
// one when it is writable, and otherwise the channels.
func TestReadsUseTheControlsThatWritesChange(t *testing.T) {
	for _, tc := range []struct {
		name         string
		mainWritable bool
		first, last  uint32
	}{
		{name: "writable main", mainWritable: true, first: 0, last: 0},
		{name: "read-only or missing main", mainWritable: false, first: 1, last: 2},
	} {
		if first, last := controlRange(tc.mainWritable, 2); first != tc.first || last != tc.last {
			t.Errorf("%s: controlRange = %d to %d, want %d to %d", tc.name, first, last, tc.first, tc.last)
		}
	}
}

func TestOutputIsMutedOnlyWhenEveryControlIs(t *testing.T) {
	for _, tc := range []struct {
		muted, controls int
		want            bool
	}{
		{muted: 1, controls: 1, want: true},
		{muted: 2, controls: 2, want: true},
		{muted: 1, controls: 2, want: false},
		{muted: 0, controls: 2, want: false},
		{muted: 0, controls: 0, want: false},
	} {
		if got := allMuted(tc.muted, tc.controls); got != tc.want {
			t.Errorf("allMuted(%d, %d) = %t, want %t", tc.muted, tc.controls, got, tc.want)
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
