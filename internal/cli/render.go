package cli

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/olujicz/macmix/internal/audio"
)

// barWidth is the cell width of the volume bar; each cell is 5%.
const barWidth = 20

// styles uses the terminal's own 16 colours, so the output fits any theme.
// The colour profile writer strips them for pipes and NO_COLOR, and nothing
// depends on colour alone: the bar keeps its ░ track and states are words.
type styles struct {
	bold, dim, filled, track, muted, mark, errorMark, heading lipgloss.Style
}

func newStyles() styles {
	return styles{
		bold:      lipgloss.NewStyle().Bold(true),
		dim:       lipgloss.NewStyle().Faint(true),
		filled:    lipgloss.NewStyle().Foreground(lipgloss.Cyan),
		track:     lipgloss.NewStyle().Faint(true),
		muted:     lipgloss.NewStyle().Foreground(lipgloss.Yellow),
		mark:      lipgloss.NewStyle().Foreground(lipgloss.Green),
		errorMark: lipgloss.NewStyle().Foreground(lipgloss.Red).Bold(true),
		heading:   lipgloss.NewStyle().Bold(true),
	}
}

// deviceLine renders one output as "name  ██████░░░░  30%  muted", padding the
// name to nameWidth cells so a list lines up.
func (r *runner) deviceLine(device audio.Device, nameWidth int) string {
	name := device.Name
	if pad := nameWidth - lipgloss.Width(name); pad > 0 {
		name += strings.Repeat(" ", pad)
	}
	if device.IsDefaultOutput {
		name = r.style.bold.Render(name)
	}

	percent, ok := volumeOf(device)
	if !ok {
		return name + "  " + r.style.dim.Render("fixed volume")
	}
	muted, _ := mutedOf(device)
	line := fmt.Sprintf("%s  %s %4s", name, r.bar(percent, muted), fmt.Sprintf("%d%%", percent))
	if muted {
		line += "  " + r.style.muted.Render("muted")
	}
	return line
}

func (r *runner) bar(percent int, muted bool) string {
	cells := (percent*barWidth + 50) / 100
	if percent > 0 && cells == 0 {
		cells = 1 // any sound at all shows as sound
	}
	filled := strings.Repeat("█", cells)
	if muted {
		filled = r.style.dim.Render(filled)
	} else {
		filled = r.style.filled.Render(filled)
	}
	return filled + r.style.track.Render(strings.Repeat("░", barWidth-cells))
}

// printList renders every output with its number and a ● on the default:
//
//	1 ● MacBook Pro Speakers  ██████████░░░░░░░░░░  50%
//	2   AirPods Pro           ████░░░░░░░░░░░░░░░░  20%  muted
func (r *runner) printList(outputs []audio.Device) {
	nameWidth := 0
	for _, device := range outputs {
		nameWidth = max(nameWidth, lipgloss.Width(device.Name))
	}
	indexWidth := len(strconv.Itoa(len(outputs)))
	for i, device := range outputs {
		marker := " "
		if device.IsDefaultOutput {
			marker = r.style.mark.Render("●")
		}
		index := r.style.dim.Render(fmt.Sprintf("%*d", indexWidth, i+1))
		fmt.Fprintf(r.out, "%s %s %s\n", index, marker, r.deviceLine(device, nameWidth))
	}
}

func (r *runner) printHelp() error {
	h := r.style.heading.Render
	d := r.style.dim.Render
	fmt.Fprintf(r.out, `%s — a terminal audio mixer for macOS

%s
  macmix                   open the mixer
  macmix <command>         run one command and exit

%s
  up [step]                turn it up, 5%% by default
  down [step]              turn it down
  volume                   print the volume, 0 to 100
  volume 40                set it to 40%%
  volume +10, volume -10   change it by 10%%
  mute, unmute, toggle     mute, unmute, or flip mute

%s
  status                   show the output you are listening to
  list                     list every output; ● marks the default
  use <output>             switch to another output
  list --names             print only the names, one per line

%s
  -d, --device <output>    act on another output, not the default
  -j, --json               print JSON for scripts
  -q, --quiet              print nothing when it works
  -h, --help               show this help
  -v, --version            print the version

%s
  Name an output by its number from 'list', or by any part of its name:
  "macmix use airpods" or "macmix use 2".

%s
  macmix up                         %s
  macmix volume 30 -d tv            %s
  macmix use airpods                %s
  macmix completion fish | source   %s
`,
		h("MacMix"),
		h("Usage"),
		h("Volume"),
		h("Outputs"),
		h("Flags"),
		h("Outputs by name"),
		h("Examples"),
		d("# louder by 5%"),
		d("# set the TV to 30% without switching to it"),
		d("# play through your AirPods"),
		d("# tab completion; also bash and zsh"),
	)
	return nil
}
