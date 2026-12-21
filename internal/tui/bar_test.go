package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/olujicz/macmix/internal/audio"
)

func TestVerticalBarFillsFromBottom(t *testing.T) {
	got := verticalBar(50, 4)
	want := []bool{false, false, true, true}

	if len(got) != len(want) {
		t.Fatalf("verticalBar() returned %d rows, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("verticalBar()[%d] = %t, want %t", i, got[i], want[i])
		}
	}
}

func TestVerticalBarFillResolvesStepsSmallerThanOneRow(t *testing.T) {
	silent := verticalBarFill(0, barHeight)
	if silent[barHeight-1] != 0 {
		t.Fatalf("verticalBarFill(0, %d) bottom row = %d, want an empty row", barHeight, silent[barHeight-1])
	}
	quiet := verticalBarFill(5, barHeight)
	if quiet[barHeight-1] == 0 || quiet[barHeight-1] >= barFillLevels {
		t.Fatalf("verticalBarFill(5, %d) bottom row = %d, want a partial row", barHeight, quiet[barHeight-1])
	}
	louder := verticalBarFill(10, barHeight)
	if louder[barHeight-1] != barFillLevels {
		t.Fatalf("verticalBarFill(10, %d) bottom row = %d, want a full row", barHeight, louder[barHeight-1])
	}
}

func TestPartialGlyphsCoverEveryFillBelowFull(t *testing.T) {
	if got := len([]rune(barPartialGlyphs)); got != barFillLevels-1 {
		t.Fatalf("barPartialGlyphs has %d glyphs, want %d for fills 1..%d", got, barFillLevels-1, barFillLevels-1)
	}
	for fill := 1; fill < barFillLevels; fill++ {
		if got := barGlyph(fill, false); got == "█" || got == " " {
			t.Errorf("barGlyph(%d) = %q, want a partial-height block", fill, got)
		}
	}
	if got := barGlyph(barFillLevels, false); got != "█" {
		t.Fatalf("barGlyph(%d) = %q, want a full block", barFillLevels, got)
	}
}

// Warning bands start at 81% (amber) and 95% (red).
func TestVolumeBand(t *testing.T) {
	for _, test := range []struct {
		name    string
		percent int
		row     int
		want    string
	}{
		{name: "full bar bottom", percent: 100, row: 3, want: "green"},
		{name: "full bar below amber", percent: 100, row: 2, want: "green"},
		{name: "full bar amber", percent: 100, row: 1, want: "amber"},
		{name: "full bar red", percent: 100, row: 0, want: "red"},
		{name: "80 percent stays green", percent: 80, row: 2, want: "green"},
		{name: "81 percent turns amber", percent: 81, row: 2, want: "amber"},
		{name: "70 percent does not warn", percent: 70, row: 2, want: "green"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := volumeBand(test.percent, test.row, barHeight); got != test.want {
				t.Errorf("volumeBand(%d, %d, %d) = %q, want %q", test.percent, test.row, barHeight, got, test.want)
			}
		})
	}
}

func TestScaleMarkerUsesVisualMiddleRowForEvenBars(t *testing.T) {
	if got := scaleMarker(4, 10); got != " 50" {
		t.Fatalf("scaleMarker(4, 10) = %q, want midpoint marker", got)
	}
	if got := scaleMarker(5, 10); got == " 50" {
		t.Fatalf("scaleMarker(5, 10) = %q, want midpoint marker one row higher", got)
	}
}

func TestFocusedBarCellUsesAccentFrameWithoutRailOrReverseVideo(t *testing.T) {
	device := named("External Headphones", vol(0.5))

	focused := (model{}).renderBarCell(device, 4, true, false, columnWidth, barHeight)
	if strings.Contains(focused, "▌") {
		t.Fatalf("focused bar cell = %q, should not contain redundant focus rail", focused)
	}
	if strings.Contains(focused, "\x1b[7m") {
		t.Fatalf("focused bar cell = %q, want no reverse-video styling", focused)
	}
	if !strings.Contains(focused, "│") {
		t.Fatalf("focused bar cell = %q, want framed bar", focused)
	}

	normal := (model{}).renderBarCell(device, 4, false, false, columnWidth, barHeight)
	if strings.Contains(normal, "▌") {
		t.Fatalf("normal bar cell = %q, should not contain focus rail", normal)
	}
}

func TestBarCellHasFrameCaps(t *testing.T) {
	device := named("", vol(0.5))

	top := (model{}).renderBarCell(device, 0, false, false, columnWidth, barHeight)
	bottom := (model{}).renderBarCell(device, barHeight-1, false, false, columnWidth, barHeight)
	if !strings.Contains(top, "┌") || !strings.Contains(top, "┐") {
		t.Fatalf("top bar cell = %q, want rounded top frame", top)
	}
	if !strings.Contains(bottom, "└") || !strings.Contains(bottom, "┘") {
		t.Fatalf("bottom bar cell = %q, want rounded bottom frame", bottom)
	}
}

