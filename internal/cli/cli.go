// Package cli implements MacMix's one-shot commands, such as "macmix up" and
// "macmix use airpods". Running macmix with no arguments opens the mixer
// instead; that path does not go through this package.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/colorprofile"
	"github.com/olujicz/macmix/internal/audio"
)

// defaultStep is how far "up" and "down" move the volume without an
// explicit step. It matches the mixer's arrow keys.
const defaultStep = 5

// Options carries process-level details the commands need.
type Options struct {
	// Version is printed by "macmix version".
	Version string
	// Environ decides colour support (NO_COLOR, CLICOLOR_FORCE, TERM). Nil
	// means the process environment.
	Environ []string
}

// Exit statuses.
const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

// usageError is a mistake in how macmix was called, as opposed to a failure
// talking to Core Audio. It exits 2 and points at the help.
type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func usagef(format string, args ...any) error {
	return usageError{msg: fmt.Sprintf(format, args...)}
}

type runner struct {
	ctx     context.Context
	backend audio.Backend
	out     io.Writer
	opts    Options
	style   styles

	device  string
	json    bool
	quiet   bool
	names   bool
	help    bool
	version bool
}

// Run executes one command and returns the process exit status.
func Run(ctx context.Context, backend audio.Backend, args []string, stdout, stderr io.Writer, opts Options) int {
	out := colorprofile.NewWriter(stdout, opts.Environ)
	errOut := colorprofile.NewWriter(stderr, opts.Environ)
	r := &runner{ctx: ctx, backend: backend, out: out, opts: opts, style: newStyles()}

	err := r.run(args)
	if err == nil {
		return exitOK
	}
	fmt.Fprintf(errOut, "%s %s\n", r.style.errorMark.Render("✗"), err)
	var usage usageError
	if errors.As(err, &usage) {
		fmt.Fprintf(errOut, "  %s\n", r.style.dim.Render("Run 'macmix help' to see every command."))
		return exitUsage
	}
	return exitError
}

func (r *runner) run(args []string) error {
	positional, err := r.parseFlags(args)
	if err != nil {
		return err
	}
	if r.help {
		return r.printHelp()
	}
	if r.quiet {
		// Errors go to stderr, so they still print.
		r.out = io.Discard
	}
	switch {
	case r.version:
		return r.printVersion()
	case len(positional) == 0:
		// "macmix --json" or "macmix -d airpods" with no command.
		return r.status(nil)
	}

	name, rest := positional[0], positional[1:]
	cmd, ok := lookupCommand(name)
	if !ok {
		if suggestion := suggestCommand(name); suggestion != "" {
			return usagef("unknown command %q. Did you mean %q?", name, suggestion)
		}
		return usagef("unknown command %q", name)
	}
	return cmd.run(r, rest)
}

// parseFlags accepts flags anywhere on the line, so "macmix up 10 -d airpods"
// and "macmix -d airpods up 10" mean the same thing. A signed number such as
// -10 is a volume change, not a flag.
func (r *runner) parseFlags(args []string) ([]string, error) {
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--":
			return append(positional, args[i+1:]...), nil
		case arg == "-d" || arg == "--device":
			if i+1 >= len(args) || args[i+1] == "" {
				return nil, usagef("%s needs an output name, for example: %s airpods", arg, arg)
			}
			i++
			r.device = args[i]
		case strings.HasPrefix(arg, "--device="):
			r.device = strings.TrimPrefix(arg, "--device=")
			if r.device == "" {
				return nil, usagef("--device needs an output name")
			}
		case arg == "-j" || arg == "--json":
			r.json = true
		case arg == "-q" || arg == "--quiet":
			r.quiet = true
		case arg == "--names":
			r.names = true
		case arg == "-h" || arg == "--help" || arg == "-help":
			r.help = true
		case arg == "-v" || arg == "--version" || arg == "-version":
			r.version = true
		case isSignedNumber(arg):
			positional = append(positional, arg)
		case strings.HasPrefix(arg, "-") && arg != "-":
			return nil, usagef("unknown flag %q", arg)
		default:
			positional = append(positional, arg)
		}
	}
	return positional, nil
}

func isSignedNumber(arg string) bool {
	if len(arg) < 2 || (arg[0] != '-' && arg[0] != '+') {
		return false
	}
	_, err := strconv.Atoi(strings.TrimSuffix(arg[1:], "%"))
	return err == nil
}

type command struct {
	names   []string
	summary string
	run     func(*runner, []string) error
}

var commands = []command{
	{[]string{"status", "st"}, "show the current output", (*runner).status},
	{[]string{"list", "ls", "outputs"}, "list every output", (*runner).list},
	{[]string{"volume", "vol"}, "print or set the volume", (*runner).volume},
	{[]string{"up", "louder"}, "turn the volume up", (*runner).up},
	{[]string{"down", "quieter"}, "turn the volume down", (*runner).down},
	{[]string{"mute"}, "mute the output", (*runner).mute},
	{[]string{"unmute"}, "unmute the output", (*runner).unmute},
	{[]string{"toggle"}, "toggle mute", (*runner).toggle},
	{[]string{"use", "switch"}, "make another output the default", (*runner).use},
	{[]string{"completion"}, "print a shell completion script", (*runner).completion},
	{[]string{"help"}, "show help", func(r *runner, _ []string) error { return r.printHelp() }},
	{[]string{"version"}, "print the version", func(r *runner, _ []string) error { return r.printVersion() }},
}

func lookupCommand(name string) (command, bool) {
	name = strings.ToLower(name)
	for _, cmd := range commands {
		if slices.Contains(cmd.names, name) {
			return cmd, true
		}
	}
	return command{}, false
}

// suggestCommand returns the command name closest to a typo, or "".
func suggestCommand(name string) string {
	name = strings.ToLower(name)
	best, bestDistance := "", 3
	for _, cmd := range commands {
		for _, candidate := range cmd.names {
			if d := editDistance(name, candidate); d < bestDistance {
				best, bestDistance = cmd.names[0], d
			}
		}
	}
	return best
}

func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}

func noArgs(name string, args []string) error {
	if len(args) > 0 {
		return usagef("%s takes no arguments, got %q", name, strings.Join(args, " "))
	}
	return nil
}

func (r *runner) printVersion() error {
	fmt.Fprintln(r.out, "macmix", r.opts.Version)
	return nil
}
