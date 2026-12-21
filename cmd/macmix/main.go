package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"

	tea "charm.land/bubbletea/v2"
	"github.com/olujicz/macmix/internal/coreaudio"
	"github.com/olujicz/macmix/internal/tui"
)

// version is set at release time with -ldflags "-X main.version=...".
var version = ""

func main() {
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "usage: macmix [-version]")
		fmt.Fprintln(flag.CommandLine.Output(), "\nMacMix is a terminal audio mixer for macOS. Press ? inside it for controls.")
	}
	flag.Parse()
	if flag.NArg() > 0 {
		flag.Usage()
		os.Exit(2)
	}
	if *showVersion {
		fmt.Println("macmix", resolveVersion())
		return
	}

	// os.Exit skips deferred calls, so the run itself lives in a function
	// that can clean up before main decides the exit status.
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "macmix:", err)
		os.Exit(1)
	}
}

// resolveVersion prefers the release-time version, then the module version Go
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
