//go:build !darwin || !cgo

package coreaudio

import (
	"context"
	"errors"
	"testing"
)

func TestUnavailableBackendExplainsWhyCoreAudioIsUnavailable(t *testing.T) {
	_, err := newCoreAudioBackend().List(context.Background())
	if !errors.Is(err, errCoreAudioUnavailable) {
		t.Fatalf("List() error = %v, want %v", err, errCoreAudioUnavailable)
	}
}
