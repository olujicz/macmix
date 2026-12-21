//go:build !darwin || !cgo

package coreaudio

import (
	"context"
	"errors"

	"github.com/olujicz/macmix/internal/audio"
)

var errCoreAudioUnavailable = errors.New("MacMix requires macOS with CGO enabled")

type unavailableBackend struct{}

// NewBackend returns a backend that reports Core Audio is unavailable.
func NewBackend() audio.Backend { return unavailableBackend{} }

func (unavailableBackend) List(context.Context) ([]audio.Device, error) {
	return nil, errCoreAudioUnavailable
}

func (unavailableBackend) SetDefaultOutput(context.Context, string) error {
	return errCoreAudioUnavailable
}

func (unavailableBackend) SetVolume(context.Context, string, int) error {
	return errCoreAudioUnavailable
}

func (unavailableBackend) SetMute(context.Context, string, bool) error {
	return errCoreAudioUnavailable
}