func TestFixedLevelOutputUsesDisabledBarAndStatus(t *testing.T) {
	device := named("HDMI Display", fixedLevel())
	m := model{devices: []audio.Device{device}}

	cell := m.renderBarCell(device, 4, false, false, columnWidth, barHeight)
	if !strings.Contains(cell, "·") {
		t.Fatalf("fixed-level bar cell = %q, want disabled glyphs", cell)
	}
	if strings.Contains(cell, "░") {
		t.Fatalf("fixed-level bar cell = %q, should not look like zero volume", cell)
	}
	if !strings.Contains(m.renderColumns(), "FIXED") {
		t.Fatalf("fixed-level columns = %q, want FIXED status", m.renderColumns())
	}
}

func TestMutedBarUsesDistinctPatternedFill(t *testing.T) {
	device := named("", vol(0.5), withMute(true))

	cell := (model{}).renderBarCell(device, barHeight-2, false, false, columnWidth, barHeight)
	if !strings.Contains(cell, "▒") {
		t.Fatalf("muted bar cell = %q, want patterned muted fill", cell)
	}
	if strings.Contains(cell, "█") {
		t.Fatalf("muted bar cell = %q, should not use active fill glyph", cell)
	}
}

func TestFocusedVolumeBarShowsScaleMarkers(t *testing.T) {
	device := named("", vol(0.5))

	for _, test := range []struct {
		name string
		row  int
		want string
	}{
		{name: "top", row: 0, want: "100"},
		{name: "middle", row: (barHeight - 1) / 2, want: "50"},
		{name: "bottom", row: barHeight - 1, want: "0"},
	} {
		row := ansi.Strip((model{}).renderBarCell(device, test.row, true, false, columnWidth, barHeight))
		if !strings.Contains(row, test.want) {
			t.Errorf("%s scale row = %q, want its scale marker", test.name, row)
		}
	}
}

// Focus must be carried by the frame alone. The bar body legitimately paints
// the track background, so this compares the focused and unfocused bodies
// rather than banning backgrounds outright.
func TestFocusedColumnUsesForegroundFocusWithoutBackgroundTint(t *testing.T) {
	device := named("", vol(0.5))

	focused := backgroundsIn((model{}).renderBarCell(device, 4, true, false, columnWidth, barHeight))
	normal := backgroundsIn((model{}).renderBarCell(device, 4, false, false, columnWidth, barHeight))
	if focused != normal {
		t.Fatalf("focused bar backgrounds = %q, unfocused = %q, want focus carried by the frame alone", focused, normal)
	}
}

// A partial-height block covers only part of its cell. Unless the rest of that
// cell is painted with the track colour, the terminal background shows through
// and tears a visible gap between the fill and the empty track above it.
func TestPartialBarRowIsPaintedOverTheTrack(t *testing.T) {
	device := named("", vol(0.55))

	// 55% of a ten-row bar is five full rows plus a half-filled sixth.
	partial := (model{}).renderBarCell(device, barHeight-6, false, false, columnWidth, barHeight)
	if !strings.ContainsAny(ansi.Strip(partial), barPartialGlyphs) {
		t.Fatalf("bar row at 55%% = %q, want a partial-height block", ansi.Strip(partial))
	}

	empty := (model{}).renderBarCell(device, 0, false, false, columnWidth, barHeight)
	if got, want := backgroundsIn(partial), backgroundsIn(empty); got != want {
		t.Fatalf("partial row background = %q, want the empty track background %q", got, want)
	}
}

// Every cell of a live bar carries the same track background, so no row can
// punch a hole through the bar regardless of the level.
func TestBarRowsNeverLeaveAGapInTheTrack(t *testing.T) {
	for _, isMuted := range []bool{false, true} {
		empty := backgroundsIn((model{}).renderBarCell(
			named("", vol(0), withMute(isMuted)),
			0, false, false, columnWidth, barHeight,
		))
		if empty == "" {
			t.Fatalf("empty track (muted=%t) has no background to match", isMuted)
		}
		for percent := 0; percent <= 100; percent++ {
			device := named("", vol(float64(percent)/100), withMute(isMuted))
			for row := range barHeight {
				cell := (model{}).renderBarCell(device, row, false, false, columnWidth, barHeight)
				if got := backgroundsIn(cell); got != empty {
					t.Fatalf("bar row %d at %d%% (muted=%t) background = %q, want the track background %q",
						row, percent, isMuted, got, empty)
				}
			}
		}
	}
}

