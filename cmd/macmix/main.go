// Command macmix is a terminal audio mixer for macOS. With no arguments it
// opens the interactive mixer; with arguments it runs a one-shot command.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime/debug"

	tea "charm.land/bubbletea/v2"
	"github.com/olujicz/macmix/internal/cli"
	"github.com/olujicz/macmix/internal/coreaudio"
	"github.com/olujicz/macmix/internal/tui"
)

// version overrides the reported version. It is empty unless a build sets it
// with -ldflags "-X main.version=...".
var version = ""

func main() {
	// Any argument means a one-shot command such as "macmix up"; none opens
	// the mixer.
	if len(os.Args) > 1 {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		code := cli.Run(ctx, coreaudio.NewBackend(), os.Args[1:], os.Stdout, os.Stderr,
			cli.Options{Version: resolveVersion()})
		stop()
		os.Exit(code)
	}

	// os.Exit skips deferred calls, so the run itself lives in a function
	// that can clean up before main decides the exit status.
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "macmix:", err)
		os.Exit(1)
	}
}

// resolveVersion prefers the version override, then the module version Go
// stamps into the binary (a tag, or a pseudo-version for a local build).
func resolveVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

func run() error {
	backend := coreaudio.NewBackend()
	// Release any Core Audio listeners the backend registered, on every exit
	// path including a failed run.
	if closer, ok := backend.(io.Closer); ok {
		defer closer.Close()
	}

	_, err := tea.NewProgram(tui.NewModel(backend)).Run()
	return err
}
