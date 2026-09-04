package main

import (
	"fmt"
	"io"
	"os"

	tea "charm.land/bubbletea/v2"
)

func main() {
	// os.Exit skips deferred calls, so the run itself lives in a function
	// that can clean up before main decides the exit status.
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "macmix:", err)
		os.Exit(1)
	}
}

func run() error {
	backend := newCoreAudioBackend()
	// Release any Core Audio listeners the backend registered, on every exit
	// path including a failed run.
	if closer, ok := backend.(io.Closer); ok {
		defer closer.Close()
	}

	_, err := tea.NewProgram(newModel(backend)).Run()
	return err
}
