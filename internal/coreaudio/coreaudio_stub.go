//go:build !darwin || !cgo

package coreaudio

import (
	"context"
	"errors"
)

var errCoreAudioUnavailable = errors.New("MacMix requires macOS with CGO enabled")

type unavailableBackend struct{}

func newCoreAudioBackend() MixerBackend { return unavailableBackend{} }

func (unavailableBackend) List(context.Context) ([]Device, error) {
	return nil, errCoreAudioUnavailable
}

func (unavailableBackend) SetDefaultOutput(context.Context, string) error {
	return errCoreAudioUnavailable
}

func (unavailableBackend) SetVolume(context.Context, string, int) error {
	return errCoreAudioUnavailable
}

func (unavailableBackend) ToggleMute(context.Context, string) error {
	return errCoreAudioUnavailable
}