// A muted bar's full rows are a "▒" pattern that blends with the track behind
// it, so the solid partial block on top must be drawn in the colour that blend
// resolves to. Drawing it in the undiluted fill colour puts a bright line
// across the top of the fill.
func TestMutedPartialRowIsNotBrighterThanTheFillBelowIt(t *testing.T) {
	full := relativeLuminance(t, barMutedFilledStyle)
	partial := relativeLuminance(t, barMutedPartialStyle)
	track := relativeLuminance(t, lipgloss.NewStyle().Foreground(barMutedTrackColor))

	if partial >= full {
		t.Errorf("muted partial luminance %.0f, want dimmer than the fill %.0f", partial, full)
	}
	if (track < full) != (track < partial) {
		t.Errorf("muted partial luminance %.0f is not between track %.0f and fill %.0f",
			partial, track, full)
	}

	// 27% of a 16-row bar lands mid-row, which is what exposed this.
	volume := 0.27
	device := named("", vol(volume), withMute(true))
	fills := verticalBarFill(volumePercent(&volume), maxBarHeight)
	partialRow := -1
	for row, fill := range fills {
		if fill > 0 && fill < barFillLevels {
			partialRow = row
			break
		}
	}
	if partialRow < 0 {
		t.Fatal("27% of a 16-row bar has no partial row to check")
	}

	cell := (model{}).renderBarCell(device, partialRow, false, false, columnWidth, maxBarHeight)
	if strings.Contains(cell, foregroundOf(t, barMutedFilledStyle)) {
		t.Errorf("muted partial row = %q, want the blended colour, not the full fill colour", cell)
	}
	if !strings.Contains(cell, foregroundOf(t, barMutedPartialStyle)) {
		t.Errorf("muted partial row = %q, want the blended partial colour", cell)
	}
}

// A terminal cell is about twice as tall as it is wide, so spare room goes to
// the bar's height. Growing the width instead would square the bar off and
// stop it reading as a vertical slider, and would not add any resolution.
func TestBarGrowsTallerNotWiderOnARoomyTerminal(t *testing.T) {
	devices := []audio.Device{output("speakers", vol(0.5))}

	short := model{width: 120, height: 24, devices: devices}
	tall := model{width: 120, height: 44, devices: devices}

	if got := tall.barHeightForLayout(); got <= short.barHeightForLayout() {
		t.Fatalf("bar height on a tall terminal = %d, want more than %d",
			got, short.barHeightForLayout())
	}
	if got := tall.barHeightForLayout(); got > maxBarHeight {
		t.Fatalf("bar height = %d, want no taller than the cap %d", got, maxBarHeight)
	}

	// The bar body must stay barWidth wide however roomy the terminal is.
	for _, m := range []model{short, tall, {width: 300, height: 80, devices: devices}} {
		body := ansi.Strip(m.renderBarCell(devices[0], 0, false, false, m.columnWidthFor(1), barHeight))
		if got := strings.Count(body, "░") + strings.Count(body, " ") - strings.Count(body, "  "); got == 0 {
			t.Fatal("bar cell rendered no body")
		}
		open, close := strings.Index(body, "┌"), strings.Index(body, "┐")
		if open < 0 || close < 0 {
			t.Fatalf("bar cell = %q, want a framed body", body)
		}
		if got := len([]rune(body[open:close])) - 1; got != barWidth {
			t.Fatalf("bar body = %d cells in a %dx%d terminal, want the fixed %d",
				got, m.width, m.height, barWidth)
		}
	}
}

func TestPlainColorProfileDrawsTrackAndHeavyFocusFrame(t *testing.T) {
	device := named("", vol(0.3))

	colour := model{}
	if strings.Contains(ansi.Strip(colour.renderBarCell(device, 1, false, false, columnWidth, barHeight)), barPlainTrackGlyph) {
		t.Fatal("colour terminal drew a plain-track glyph over the background track")
	}

	plain, _ := update(t, model{}, tea.ColorProfileMsg{Profile: colorprofile.Ascii})
	if !plain.plainColor {
		t.Fatal("ASCII colour profile was not recorded")
	}

	empty := ansi.Strip(plain.renderBarCell(device, 1, false, false, columnWidth, barHeight))
	if !strings.Contains(empty, strings.Repeat(barPlainTrackGlyph, barWidth)) {
		t.Fatalf("empty plain row = %q, want a visible track", empty)
	}
	if !strings.Contains(empty, "│") || strings.Contains(empty, "┃") {
		t.Fatalf("unfocused plain row = %q, want a light frame", empty)
	}
	focusedTop := ansi.Strip(plain.renderBarCell(device, 0, true, false, columnWidth, barHeight))
	focusedMid := ansi.Strip(plain.renderBarCell(device, 1, true, false, columnWidth, barHeight))
	focusedBottom := ansi.Strip(plain.renderBarCell(device, barHeight-1, true, false, columnWidth, barHeight))
	if !strings.Contains(focusedTop, "┏") || !strings.Contains(focusedMid, "┃") || !strings.Contains(focusedBottom, "┛") {
		t.Fatalf("focused plain frame = %q / %q / %q, want heavy edges", focusedTop, focusedMid, focusedBottom)
	}

	for _, profile := range []colorprofile.Profile{colorprofile.ANSI, colorprofile.TrueColor} {
		updated, _ := update(t, plain, tea.ColorProfileMsg{Profile: profile})
		if updated.plainColor {
			t.Fatalf("profile %v still treated as colourless", profile)
		}
	}
}
