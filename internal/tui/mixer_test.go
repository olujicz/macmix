package tui

import (
	"context"
	"errors"
	"fmt"
	imagecolor "image/color"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/compat"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/olujicz/macmix/internal/audio"
)

func TestVisibleOutputsKeepsLiveOutputDevicesOnly(t *testing.T) {
	devices := []audio.Device{
		{UID: "speakers", Name: "Mac mini Speakers", IsAlive: true, Output: &audio.OutputState{}},
		{UID: "mic", Name: "Microphone", IsAlive: true, Output: nil},
		{UID: "gone", Name: "Disconnected DAC", IsAlive: false, Output: &audio.OutputState{}},
	}

	outputs := visibleOutputs(devices)
	if len(outputs) != 1 || outputs[0].UID != "speakers" {
		t.Fatalf("visibleOutputs() = %#v, want only speakers", outputs)
	}
}

func TestVolumePercentRoundsScalarVolume(t *testing.T) {
	volume := 0.335
	if got := volumePercent(&volume); got != 34 {
		t.Fatalf("volumePercent(0.335) = %d, want 34", got)
	}

	if got := volumePercent(nil); got != -1 {
		t.Fatalf("volumePercent(nil) = %d, want -1", got)
	}
}

func TestAdjustVolumeClampsToSystemVolumeBounds(t *testing.T) {
	if got := adjustedVolume(98, 5); got != 100 {
		t.Fatalf("adjustedVolume(98, 5) = %d, want 100", got)
	}
	if got := adjustedVolume(2, -5); got != 0 {
		t.Fatalf("adjustedVolume(2, -5) = %d, want 0", got)
	}
}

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

func TestFocusedBarCellUsesAccentFrameWithoutRailOrReverseVideo(t *testing.T) {
	volume := 0.5
	device := audio.Device{
		Name:   "External Headphones",
		Output: &audio.OutputState{Volume: &volume},
	}

	focused := (model{}).renderBarCell(device, 4, true, false, columnWidth)
	if strings.Contains(focused, "▌") {
		t.Fatalf("focused bar cell = %q, should not contain redundant focus rail", focused)
	}
	if strings.Contains(focused, "\x1b[7m") {
		t.Fatalf("focused bar cell = %q, want no reverse-video styling", focused)
	}
	if !strings.Contains(focused, "│") {
		t.Fatalf("focused bar cell = %q, want framed bar", focused)
	}

	normal := (model{}).renderBarCell(device, 4, false, false, columnWidth)
	if strings.Contains(normal, "▌") {
		t.Fatalf("normal bar cell = %q, should not contain focus rail", normal)
	}
}

func TestBarCellHasFrameCaps(t *testing.T) {
	volume := 0.5
	device := audio.Device{Output: &audio.OutputState{Volume: &volume}}

	top := (model{}).renderBarCell(device, 0, false, false, columnWidth)
	bottom := (model{}).renderBarCell(device, barHeight-1, false, false, columnWidth)
	if !strings.Contains(top, "┌") || !strings.Contains(top, "┐") {
		t.Fatalf("top bar cell = %q, want rounded top frame", top)
	}
	if !strings.Contains(bottom, "└") || !strings.Contains(bottom, "┘") {
		t.Fatalf("bottom bar cell = %q, want rounded bottom frame", bottom)
	}
}

func TestHeaderShowsDefaultOutputInCompactStatusLine(t *testing.T) {
	volume := 0.28
	muted := false
	m := model{
		width: 80,
		devices: []audio.Device{{
			Name:            "External Headphones",
			IsDefaultOutput: true,
			Output:          &audio.OutputState{Volume: &volume, Muted: &muted},
		}},
	}

	header := m.renderHeader()
	for _, want := range []string{"MACMIX", "DEFAULT:", "External Headphones", "28%", "unmuted"} {
		if !strings.Contains(header, want) {
			t.Errorf("header = %q, want it to contain %q", header, want)
		}
	}
}

func TestHeaderShowsLiveOutputCount(t *testing.T) {
	volume := 0.28
	m := model{
		width: 100,
		devices: []audio.Device{
			{Name: "External Headphones", IsDefaultOutput: true, Output: &audio.OutputState{Volume: &volume}},
			{Name: "Display Audio", Output: &audio.OutputState{Volume: &volume}},
		},
	}

	header := ansi.Strip(m.renderHeader())
	if !strings.Contains(header, "2 OUTPUTS") {
		t.Fatalf("header = %q, want live output count", header)
	}
}

// A Bluetooth name is chosen by whoever owns the device, so the mixer must
// never pass its escape sequences or invisible characters to the terminal.
func TestViewStripsEscapesFromDeviceNames(t *testing.T) {
	volume := 0.5
	rlo := string(rune(0x202e))
	lineSep := string(rune(0x2028))
	m := model{width: 100, height: 30}
	m.setDevices([]audio.Device{{
		UID: "evil", Name: "Evil\x1b]0;pwned\x07\nPods" + rlo + lineSep, IsAlive: true, IsDefaultOutput: true,
		Output: &audio.OutputState{Volume: &volume},
	}})

	view := m.View().Content
	for _, bad := range []string{"\x1b]", "\x07", rlo, lineSep, "Evil\n"} {
		if strings.Contains(view, bad) {
			t.Fatalf("view contains %q from a device name: %q", bad, view)
		}
	}
	if !strings.Contains(ansi.Strip(view), "Evil]0;pwnedPods") {
		t.Fatalf("view lost the cleaned name: %q", ansi.Strip(view))
	}
}

func TestViewShowsFocusedOutputSummary(t *testing.T) {
	volume := 0.72
	muted := true
	m := model{
		width:    100,
		height:   30,
		selected: 1,
		devices: []audio.Device{
			{Name: "Speakers", Output: &audio.OutputState{Volume: &volume}},
			{Name: "Studio Headphones", Output: &audio.OutputState{Volume: &volume, Muted: &muted}},
		},
	}

	view := ansi.Strip(m.View().Content)
	for _, want := range []string{"FOCUSED", "Studio Headphones", "72%", "MUTED"} {
		if !strings.Contains(view, want) {
			t.Errorf("view = %q, want focused summary to contain %q", view, want)
		}
	}
}

func TestHeaderFitsNarrowTerminalWidth(t *testing.T) {
	volume := 0.25
	muted := false
	m := model{
		width: 40,
		devices: []audio.Device{{
			Name:            "External Headphones",
			IsDefaultOutput: true,
			Output:          &audio.OutputState{Volume: &volume, Muted: &muted},
		}},
	}

	if got := lipgloss.Width(m.renderHeader()); got > m.width {
		t.Fatalf("header width = %d, want at most %d", got, m.width)
	}
}

func TestFooterUsesCompactKeyHints(t *testing.T) {
	footer := ansi.Strip((model{}).renderFooter())
	if strings.Contains(footer, "(default)") {
		t.Fatalf("footer = %q, should omit redundant default qualifier", footer)
	}
	for _, want := range []string{"↑↓ / k j volume", "←→ / h l focus", "Enter switch", "m mute", "? help", "q quit"} {
		if !strings.Contains(footer, want) {
			t.Errorf("footer = %q, want it to contain %q", footer, want)
		}
	}
}

func TestResponsiveFooterKeepsEveryActionVisible(t *testing.T) {
	for _, width := range []int{40, 60, 80} {
		footer := ansi.Strip((model{width: width}).renderFooter())
		for _, want := range []string{"volume", "focus", "switch", "mute", "refresh", "help", "quit"} {
			if !strings.Contains(footer, want) {
				t.Errorf("width %d footer = %q, want %q", width, footer, want)
			}
		}
		for lineNumber, line := range strings.Split(footer, "\n") {
			if got := lipgloss.Width(line); got > width {
				t.Errorf("width %d footer line %d = %d columns, want at most %d", width, lineNumber+1, got, width)
			}
		}
		if strings.Contains(footer, "…") {
			t.Errorf("width %d footer = %q, should wrap instead of truncating", width, footer)
		}
	}
}

func TestFixedLevelOutputUsesDisabledBarAndStatus(t *testing.T) {
	device := audio.Device{
		Name:   "HDMI Display",
		Output: &audio.OutputState{Channels: 2},
	}
	m := model{devices: []audio.Device{device}}

	cell := m.renderBarCell(device, 4, false, false, columnWidth)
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

func TestBusyOutputUsesVisualIndicatorWithoutStatusText(t *testing.T) {
	volume := 0.5
	m := model{
		selected: 0,
		busyUID:  "speakers",
		devices: []audio.Device{{
			UID:    "speakers",
			Name:   "Speakers",
			Output: &audio.OutputState{Volume: &volume},
		}},
	}

	columns := m.renderColumns()
	if strings.Contains(columns, "UPDATING") {
		t.Fatalf("columns = %q, should omit busy status text", columns)
	}
}

func TestMutedBarUsesDistinctPatternedFill(t *testing.T) {
	volume := 0.5
	muted := true
	device := audio.Device{
		Output: &audio.OutputState{Volume: &volume, Muted: &muted},
	}

	cell := (model{}).renderBarCell(device, barHeight-2, false, false, columnWidth)
	if !strings.Contains(cell, "▒") {
		t.Fatalf("muted bar cell = %q, want patterned muted fill", cell)
	}
	if strings.Contains(cell, "█") {
		t.Fatalf("muted bar cell = %q, should not use active fill glyph", cell)
	}
}

func TestFocusedVolumeBarShowsScaleMarkers(t *testing.T) {
	volume := 0.5
	device := audio.Device{Output: &audio.OutputState{Volume: &volume}}

	top := ansi.Strip((model{}).renderBarCell(device, 0, true, false, columnWidth))
	middle := ansi.Strip((model{}).renderBarCell(device, (barHeight-1)/2, true, false, columnWidth))
	bottom := ansi.Strip((model{}).renderBarCell(device, barHeight-1, true, false, columnWidth))
	for name, row := range map[string]string{"top": top, "middle": middle, "bottom": bottom} {
		if !strings.Contains(row, map[string]string{"top": "100", "middle": "50", "bottom": "0"}[name]) {
			t.Errorf("%s scale row = %q, want its scale marker", name, row)
		}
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

func TestColumnMetadataAlignsWithSliderBody(t *testing.T) {
	volume := 0.25
	device := audio.Device{
		IsDefaultOutput: true,
		Name:            "Focused Output",
		Output:          &audio.OutputState{Volume: &volume},
	}
	columns := ansi.Strip((model{selected: 0}).renderDeviceColumns([]audio.Device{device}, 0, columnWidth))
	lines := strings.Split(columns, "\n")

	volumeLine := lines[1+barHeight]
	if got := strings.Index(volumeLine, "25%"); got != 9 {
		t.Fatalf("volume starts at column %d, want slider-aligned column 9: %q", got, volumeLine)
	}

	roleLine := lines[2+barHeight]
	if got := strings.Index(roleLine, "DEFAULT"); got != 7 {
		t.Fatalf("role starts at column %d, want slider-aligned column 7: %q", got, roleLine)
	}
}

func TestLongDeviceNamesKeepTheirDistinguishingSuffix(t *testing.T) {
	got := truncateDeviceName("Left Channel Headphones", 14)
	if got != "Left Ch…phones" {
		t.Fatalf("truncateDeviceName() = %q, want %q", got, "Left Ch…phones")
	}
}

func TestFixedOutputTitleShowsUnavailableVolumeIndicator(t *testing.T) {
	device := audio.Device{Name: "HDMI Display", Output: &audio.OutputState{Channels: 2}}
	columns := ansi.Strip((model{}).renderDeviceColumns([]audio.Device{device}, 0, columnWidth))
	if !strings.Contains(columns, "⊘") {
		t.Fatalf("fixed output columns = %q, want unavailable-volume indicator", columns)
	}
}

// Focus must be carried by the frame alone. The bar body legitimately paints
// the track background, so this compares the focused and unfocused bodies
// rather than banning backgrounds outright.
func TestFocusedColumnUsesForegroundFocusWithoutBackgroundTint(t *testing.T) {
	volume := 0.5
	device := audio.Device{Output: &audio.OutputState{Volume: &volume}}

	focused := backgroundsIn((model{}).renderBarCell(device, 4, true, false, columnWidth))
	normal := backgroundsIn((model{}).renderBarCell(device, 4, false, false, columnWidth))
	if focused != normal {
		t.Fatalf("focused bar backgrounds = %q, unfocused = %q, want focus carried by the frame alone", focused, normal)
	}
}

// backgroundsIn joins every background colour in a rendered string, so two
// renders can be compared on background alone. The leading delimiter keeps a
// foreground such as "38;2;148;163;184" from matching on its own "48;".
func backgroundsIn(rendered string) string {
	colors := []string{}
	for _, match := range backgroundColor.FindAllStringSubmatch(rendered, -1) {
		colors = append(colors, match[1])
	}
	return strings.Join(colors, " ")
}

var backgroundColor = regexp.MustCompile(`(?:\x1b\[|;)(48;(?:2;\d+;\d+;\d+|5;\d+))`)

func TestStatusRowsSeparateRoleAndMute(t *testing.T) {
	volume := 0.5
	muted := true
	device := audio.Device{
		IsDefaultOutput: true,
		Output:          &audio.OutputState{Volume: &volume, Muted: &muted},
	}

	role, state := renderStatusRows(device, columnWidth)
	for name, row := range map[string]string{"role": role, "state": state} {
		if lipgloss.Width(row) != columnWidth {
			t.Fatalf("%s row width = %d, want %d", name, lipgloss.Width(row), columnWidth)
		}
	}
	if !strings.Contains(role, "DEFAULT") || strings.Contains(role, "MUTED") {
		t.Fatalf("role row = %q, want DEFAULT without MUTED", role)
	}
	if !strings.Contains(state, "MUTED") || strings.Contains(state, "DEFAULT") {
		t.Fatalf("state row = %q, want MUTED without DEFAULT", state)
	}
}

func TestVolumeBarBandsUseEightyOneAndNinetyFiveThresholds(t *testing.T) {
	for row, want := range map[int]string{
		3: "green",
		2: "green",
		1: "amber",
		0: "red",
	} {
		if got := volumeBand(100, row, barHeight); got != want {
			t.Errorf("volumeBand(100, %d, %d) = %q, want %q", row, barHeight, got, want)
		}
	}
}

func TestVolumeBarStartsAmberAtEightyOnePercent(t *testing.T) {
	if got := volumeBand(80, 2, barHeight); got != "green" {
		t.Fatalf("volumeBand(80, 2, %d) = %q, want green", barHeight, got)
	}
	if got := volumeBand(81, 2, barHeight); got != "amber" {
		t.Fatalf("volumeBand(81, 2, %d) = %q, want amber", barHeight, got)
	}
}

func TestVolumeBarDoesNotWarnBelowAmberThreshold(t *testing.T) {
	if got := volumeBand(70, 2, barHeight); got != "green" {
		t.Fatalf("volumeBand(70, 2, %d) = %q, want green", barHeight, got)
	}
}

func TestMuteStylesUsePurpleInsteadOfWarningRed(t *testing.T) {
	for name, style := range map[string]lipgloss.Style{
		"muted bar":    barMutedFilledStyle,
		"muted status": mutedStatusStyle,
	} {
		color, ok := style.GetForeground().(compat.AdaptiveColor)
		if !ok {
			t.Fatalf("%s foreground has type %T, want compat.AdaptiveColor", name, style.GetForeground())
		}
		if color.Dark == nil || color.Light == nil {
			t.Errorf("%s colors = %#v, want light and dark purple values", name, color)
		}
	}
}

func TestBackgroundColorMessageUpdatesAdaptiveStyles(t *testing.T) {
	wasDark := compat.HasDarkBackground
	defer func() { compat.HasDarkBackground = wasDark }()

	m := newModel(nil)
	updated, _ := m.Update(tea.BackgroundColorMsg{Color: imagecolor.RGBA{R: 255, G: 255, B: 255, A: 255}})
	if compat.HasDarkBackground {
		t.Fatal("light background message left adaptive palette in dark mode")
	}
	if updated.(model).helpView.Styles.ShortKey.GetForeground() == nil {
		t.Fatal("light background message removed help key styling")
	}

	_, _ = updated.Update(tea.BackgroundColorMsg{Color: imagecolor.RGBA{A: 255}})
	if !compat.HasDarkBackground {
		t.Fatal("dark background message left adaptive palette in light mode")
	}
}

func TestViewUsesDeclarativeAlternateScreen(t *testing.T) {
	view := (model{}).View()
	if !view.AltScreen {
		t.Fatal("view.AltScreen = false, want declarative alternate-screen mode")
	}
}

func TestViewFitsConfiguredTerminalBounds(t *testing.T) {
	volume := 0.5
	cases := []struct {
		name   string
		width  int
		height int
		count  int
	}{
		{name: "wide normal", width: 100, height: 24, count: 3},
		{name: "short normal", width: 60, height: 16, count: 3},
		{name: "short narrow", width: 40, height: 14, count: 3},
		{name: "tiny", width: 20, height: 12, count: 2},
		{name: "minimal", width: 20, height: 5, count: 2},
		{name: "single row", width: 20, height: 1, count: 2},
		{name: "very narrow", width: 8, height: 6, count: 1},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			devices := make([]audio.Device, test.count)
			for index := range devices {
				devices[index] = audio.Device{
					Name:   fmt.Sprintf("Output %d", index+1),
					Output: &audio.OutputState{Volume: &volume},
				}
			}
			m := model{width: test.width, height: test.height, devices: devices}
			content := m.View().Content
			lines := strings.Split(content, "\n")
			if len(lines) > test.height {
				t.Fatalf("view height = %d, want at most %d\n%s", len(lines), test.height, content)
			}
			for lineNumber, line := range lines {
				if got := lipgloss.Width(line); got > test.width {
					t.Fatalf("line %d width = %d, want at most %d: %q", lineNumber+1, got, test.width, line)
				}
			}
		})
	}
}

func TestEmptyStateFitsANarrowRegularTerminal(t *testing.T) {
	for _, loading := range []bool{true, false} {
		m := model{width: 20, height: 12, loading: loading}
		for lineNumber, line := range strings.Split(m.View().Content, "\n") {
			if got := lipgloss.Width(line); got > m.width {
				t.Fatalf("loading=%t line %d width = %d, want at most %d: %q", loading, lineNumber+1, got, m.width, line)
			}
		}
	}
}

func TestCenterBlockPadsContentWithinTerminalWidth(t *testing.T) {
	got := centerBlock("AA\nBBBB", 10)
	want := "   AA\n   BBBB"
	if got != want {
		t.Fatalf("centerBlock() = %q, want %q", got, want)
	}
}

func TestViewCentersMixerColumnsHorizontally(t *testing.T) {
	volume := 0.5
	m := model{
		width: 100,
		devices: []audio.Device{
			{Name: "Speakers", Output: &audio.OutputState{Volume: &volume}},
			{Name: "Headphones", Output: &audio.OutputState{Volume: &volume}},
			{Name: "HDMI", Output: &audio.OutputState{Volume: &volume}},
		},
	}

	var barLine string
	for _, line := range strings.Split(ansi.Strip(m.View().Content), "\n") {
		if strings.Contains(line, "┌") {
			barLine = line
			break
		}
	}
	if barLine == "" {
		t.Fatal("view has no mixer bar row")
	}

	// Derive the expected position rather than hardcoding it, so the test
	// tracks the layout instead of one particular column width.
	width := m.columnWidthFor(len(m.devices))
	block := len(m.devices)*width + 2*(len(m.devices)-1)
	want := (m.width-block)/2 + (width-(barWidth+6))/2

	firstMarker := strings.Index(barLine, "100")
	if firstMarker != want {
		t.Fatalf("first scale marker column = %d, want centered column %d: %q", firstMarker, want, barLine)
	}
	if left := (m.width - block) / 2; left <= 0 || left*2 > m.width {
		t.Fatalf("column block of %d in a %d-wide view is not centred", block, m.width)
	}
}

func TestViewCentersHeaderAndFooterHorizontally(t *testing.T) {
	volume := 0.5
	muted := false
	m := model{
		width: 100,
		devices: []audio.Device{{
			Name:            "External Headphones",
			IsDefaultOutput: true,
			Output:          &audio.OutputState{Volume: &volume, Muted: &muted},
		}},
	}

	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	headerWidth := lipgloss.Width(ansi.Strip(m.renderHeader()))
	wantHeaderLeading := (m.width-headerWidth)/2 + 1 // renderHeader starts with one space.
	headerLeading := len(lines[0]) - len(strings.TrimLeft(lines[0], " "))
	if headerLeading != wantHeaderLeading {
		t.Fatalf("header leading spaces = %d, want %d: %q", headerLeading, wantHeaderLeading, lines[0])
	}

	footerContent := ansi.Strip(m.renderFooter())
	footerLines := strings.Split(footerContent, "\n")
	footerWidth := 0
	for _, line := range footerLines {
		footerWidth = max(footerWidth, lipgloss.Width(line))
	}
	var footerLine string
	for _, line := range lines {
		if strings.Contains(line, "volume") {
			footerLine = line
			break
		}
	}
	if footerLine == "" {
		t.Fatal("view has no footer help row")
	}
	footerLeading := len(footerLine) - len(strings.TrimLeft(footerLine, " "))
	wantFooterLeading := (m.width - footerWidth) / 2
	if footerLeading != wantFooterLeading {
		t.Fatalf("footer leading spaces = %d, want %d: %q", footerLeading, wantFooterLeading, footerLine)
	}
}

func TestHelpFooterFitsNarrowTerminalWidth(t *testing.T) {
	m := model{width: 14}
	if got := lipgloss.Width(m.renderHelpFooter()); got > m.width {
		t.Fatalf("help footer width = %d, want at most %d", got, m.width)
	}
}

func TestHelpViewFitsShortTerminalHeight(t *testing.T) {
	for _, height := range []int{10, 5, 1} {
		m := model{width: 40, height: height, showHelp: true}
		if got := len(strings.Split(m.View().Content, "\n")); got > m.height {
			t.Fatalf("help view height = %d, want at most %d at terminal height %d", got, m.height, height)
		}
	}
}

func TestFocusedColumnUsesFrameWithoutStructuralMarker(t *testing.T) {
	volume := 0.5
	m := model{
		selected: 0,
		devices: []audio.Device{{
			Name:   "Speakers",
			Output: &audio.OutputState{Volume: &volume},
		}},
	}

	columns := m.renderColumns()
	if strings.Contains(columns, ">") {
		t.Fatalf("columns = %q, want focus shown without a title marker", columns)
	}
}

func TestCompactFocusedOutputOmitsStructuralMarker(t *testing.T) {
	volume := 0.5
	m := model{
		selected: 0,
		devices:  []audio.Device{{Name: "Headphones", Output: &audio.OutputState{Volume: &volume}}},
	}

	if summary := m.renderCompactTerminal(); strings.Contains(summary, ">") {
		t.Fatalf("compact summary = %q, want focus without a title marker", summary)
	}
}

func TestUnknownMuteStateIsExplicit(t *testing.T) {
	volume := 0.5
	device := audio.Device{Output: &audio.OutputState{Volume: &volume}}
	_, state := renderStatusRows(device, columnWidth)

	if !strings.Contains(state, "MUTE N/A") {
		t.Fatalf("state row = %q, want explicit MUTE N/A state", state)
	}
}

func TestUnavailableVolumeUsesNeutralNotice(t *testing.T) {
	m := model{
		selected: 0,
		devices: []audio.Device{{
			Name:   "HDMI Display",
			Output: &audio.OutputState{Channels: 2},
		}},
	}

	if cmd := m.adjustFocusedVolume(volumeStep); cmd != nil {
		t.Fatal("adjustFocusedVolume() returned a command for a fixed-level output")
	}
	if m.err != nil {
		t.Fatalf("fixed-level volume error = %v, want neutral notice", m.err)
	}
	if !strings.Contains(m.notice, "Volume unavailable") {
		t.Fatalf("notice = %q, want volume-unavailable guidance", m.notice)
	}
	if got := m.renderStatusLine(); !strings.Contains(got, "Volume unavailable") {
		t.Fatalf("status line = %q, want visible guidance", got)
	}
}

func TestUnavailableMuteUsesNeutralNotice(t *testing.T) {
	m := model{
		selected: 0,
		devices: []audio.Device{{
			Name:   "HDMI Display",
			Output: &audio.OutputState{Channels: 2},
		}},
	}

	if cmd := m.toggleFocusedMute(); cmd != nil {
		t.Fatal("toggleFocusedMute() returned a command without mute state")
	}
	if m.err != nil {
		t.Fatalf("mute unavailable error = %v, want neutral notice", m.err)
	}
	if !strings.Contains(m.notice, "Mute unavailable") {
		t.Fatalf("notice = %q, want mute-unavailable guidance", m.notice)
	}
}

func TestHelpIsGeneratedFromCentralKeyMap(t *testing.T) {
	m := model{width: 100}
	help := m.renderHelp()
	for _, want := range []string{"volume", "previous output", "next output", "switch", "mute", "refresh", "quit"} {
		if !strings.Contains(help, want) {
			t.Errorf("help = %q, want %q from central key map", help, want)
		}
	}
}

func TestNarrowHelpStacksAllGeneratedKeyGroups(t *testing.T) {
	m := model{width: 40}
	help := m.renderHelp()
	for _, want := range []string{"volume up", "previous output", "switch", "mute", "refresh", "quit"} {
		if !strings.Contains(help, want) {
			t.Errorf("narrow help = %q, want %q", help, want)
		}
	}
}

func TestNarrowTerminalShowsFocusedOutputInsteadOfOnlyResizeWarning(t *testing.T) {
	volume := 0.5
	m := model{
		width:    40,
		selected: 1,
		devices: []audio.Device{
			{Name: "Speakers", Output: &audio.OutputState{Volume: &volume}},
			{Name: "Headphones", Output: &audio.OutputState{Volume: &volume}},
			{Name: "HDMI", Output: &audio.OutputState{Volume: &volume}},
		},
	}

	narrow := m.renderNarrowTerminal()
	if !strings.Contains(narrow, "Output 2/3") {
		t.Fatalf("narrow view = %q, want focused output position", narrow)
	}
	if !strings.Contains(narrow, "Headphones") {
		t.Fatalf("narrow view = %q, want focused device", narrow)
	}
	if strings.Contains(narrow, "Resize terminal") {
		t.Fatalf("narrow view = %q, should remain usable", narrow)
	}
}

func TestColumnsUseVisualFocusWithoutFocusStatusLabel(t *testing.T) {
	volume := 0.5
	m := model{
		selected: 0,
		devices: []audio.Device{{
			Name:   "Focused Output",
			Output: &audio.OutputState{Volume: &volume},
		}},
	}

	columns := m.renderColumns()
	if strings.Contains(columns, "FOCUS") {
		t.Fatalf("columns = %q, should omit redundant FOCUS status label", columns)
	}
}

func TestActionStatusRendersErrorsButNotSuccessNotices(t *testing.T) {
	if got := renderActionStatus(nil); got != "" {
		t.Fatalf("renderActionStatus(nil) = %q, want no success notice", got)
	}

	got := renderActionStatus(errors.New("audio device unavailable"))
	if !strings.Contains(got, "Error: audio device unavailable") {
		t.Fatalf("renderActionStatus(error) = %q, want visible error", got)
	}
}

func TestStatusLineUsesSemanticMarkersWithText(t *testing.T) {
	if got := ansi.Strip((model{err: errors.New("audio device unavailable")}).renderStatusLine()); !strings.HasPrefix(got, "× Error:") {
		t.Fatalf("error status = %q, want an error marker plus text", got)
	}
	if got := ansi.Strip((model{notice: "Volume unavailable", level: statusWarning}).renderStatusLine()); !strings.HasPrefix(got, "! Volume unavailable") {
		t.Fatalf("warning status = %q, want a warning marker plus text", got)
	}
	if got := ansi.Strip((model{notice: "Default output: Studio Headphones", level: statusNotice}).renderStatusLine()); !strings.HasPrefix(got, "✓ Default output:") {
		t.Fatalf("success status = %q, want a success marker plus text", got)
	}
}

func TestLoadingStatusUsesOperationTextWithoutSpinner(t *testing.T) {
	volume := 0.50
	m := newModel(&fakeBackend{})
	m.width = 100
	m.height = 30
	m.devices = []audio.Device{{Name: "Speakers", Output: &audio.OutputState{Volume: &volume}}}

	status := ansi.Strip(m.renderStatusLine())
	if strings.Contains(status, "⠋") {
		t.Fatalf("loading status = %q, want no spinner", status)
	}
	if !strings.Contains(status, "Refreshing audio devices") {
		t.Fatalf("loading status = %q, want refresh operation text", status)
	}

	footer := ansi.Strip((model{width: 100, loading: true}).renderFooter())
	if strings.Contains(footer, "⠋") {
		t.Fatalf("loading footer = %q, want no spinner", footer)
	}
}

func TestUnavailableFocusedControlsAreOmittedFromFooterAndHelp(t *testing.T) {
	m := model{
		width: 100,
		devices: []audio.Device{{
			Name:   "HDMI Display",
			Output: &audio.OutputState{Channels: 2},
		}},
	}

	footer := ansi.Strip(m.renderFooter())
	help := ansi.Strip(m.renderHelp())
	minimalHelp := ansi.Strip((model{
		width:   40,
		height:  4,
		devices: m.devices,
	}).renderMinimalHelpView().Content)
	for name, view := range map[string]string{
		"footer":       footer,
		"help":         help,
		"minimal help": minimalHelp,
	} {
		for _, unavailable := range []string{"volume", "mute"} {
			if strings.Contains(view, unavailable) {
				t.Errorf("%s = %q, should omit unavailable %s control", name, view, unavailable)
			}
		}
	}
}

func TestMuteHelpUsesFocusedMuteState(t *testing.T) {
	volume := 0.50
	for _, test := range []struct {
		muted bool
		want  string
	}{
		{muted: false, want: "m mute"},
		{muted: true, want: "m unmute"},
	} {
		m := model{
			width: 100,
			devices: []audio.Device{{
				Name:   "Speakers",
				Output: &audio.OutputState{Volume: &volume, Muted: &test.muted},
			}},
		}
		footer := ansi.Strip(m.renderFooter())
		help := ansi.Strip(m.renderHelp())
		for name, view := range map[string]string{"footer": footer, "help": help} {
			if !strings.Contains(view, test.want) {
				t.Errorf("%s = %q, want %q", name, view, test.want)
			}
		}
	}
}

func TestViewRequestsTerminalFocusAndKeyboardEnhancements(t *testing.T) {
	view := (model{}).View()
	if !view.ReportFocus {
		t.Fatal("view.ReportFocus = false, want terminal focus reporting")
	}
	if !view.KeyboardEnhancements.ReportEventTypes {
		t.Fatal("keyboard enhancements do not request event types")
	}
}

func TestColumnWidthShrinksForNarrowTerminal(t *testing.T) {
	m := model{width: 50}
	if got := m.columnWidthFor(3); got != 15 {
		t.Fatalf("columnWidthFor(3) = %d, want 15", got)
	}
}

func TestNarrowTerminalShowsFocusedOutputInsteadOfOverflowingColumns(t *testing.T) {
	volume := 0.5
	m := model{
		width: 28,
		devices: []audio.Device{
			{Output: &audio.OutputState{Volume: &volume}},
			{Output: &audio.OutputState{Volume: &volume}},
			{Output: &audio.OutputState{Volume: &volume}},
		},
	}

	if !m.terminalTooNarrow() {
		t.Fatal("terminalTooNarrow() = false, want true")
	}
	if got := m.renderNarrowTerminal(); !strings.Contains(got, "Output 1/3") {
		t.Fatalf("renderNarrowTerminal() = %q, want focused output view", got)
	}
}

func TestHelpKeyTogglesOverlayAndEscapeClosesIt(t *testing.T) {
	m := model{}
	updated, _ := m.Update(tea.KeyPressMsg{Text: "?", Code: '?'})
	withHelp := updated.(model)
	if !withHelp.showHelp {
		t.Fatal("? did not open help overlay")
	}
	if !strings.Contains(withHelp.renderHelp(), "Keyboard shortcuts") {
		t.Fatalf("help = %q, want keyboard shortcut heading", withHelp.renderHelp())
	}

	updated, _ = withHelp.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if updated.(model).showHelp {
		t.Fatal("Escape did not close help overlay")
	}
}

func TestActionErrorPersistsUntilNextKeypress(t *testing.T) {
	m := model{client: &fakeBackend{}}
	wantErr := errors.New("audio device unavailable")
	updated, _ := m.Update(actionMsg{err: wantErr})
	withError := updated.(model)
	if !withError.loading {
		t.Fatal("action error did not start a recovery refresh")
	}
	if withError.err == nil || withError.err.Error() != wantErr.Error() {
		t.Fatalf("action error = %v, want %v", withError.err, wantErr)
	}

	updated, _ = withError.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	if updated.(model).err != nil {
		t.Fatalf("error after next keypress = %v, want cleared", updated.(model).err)
	}
}

func TestFailedVolumeActionRestoresTheOptimisticPreview(t *testing.T) {
	wantErr := errors.New("volume write failed")
	fake := &failingVolumeBackend{err: wantErr}
	volume := 0.50
	m := model{
		client:  fake,
		devices: []audio.Device{{UID: "speakers", Name: "Speakers", Output: &audio.OutputState{Volume: &volume}}},
	}

	cmd := m.adjustFocusedVolume(volumeStep)
	if cmd == nil {
		t.Fatal("volume adjustment returned no command")
	}
	if got := volumePercent(m.devices[0].Output.Volume); got != 55 {
		t.Fatalf("optimistic volume = %d%%, want 55%% before completion", got)
	}

	result := cmd().(actionMsg)
	updated, recovery := m.Update(result)
	failed := updated.(model)
	if got := volumePercent(failed.devices[0].Output.Volume); got != 50 {
		t.Fatalf("volume after failed action = %d%%, want rollback to 50%%", got)
	}
	if len(failed.queued) != 0 {
		t.Fatalf("queued volume after failed action = %#v, want empty", failed.queued)
	}
	if recovery == nil {
		t.Fatal("failed volume action did not schedule a recovery refresh")
	}
}

func TestFailedVolumeActionKeepsLaterQueuedEdits(t *testing.T) {
	wantErr := errors.New("volume write failed")
	fake := &failingVolumeBackend{err: wantErr}
	volume := 0.50
	m := model{
		client:  fake,
		devices: []audio.Device{{UID: "speakers", Name: "Speakers", Output: &audio.OutputState{Volume: &volume}}},
	}

	first := m.adjustFocusedVolume(volumeStep)
	if first == nil {
		t.Fatal("initial volume adjustment returned no command")
	}
	if queued := m.adjustFocusedVolume(volumeStep); queued != nil {
		t.Fatal("queued volume adjustment issued a concurrent command")
	}
	if len(m.queued) != 1 || m.queued[0].percent != 60 {
		t.Fatalf("queued volume = %#v, want a retained 60%% edit", m.queued)
	}

	updated, recovery := m.Update(first().(actionMsg))
	failed := updated.(model)
	if recovery == nil {
		t.Fatal("failed volume action did not schedule recovery")
	}
	if len(failed.queued) != 1 || failed.queued[0].percent != 60 {
		t.Fatalf("queued volume after failure = %#v, want retained 60%% edit", failed.queued)
	}
	if got := volumePercent(failed.devices[0].Output.Volume); got != 50 {
		t.Fatalf("volume after failed action = %d%%, want rollback to 50%%", got)
	}
}

func TestRefreshReappliesQueuedVolumeBeforeFlushingIt(t *testing.T) {
	fake := &fakeBackend{}
	volume := 0.50
	m := model{
		client:          fake,
		loading:         true,
		devices:         []audio.Device{{UID: "speakers", IsAlive: true, Output: &audio.OutputState{Volume: &volume}}},
		queued:          volumeQueue{{uid: "speakers", percent: 60}},
		volumeBaselines: map[string]float64{"speakers": volume},
	}

	updated, cmd := m.Update(devicesMsg{devices: []audio.Device{{
		UID: "speakers", IsAlive: true, Output: &audio.OutputState{Volume: &volume},
	}}})
	refreshed := updated.(model)
	if got := volumePercent(refreshed.devices[0].Output.Volume); got != 60 {
		t.Fatalf("volume after refresh = %d%%, want queued 60%% preview", got)
	}
	if cmd == nil {
		t.Fatal("refresh did not flush the queued volume")
	}
	if result := cmd().(actionMsg); result.err != nil || fake.setVolume != 60 {
		t.Fatalf("queued volume action = %#v, SetVolume=%d, want successful 60%% write", result, fake.setVolume)
	}
}

type fakeBackend struct {
	setDefaultUID string
	setVolumeUID  string
	setVolume     int
	muteUID       string
	toggleMuteErr error
}

func (f *fakeBackend) List(context.Context) ([]audio.Device, error) { return nil, nil }

func (f *fakeBackend) SetDefaultOutput(_ context.Context, uid string) error {
	f.setDefaultUID = uid
	return nil
}

func (f *fakeBackend) SetVolume(_ context.Context, uid string, percent int) error {
	f.setVolumeUID = uid
	f.setVolume = percent
	return nil
}

func (f *fakeBackend) ToggleMute(_ context.Context, uid string) error {
	f.muteUID = uid
	return f.toggleMuteErr
}

type failingVolumeBackend struct {
	fakeBackend
	err error
}

func (f *failingVolumeBackend) SetVolume(_ context.Context, uid string, percent int) error {
	f.setVolumeUID = uid
	f.setVolume = percent
	return f.err
}

func TestAdjustFocusedVolumeUsesSelectedOutput(t *testing.T) {
	fake := &fakeBackend{}
	defaultVolume := 0.5
	focusedVolume := 0.2
	m := model{
		client:   fake,
		selected: 1,
		devices: []audio.Device{
			{UID: "default-output", IsDefaultOutput: true, Output: &audio.OutputState{Volume: &defaultVolume}},
			{UID: "focused-output", Name: "Focused Output", Output: &audio.OutputState{Volume: &focusedVolume}},
		},
	}

	cmd := m.adjustFocusedVolume(volumeStep)
	if cmd == nil {
		t.Fatal("adjustFocusedVolume() returned nil command")
	}
	result, ok := cmd().(actionMsg)
	if !ok || result.err != nil {
		t.Fatalf("adjustFocusedVolume() result = %#v, want successful action", result)
	}

	if fake.setVolumeUID != "focused-output" {
		t.Fatalf("SetVolume() UID = %q, want focused-output", fake.setVolumeUID)
	}
	if fake.setVolume != 25 {
		t.Fatalf("SetVolume() percent = %d, want 25", fake.setVolume)
	}
}

func TestToggleFocusedMuteUsesSelectedOutput(t *testing.T) {
	fake := &fakeBackend{}
	muted := false
	m := model{
		client:   fake,
		selected: 1,
		devices: []audio.Device{
			{UID: "default-output", IsDefaultOutput: true, Output: &audio.OutputState{}},
			{UID: "focused-output", Name: "Focused Output", Output: &audio.OutputState{Muted: &muted}},
		},
	}

	cmd := m.toggleFocusedMute()
	if cmd == nil {
		t.Fatal("toggleFocusedMute() returned nil command")
	}
	result, ok := cmd().(actionMsg)
	if !ok || result.err != nil {
		t.Fatalf("toggleFocusedMute() result = %#v, want successful action", result)
	}

	if fake.muteUID != "focused-output" {
		t.Fatalf("ToggleMute() UID = %q, want focused-output", fake.muteUID)
	}
}

func TestSwitchFocusedOutputUsesSelectedOutput(t *testing.T) {
	fake := &fakeBackend{}
	m := model{
		client:   fake,
		selected: 1,
		devices: []audio.Device{
			{UID: "default-output", IsDefaultOutput: true, Output: &audio.OutputState{}},
			{UID: "focused-output", Name: "Focused Output", Output: &audio.OutputState{}},
		},
	}

	cmd := m.switchFocusedOutput()
	if cmd == nil {
		t.Fatal("switchFocusedOutput() returned nil command")
	}
	result, ok := cmd().(actionMsg)
	if !ok || result.err != nil {
		t.Fatalf("switchFocusedOutput() result = %#v, want successful action", result)
	}
	if fake.setDefaultUID != "focused-output" {
		t.Fatalf("SetDefaultOutput() UID = %q, want focused-output", fake.setDefaultUID)
	}
}

func TestSwitchActionShowsTimedConfirmation(t *testing.T) {
	fake := &fakeBackend{}
	m := model{
		client:   fake,
		selected: 0,
		devices:  []audio.Device{{UID: "focused-output", Name: "Focused Output", Output: &audio.OutputState{}}},
	}

	result := m.switchFocusedOutput()().(actionMsg)
	if result.notice != "Default output: Focused Output" {
		t.Fatalf("switch action notice = %q, want confirmation text", result.notice)
	}

	updated, _ := m.Update(result)
	withNotice := updated.(model)
	if withNotice.notice != result.notice || withNotice.level != statusNotice {
		t.Fatalf("updated notice = %q at level %d, want timed confirmation", withNotice.notice, withNotice.level)
	}

	expired, _ := withNotice.Update(clearNoticeMsg{notice: result.notice})
	if expired.(model).notice != "" {
		t.Fatalf("expired notice = %q, want confirmation cleared", expired.(model).notice)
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

// A partial-height block covers only part of its cell. Unless the rest of that
// cell is painted with the track colour, the terminal background shows through
// and tears a visible gap between the fill and the empty track above it.
func TestPartialBarRowIsPaintedOverTheTrack(t *testing.T) {
	volume := 0.55
	device := audio.Device{Output: &audio.OutputState{Volume: &volume}}

	// 55% of a ten-row bar is five full rows plus a half-filled sixth.
	partial := (model{}).renderBarCell(device, barHeight-6, false, false, columnWidth)
	if !strings.ContainsAny(ansi.Strip(partial), barPartialGlyphs) {
		t.Fatalf("bar row at 55%% = %q, want a partial-height block", ansi.Strip(partial))
	}

	empty := (model{}).renderBarCell(device, 0, false, false, columnWidth)
	if got, want := backgroundsIn(partial), backgroundsIn(empty); got != want {
		t.Fatalf("partial row background = %q, want the empty track background %q", got, want)
	}
}

// Every cell of a live bar carries the same track background, so no row can
// punch a hole through the bar regardless of the level.
func TestBarRowsNeverLeaveAGapInTheTrack(t *testing.T) {
	for _, muted := range []bool{false, true} {
		isMuted := muted
		empty := backgroundsIn((model{}).renderBarCell(
			audio.Device{Output: &audio.OutputState{Volume: new(float64), Muted: &isMuted}},
			0, false, false, columnWidth,
		))
		if empty == "" {
			t.Fatalf("empty track (muted=%t) has no background to match", isMuted)
		}
		for percent := 0; percent <= 100; percent++ {
			volume := float64(percent) / 100
			device := audio.Device{Output: &audio.OutputState{Volume: &volume, Muted: &isMuted}}
			for row := 0; row < barHeight; row++ {
				cell := (model{}).renderBarCell(device, row, false, false, columnWidth)
				if got := backgroundsIn(cell); got != empty {
					t.Fatalf("bar row %d at %d%% (muted=%t) background = %q, want the track background %q",
						row, percent, isMuted, got, empty)
				}
			}
		}
	}
}

func TestVolumeKeysStayResponsiveWhileBackendCallIsInFlight(t *testing.T) {
	fake := &fakeBackend{}
	volume := 0.5
	m := model{
		client:  fake,
		loading: true,
		devices: []audio.Device{{UID: "speakers", Name: "Speakers", Output: &audio.OutputState{Volume: &volume}}},
	}

	updated, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	queued := updated.(model)
	if cmd != nil {
		t.Fatal("volume key issued a second concurrent backend call")
	}
	if len(queued.queued) != 1 || queued.queued[0].percent != 55 || queued.queued[0].uid != "speakers" {
		t.Fatalf("queued volume = %#v, want a coalesced 55%% request for speakers", queued.queued)
	}
	if got := volumePercent(queued.devices[0].Output.Volume); got != 55 {
		t.Fatalf("previewed volume = %d%%, want the optimistic 55%%", got)
	}

	updated, cmd = queued.Update(actionMsg{})
	if cmd == nil {
		t.Fatal("completed action did not flush the queued volume")
	}
	if _, ok := cmd().(actionMsg); !ok {
		t.Fatalf("queued volume command produced %#v, want an action result", cmd())
	}
	if fake.setVolume != 55 || fake.setVolumeUID != "speakers" {
		t.Fatalf("SetVolume(%q, %d), want speakers at 55", fake.setVolumeUID, fake.setVolume)
	}
	if len(updated.(model).queued) != 0 {
		t.Fatal("queued volume was not cleared after being sent")
	}
}

// Moving focus while a call is in flight must not discard the pending change
// for the output left behind — the optimistic preview already shows its new
// level, so dropping the write would make the display lie.
func TestQueuedVolumeIsKeptPerOutput(t *testing.T) {
	fake := &recordingBackend{}
	speakers, headphones := 0.5, 0.5
	m := model{
		client:  fake,
		loading: true,
		devices: []audio.Device{
			{UID: "speakers", Output: &audio.OutputState{Volume: &speakers}},
			{UID: "headphones", Output: &audio.OutputState{Volume: &headphones}},
		},
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	moved, _ := updated.(model).Update(tea.KeyPressMsg{Code: tea.KeyRight})
	updated, _ = moved.(model).Update(tea.KeyPressMsg{Code: tea.KeyUp})

	pending := updated.(model)
	if len(pending.queued) != 2 {
		t.Fatalf("queued = %#v, want a pending change for each output", pending.queued)
	}

	// Drain the queue the way completed actions do.
	for range 2 {
		next, cmd := pending.Update(actionMsg{})
		pending = next.(model)
		if cmd == nil {
			t.Fatal("queued volume was not flushed")
		}
		cmd()
	}

	if got := fake.writes; len(got) != 2 || got[0] != (volumeRequest{"speakers", 55}) || got[1] != (volumeRequest{"headphones", 55}) {
		t.Fatalf("SetVolume calls = %#v, want both outputs written in order", got)
	}
}

type recordingBackend struct {
	fakeBackend
	writes []volumeRequest
}

func (r *recordingBackend) SetVolume(ctx context.Context, uid string, percent int) error {
	r.writes = append(r.writes, volumeRequest{uid: uid, percent: percent})
	return r.fakeBackend.SetVolume(ctx, uid, percent)
}

func TestFocusMovesWhileBackendCallIsInFlight(t *testing.T) {
	m := model{
		loading: true,
		devices: []audio.Device{{UID: "a", Output: &audio.OutputState{}}, {UID: "b", Output: &audio.OutputState{}}},
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	if updated.(model).selected != 1 {
		t.Fatalf("selected = %d, want focus to move while loading", updated.(model).selected)
	}
}

func TestDigitKeysSetAbsoluteVolumeLevel(t *testing.T) {
	fake := &fakeBackend{}
	volume := 0.5
	m := model{
		client:  fake,
		devices: []audio.Device{{UID: "speakers", Output: &audio.OutputState{Volume: &volume}}},
	}

	_, cmd := m.Update(tea.KeyPressMsg{Text: "3", Code: '3'})
	if cmd == nil {
		t.Fatal("digit key did not set a volume level")
	}
	cmd()
	if fake.setVolume != 30 {
		t.Fatalf("SetVolume() percent = %d, want 30", fake.setVolume)
	}
}

func TestHomeAndEndSetVolumeExtremes(t *testing.T) {
	for _, testCase := range []struct {
		name string
		code rune
		want int
	}{
		{name: "home", code: tea.KeyHome, want: 100},
		{name: "end", code: tea.KeyEnd, want: 0},
	} {
		fake := &fakeBackend{}
		volume := 0.5
		m := model{
			client:  fake,
			devices: []audio.Device{{UID: "speakers", Output: &audio.OutputState{Volume: &volume}}},
		}
		_, cmd := m.Update(tea.KeyPressMsg{Code: testCase.code})
		if cmd == nil {
			t.Fatalf("%s did not change the volume", testCase.name)
		}
		cmd()
		if fake.setVolume != testCase.want {
			t.Errorf("%s SetVolume() = %d, want %d", testCase.name, fake.setVolume, testCase.want)
		}
	}
}

func TestMouseWheelAdjustsFocusedVolume(t *testing.T) {
	fake := &fakeBackend{}
	volume := 0.5
	m := model{
		client:  fake,
		devices: []audio.Device{{UID: "speakers", Output: &audio.OutputState{Volume: &volume}}},
	}

	_, cmd := m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	if cmd == nil {
		t.Fatal("wheel up did not adjust the focused volume")
	}
	cmd()
	if fake.setVolume != 55 {
		t.Fatalf("wheel up SetVolume() = %d, want 55", fake.setVolume)
	}
}

func TestMouseClickFocusesTheColumnUnderThePointer(t *testing.T) {
	volume := 0.5
	device := func(uid string) audio.Device {
		return audio.Device{UID: uid, Name: uid, Output: &audio.OutputState{Volume: &volume}}
	}
	m := model{
		width:   80,
		height:  30,
		devices: []audio.Device{device("a"), device("b"), device("c")},
	}

	width := m.columnWidthFor(len(m.devices))
	block := len(m.devices)*width + 2*(len(m.devices)-1)
	left := (m.width - block) / 2

	updated, _ := m.Update(tea.MouseClickMsg{X: left + width + 2 + width/2, Y: 8, Button: tea.MouseLeft})
	if updated.(model).selected != 1 {
		t.Fatalf("selected = %d, want the clicked column", updated.(model).selected)
	}

	m.selected = 2
	updated, _ = m.Update(tea.MouseClickMsg{X: left + width + 1, Y: 8, Button: tea.MouseLeft})
	if updated.(model).selected != 2 {
		t.Fatal("a click in the gutter between columns changed the focus")
	}

	updated, _ = m.Update(tea.MouseClickMsg{X: left + width/2, Y: 0, Button: tea.MouseLeft})
	if updated.(model).selected != 2 {
		t.Fatal("a click on the header row changed the focus")
	}
}

func TestViewEnablesMouseTracking(t *testing.T) {
	if got := (model{}).View().MouseMode; got != tea.MouseModeCellMotion {
		t.Fatalf("view mouse mode = %v, want cell motion tracking", got)
	}
}

// truncate is applied to already-rendered lines, so it must count cells rather
// than runes. A rune slice cuts escape sequences in half and mismeasures wide
// characters, both of which corrupt the layout.
func TestTruncateCountsCellsNotRunes(t *testing.T) {
	styled := titleStyle.Render(" MACMIX ") + mutedStyle.Render("│ default output")
	if got := lipgloss.Width(truncate(styled, 12)); got != 12 {
		t.Errorf("truncated styled text width = %d, want 12", got)
	}

	wide := "スピーカー出力"
	if lipgloss.Width(wide) <= 7 {
		t.Fatalf("test needs a name wider than its rune count, got width %d", lipgloss.Width(wide))
	}
	for _, width := range []int{1, 2, 5, 6, 9} {
		if got := lipgloss.Width(truncate(wide, width)); got > width {
			t.Errorf("truncate(wide, %d) width = %d, want no wider than %d", width, got, width)
		}
		if got := lipgloss.Width(truncateDeviceName(wide, width)); got > width {
			t.Errorf("truncateDeviceName(wide, %d) width = %d, want no wider than %d", width, got, width)
		}
	}
}

// A terminal cell is about twice as tall as it is wide, so spare room goes to
// the bar's height. Growing the width instead would square the bar off and
// stop it reading as a vertical slider, and would not add any resolution.
func TestBarGrowsTallerNotWiderOnARoomyTerminal(t *testing.T) {
	volume := 0.5
	devices := []audio.Device{{UID: "speakers", Output: &audio.OutputState{Volume: &volume}}}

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
		body := ansi.Strip(m.renderBarCell(devices[0], 0, false, false, m.columnWidthFor(1)))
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

// Every binding in the central key map must be visible in the overlay. The
// help widget ellipsizes a row that does not fit, which hides whole groups.
func TestHelpOverlayWrapsInsteadOfHidingBindings(t *testing.T) {
	for _, width := range []int{120, 100, 80, 60, 44} {
		help := ansi.Strip(model{width: width, height: 40}.renderHelp())
		if strings.Contains(help, "…") && !strings.Contains(help, "Mouse") {
			t.Errorf("help at width %d is elided: %q", width, help)
		}
		for _, group := range defaultKeyMap.FullHelp() {
			for _, binding := range group {
				if !strings.Contains(help, binding.Help().Desc) {
					t.Errorf("help at width %d omits %q:\n%s", width, binding.Help().Desc, help)
				}
			}
		}
	}
}

type watchingBackend struct {
	fakeBackend
	changes chan struct{}
	watched int
}

func (w *watchingBackend) Watch(context.Context) (<-chan struct{}, error) {
	w.watched++
	return w.changes, nil
}

func TestWatchCmdSubscribesOnlyWhenTheBackendSupportsIt(t *testing.T) {
	watcher := &watchingBackend{changes: make(chan struct{}, 1)}
	cmd := model{client: watcher}.watchCmd()
	if cmd == nil {
		t.Fatal("a watching backend was not subscribed to")
	}
	started, ok := cmd().(watchStartedMsg)
	if !ok || started.err != nil || started.changes == nil {
		t.Fatalf("watch result = %#v, want a change channel", started)
	}
	if watcher.watched != 1 {
		t.Fatalf("Watch called %d times, want 1", watcher.watched)
	}

	// A backend without the optional capability must not be an error.
	if cmd := (model{client: &fakeBackend{}}).watchCmd(); cmd != nil {
		t.Fatal("a backend that cannot watch was subscribed to anyway")
	}
}

func TestWatchFailureFallsBackToPollingWithoutAnError(t *testing.T) {
	m := model{}
	updated, _ := m.Update(watchStartedMsg{err: errors.New("no listeners available")})
	fallback := updated.(model)
	if fallback.err != nil {
		t.Fatalf("err = %v, want an optional capability to fail quietly", fallback.err)
	}
	if fallback.watching {
		t.Fatal("model reports watching after the subscription failed")
	}
	if fallback.pollCmd() == nil {
		t.Fatal("polling did not continue after the subscription failed")
	}
}

func TestClosedWatchFallsBackToFastPolling(t *testing.T) {
	changes := make(chan struct{})
	close(changes)

	message := waitForChangeCmd(changes)()
	if message == nil {
		t.Fatal("closed watch returned no message")
	}

	updated, cmd := (model{watching: true, changes: changes}).Update(message)
	if updated.(model).watching {
		t.Fatal("model reports watching after the channel closed")
	}
	if cmd == nil {
		t.Fatal("no refresh after the watch channel closed")
	}
}

func TestExternalChangeRefreshesWhenIdle(t *testing.T) {
	volume := 0.5
	m := model{
		client:  &fakeBackend{},
		devices: []audio.Device{{UID: "speakers", Output: &audio.OutputState{Volume: &volume}}},
	}

	updated, cmd := m.Update(externalChangeMsg{})
	if cmd == nil {
		t.Fatal("external change produced no work")
	}
	if !updated.(model).loading {
		t.Fatal("external change did not reload devices")
	}
}

// A change arriving mid-edit must not reload, or the refresh would overwrite
// the optimistic preview and the queued write behind it.
func TestBackgroundRefreshDefersToPendingWork(t *testing.T) {
	volume := 0.5
	base := model{
		client:  &fakeBackend{},
		devices: []audio.Device{{UID: "speakers", Output: &audio.OutputState{Volume: &volume}}},
	}

	for name, m := range map[string]model{
		"in flight": {client: base.client, devices: base.devices, loading: true},
		"busy":      {client: base.client, devices: base.devices, busyUID: "speakers"},
		"queued": {client: base.client, devices: base.devices,
			queued: volumeQueue{{uid: "speakers", percent: 60}}},
	} {
		if cmd := m.backgroundRefresh(); cmd != nil {
			t.Errorf("%s: background refresh ran while user work was pending", name)
		}
	}

	if cmd := base.backgroundRefresh(); cmd == nil {
		t.Fatal("idle model did not accept a background refresh")
	}
}

func TestPollBacksOffWhileWatching(t *testing.T) {
	if (model{watching: true}).pollCmd() == nil || (model{}).pollCmd() == nil {
		t.Fatal("polling stopped entirely")
	}
	if watchedPollInterval <= unwatchedPollInterval {
		t.Fatalf("watched poll interval %v, want slower than the unwatched %v",
			watchedPollInterval, unwatchedPollInterval)
	}
}

func TestPollRearmsItself(t *testing.T) {
	volume := 0.5
	m := model{
		client:  &fakeBackend{},
		devices: []audio.Device{{UID: "speakers", Output: &audio.OutputState{Volume: &volume}}},
	}
	updated, cmd := m.Update(pollMsg{})
	if cmd == nil {
		t.Fatal("poll did not schedule the next tick")
	}
	if !updated.(model).loading {
		t.Fatal("poll did not reload devices while idle")
	}
}

// relativeLuminance is enough to compare how bright two bar colours render.
func relativeLuminance(t *testing.T, style lipgloss.Style) float64 {
	t.Helper()
	color := style.GetForeground()
	if color == nil {
		t.Fatal("style has no foreground to measure")
	}
	r, g, b, _ := color.RGBA()
	return 0.2126*float64(r) + 0.7152*float64(g) + 0.0722*float64(b)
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
	volume, muted := 0.27, true
	device := audio.Device{Output: &audio.OutputState{Volume: &volume, Muted: &muted}}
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

	cell := (model{}).renderBarCellAtHeight(device, partialRow, false, false, columnWidth, maxBarHeight)
	if strings.Contains(cell, foregroundOf(t, barMutedFilledStyle)) {
		t.Errorf("muted partial row = %q, want the blended colour, not the full fill colour", cell)
	}
	if !strings.Contains(cell, foregroundOf(t, barMutedPartialStyle)) {
		t.Errorf("muted partial row = %q, want the blended partial colour", cell)
	}
}

// foregroundOf returns the foreground colour spec a style emits, anchored to
// the start of an escape sequence. The spec is matched rather than the whole
// sequence because a bar cell combines the foreground and background into one.
func foregroundOf(t *testing.T, style lipgloss.Style) string {
	t.Helper()
	rendered := style.Render("x")
	match := regexp.MustCompile(`\x1b\[(?:[0-9;]*;)?(38;(?:2;\d+;\d+;\d+|5;\d+))`).FindStringSubmatch(rendered)
	if match == nil {
		t.Fatalf("style rendered no foreground colour: %q", rendered)
	}
	return match[1]
}

// A background refresh must not erase an action error before the user reads it.
func TestBackgroundRefreshKeepsActionError(t *testing.T) {
	volume := 0.5
	devices := []audio.Device{{UID: "speakers", Output: &audio.OutputState{Volume: &volume}}}
	actionErr := errors.New("set volume failed")
	m := model{client: &fakeBackend{}, devices: devices, err: actionErr}

	updated, _ := m.Update(devicesMsg{devices: devices})
	if got := updated.(model).err; got != actionErr {
		t.Fatalf("err = %v, want the action error kept", got)
	}
}

// A successful refresh clears an error that came from a failed device list.
func TestSuccessfulRefreshClearsListError(t *testing.T) {
	volume := 0.5
	devices := []audio.Device{{UID: "speakers", Output: &audio.OutputState{Volume: &volume}}}
	m := model{client: &fakeBackend{}}

	updated, _ := m.Update(devicesMsg{err: errors.New("list devices failed")})
	updated, _ = updated.(model).Update(devicesMsg{devices: devices})
	if got := updated.(model).err; got != nil {
		t.Fatalf("err = %v, want nil after a successful refresh", got)
	}
}

func TestMinimalViewShowsError(t *testing.T) {
	volume := 0.5
	m := model{
		client:  &fakeBackend{},
		devices: []audio.Device{{UID: "speakers", Name: "Speakers", Output: &audio.OutputState{Volume: &volume}}},
		width:   60,
		height:  6,
		err:     errors.New("set volume failed"),
	}
	if view := ansi.Strip(m.View().Content); !strings.Contains(view, "set volume failed") {
		t.Fatalf("minimal view hides the error:\n%s", view)
	}
}

func TestViewVerticallyCentersStageAndPinsFooterToBottom(t *testing.T) {
	volume := 0.5
	muted := false
	m := model{
		width:  100,
		height: 36,
		devices: []audio.Device{{
			UID:             "speakers",
			Name:            "MacBook Pro Speakers",
			IsDefaultOutput: true,
			Output:          &audio.OutputState{Channels: 2, Volume: &volume, Muted: &muted},
		}},
	}

	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	if len(lines) != m.height {
		t.Fatalf("view height = %d, want exact viewport height %d", len(lines), m.height)
	}
	if !strings.Contains(lines[0], "MACMIX") {
		t.Fatalf("top row = %q, want header pinned to top", lines[0])
	}
	if !strings.Contains(lines[len(lines)-1], "volume") {
		t.Fatalf("bottom row = %q, want footer pinned to bottom", lines[len(lines)-1])
	}
	if !strings.Contains(lines[len(lines)-2], "─") {
		t.Fatalf("row above footer = %q, want bottom divider", lines[len(lines)-2])
	}
	columnsTop, ok := m.columnsTopRow()
	if !ok || columnsTop <= 4 {
		t.Fatalf("columnsTopRow() = (%d, %t), want vertically centered offset > 4", columnsTop, ok)
	}
	if !strings.Contains(lines[columnsTop], "MacBook Pro Speakers") {
		t.Fatalf("row %d = %q, want column title at columnsTopRow()", columnsTop, lines[columnsTop])
	}
}

func TestHorizontalSlidingWindowShowsVisibleOutputsAndIndicators(t *testing.T) {
	volume := 0.5
	devices := make([]audio.Device, 5)
	for i := range devices {
		devices[i] = audio.Device{
			UID:    fmt.Sprintf("out-%d", i+1),
			Name:   fmt.Sprintf("Output %d", i+1),
			Output: &audio.OutputState{Volume: &volume},
		}
	}
	m := model{width: 50, height: 24, devices: devices}

	if m.terminalTooNarrow() {
		t.Fatal("terminalTooNarrow() = true at width 50, want multi-column sliding window")
	}
	if !m.isWindowed() {
		t.Fatal("isWindowed() = false, want true when 5 outputs exceed width 50")
	}
	indicator := ansi.Strip(m.renderWindowIndicator())
	if !strings.Contains(indicator, "Outputs 1–3 of 5") || !strings.Contains(indicator, "2 ›") {
		t.Fatalf("initial window indicator = %q, want Outputs 1–3 of 5 and 2 ›", indicator)
	}

	m.selected = 4
	m.syncWindowStart()
	indicator = ansi.Strip(m.renderWindowIndicator())
	if !strings.Contains(indicator, "‹ 2") || !strings.Contains(indicator, "Outputs 3–5 of 5") {
		t.Fatalf("shifted window indicator = %q, want ‹ 2 and Outputs 3–5 of 5", indicator)
	}
}

func TestMouseClickOnFocusedBarSetsVolumeAndDragScrubs(t *testing.T) {
	fake := &fakeBackend{}
	volume := 0.5
	m := model{
		client:   fake,
		width:    80,
		height:   30,
		selected: 0,
		devices: []audio.Device{
			{UID: "a", Name: "Speakers", Output: &audio.OutputState{Volume: &volume}},
			{UID: "b", Name: "Headphones", Output: &audio.OutputState{Volume: &volume}},
		},
	}

	width := m.columnWidthFor(len(m.devices))
	block := len(m.devices)*width + 2*(len(m.devices)-1)
	left := (m.width - block) / 2
	barTop, barRows, ok := m.barVerticalBounds()
	if !ok {
		t.Fatal("barVerticalBounds() = ok=false, want valid bounds")
	}

	// Clicking an unfocused column focuses it without changing volume.
	updated, cmd := m.Update(tea.MouseClickMsg{X: left + width + 2 + width/2, Y: barTop, Button: tea.MouseLeft})
	m = updated.(model)
	if m.selected != 1 {
		t.Fatalf("selected = %d, want 1 after clicking second column", m.selected)
	}
	if cmd != nil {
		t.Fatal("clicking an unfocused column should not immediately change its volume")
	}

	// Clicking the top row of the now-focused column sets volume to 100%.
	updated, cmd = m.Update(tea.MouseClickMsg{X: left + width + 2 + width/2, Y: barTop, Button: tea.MouseLeft})
	m = updated.(model)
	if cmd == nil {
		t.Fatal("clicking focused bar top row did not issue a volume command")
	}
	cmd()
	if fake.setVolume != 100 {
		t.Fatalf("top-row click SetVolume() = %d, want 100", fake.setVolume)
	}

	// Dragging to the bottom row scrubs volume to 0%.
	updated, _ = m.Update(tea.MouseMotionMsg{X: left + width + 2 + width/2, Y: barTop + barRows - 1, Button: tea.MouseLeft})
	m = updated.(model)
	if got := volumePercent(m.devices[1].Output.Volume); got != 0 {
		t.Fatalf("dragged preview volume = %d%%, want 0%%", got)
	}

	// Releasing stops the drag so further motion does not move the level.
	updated, _ = m.Update(tea.MouseReleaseMsg{Button: tea.MouseLeft})
	m = updated.(model)
	updated, _ = m.Update(tea.MouseMotionMsg{X: left + width + 2 + width/2, Y: barTop, Button: tea.MouseLeft})
	m = updated.(model)
	if got := volumePercent(m.devices[1].Output.Volume); got != 0 {
		t.Fatalf("post-release motion volume = %d%%, want unchanged 0%%", got)
	}
}

func TestOptimisticMuteTogglesImmediatelyAndRestoresOnError(t *testing.T) {
	fake := &fakeBackend{toggleMuteErr: errors.New("busy")}
	volume := 0.5
	muted := false
	m := model{
		client: fake,
		devices: []audio.Device{{
			UID:    "speakers",
			Name:   "Speakers",
			Output: &audio.OutputState{Volume: &volume, Muted: &muted},
		}},
	}

	updated, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeySpace})
	m = updated.(model)
	if cmd == nil {
		t.Fatal("Space did not trigger mute toggle")
	}
	if !*m.devices[0].Output.Muted {
		t.Fatal("muted = false immediately after toggle, want optimistic true")
	}

	updated, _ = m.Update(cmd())
	m = updated.(model)
	if *m.devices[0].Output.Muted {
		t.Fatal("muted = true after failed ToggleMute, want restored false")
	}
}

func TestSwitchOnAlreadyDefaultOutputShowsNoticeWithoutBackendCall(t *testing.T) {
	fake := &fakeBackend{}
	m := model{
		client: fake,
		devices: []audio.Device{{
			UID:             "speakers",
			Name:            "Speakers",
			IsDefaultOutput: true,
			Output:          &audio.OutputState{},
		}},
	}

	cmd := m.switchFocusedOutput()
	if fake.setDefaultUID != "" {
		t.Fatalf("SetDefaultOutput() called with %q, want no backend call", fake.setDefaultUID)
	}
	if !strings.Contains(m.notice, "Already default: Speakers") {
		t.Fatalf("notice = %q, want already-default notice", m.notice)
	}
	if cmd == nil {
		t.Fatal("expected timed clear command for already-default notice")
	}
}

func TestFocusDefaultKeyJumpsToDefaultOutput(t *testing.T) {
	volume := 0.5
	m := model{
		selected: 0,
		devices: []audio.Device{
			{UID: "a", Name: "A", Output: &audio.OutputState{Volume: &volume}},
			{UID: "b", Name: "B", IsDefaultOutput: true, Output: &audio.OutputState{Volume: &volume}},
			{UID: "c", Name: "C", Output: &audio.OutputState{Volume: &volume}},
		},
	}

	updated, _ := m.Update(tea.KeyPressMsg{Text: "d", Code: 'd'})
	if got := updated.(model).selected; got != 1 {
		t.Fatalf("selected = %d, want 1 (default output)", got)
	}
}

func TestShortHelpOverlayRetainsCoreShortcuts(t *testing.T) {
	volume := 0.5
	muted := false
	m := model{
		width:    60,
		height:   13,
		showHelp: true,
		devices: []audio.Device{{
			Name:   "Speakers",
			Output: &audio.OutputState{Volume: &volume, Muted: &muted},
		}},
	}

	help := ansi.Strip(m.renderHelp())
	for _, want := range []string{"Keyboard shortcuts", "focus", "switch", "mute"} {
		if !strings.Contains(help, want) {
			t.Errorf("short help overlay = %q, want %q", help, want)
		}
	}
	if lines := strings.Split(m.View().Content, "\n"); len(lines) > m.height {
		t.Fatalf("short help view height = %d, want at most %d", len(lines), m.height)
	}
}

func TestFocusSummaryIncludesChannelCountWhenRoomy(t *testing.T) {
	volume := 0.5
	m := model{
		width: 100,
		devices: []audio.Device{{
			Name:   "Speakers",
			Output: &audio.OutputState{Channels: 2, Volume: &volume},
		}},
	}

	summary := ansi.Strip(m.renderFocusSummary())
	if !strings.Contains(summary, "2ch") {
		t.Fatalf("focus summary = %q, want channel count 2ch", summary)
	}
}

// Pressing mute or switch right after a volume key must not be lost while
// the volume write is in flight; it runs once the write and refresh finish.
func TestMuteAndSwitchQueueBehindAnInFlightVolumeWrite(t *testing.T) {
	fake := &fakeBackend{}
	volume, muted := 0.5, false
	devices := func() []audio.Device {
		return []audio.Device{
			{UID: "speakers", Name: "Speakers", IsAlive: true, IsDefaultOutput: true,
				Output: &audio.OutputState{Volume: &volume, Muted: &muted}},
			{UID: "headphones", Name: "Headphones", IsAlive: true,
				Output: &audio.OutputState{Volume: &volume, Muted: &muted}},
		}
	}
	m := model{client: fake, devices: devices()}

	updated, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	if cmd == nil {
		t.Fatal("volume key did not start a write")
	}
	updated, cmd = updated.(model).Update(tea.KeyPressMsg{Code: 'm', Text: "m"})
	if cmd != nil {
		t.Fatal("mute started a second concurrent backend call")
	}
	updated, _ = updated.(model).Update(tea.KeyPressMsg{Code: tea.KeyRight})
	updated, cmd = updated.(model).Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd != nil {
		t.Fatal("switch started a second concurrent backend call")
	}
	pending := updated.(model)
	if len(pending.actions) != 2 {
		t.Fatalf("queued actions = %#v, want mute and switch", pending.actions)
	}
	if cmd := pending.backgroundRefresh(); cmd != nil {
		t.Fatal("background refresh ran while actions were queued")
	}

	// The volume write completes, then its refresh lands.
	next, _ := pending.Update(actionMsg{volume: &volumeRequest{uid: "speakers", percent: 55}})
	next, cmd = next.(model).Update(devicesMsg{devices: devices()})
	if cmd == nil {
		t.Fatal("idle model did not run the queued mute")
	}
	cmd()
	if fake.muteUID != "speakers" {
		t.Fatalf("ToggleMute() UID = %q, want speakers (focused when m was pressed)", fake.muteUID)
	}
	if fake.setDefaultUID != "" {
		t.Fatal("switch ran before the mute finished")
	}

	next, _ = next.(model).Update(actionMsg{})
	_, cmd = next.(model).Update(devicesMsg{devices: devices()})
	if cmd == nil {
		t.Fatal("idle model did not run the queued switch")
	}
	cmd()
	if fake.setDefaultUID != "headphones" {
		t.Fatalf("SetDefaultOutput() UID = %q, want headphones", fake.setDefaultUID)
	}
}

func TestRefreshQueuesWhileLoadingAndCollapses(t *testing.T) {
	m := model{
		client:  &fakeBackend{},
		loading: true,
		devices: []audio.Device{{UID: "speakers", IsAlive: true, Output: &audio.OutputState{}}},
	}
	updated, _ := m.Update(tea.KeyPressMsg{Code: 'r', Text: "r"})
	updated, _ = updated.(model).Update(tea.KeyPressMsg{Code: 'r', Text: "r"})
	if got := updated.(model).actions; len(got) != 1 || got[0].kind != actionRefresh {
		t.Fatalf("queued actions = %#v, want one refresh", got)
	}
	next, cmd := updated.(model).Update(devicesMsg{devices: m.devices})
	if cmd == nil || !next.(model).loading {
		t.Fatal("queued refresh did not run once idle")
	}
}

func TestFailedWriteDropsQueuedActionsAndKeepsTheError(t *testing.T) {
	writeErr := errors.New("write failed")
	m := model{
		client:  &fakeBackend{},
		loading: true,
		actions: []queuedAction{{kind: actionSwitch, uid: "speakers"}},
		devices: []audio.Device{{UID: "speakers", IsAlive: true, Output: &audio.OutputState{}}},
	}
	updated, _ := m.Update(actionMsg{err: writeErr})
	if len(updated.(model).actions) != 0 {
		t.Fatal("queued actions survived a failed write")
	}
	next, cmd := updated.(model).Update(devicesMsg{devices: m.devices, status: writeErr})
	if cmd != nil || next.(model).err == nil {
		t.Fatalf("after failed write: cmd=%v err=%v, want the error kept and nothing run", cmd != nil, next.(model).err)
	}
}

func TestPlainColorProfileDrawsTrackAndHeavyFocusFrame(t *testing.T) {
	volume := 0.3
	device := audio.Device{Output: &audio.OutputState{Volume: &volume}}

	colour := model{}
	if strings.Contains(ansi.Strip(colour.renderBarCell(device, 1, false, false, columnWidth)), barPlainTrackGlyph) {
		t.Fatal("colour terminal drew a plain-track glyph over the background track")
	}

	updated, _ := model{}.Update(tea.ColorProfileMsg{Profile: colorprofile.Ascii})
	plain := updated.(model)
	if !plain.plainColor {
		t.Fatal("ASCII colour profile was not recorded")
	}

	empty := ansi.Strip(plain.renderBarCell(device, 1, false, false, columnWidth))
	if !strings.Contains(empty, strings.Repeat(barPlainTrackGlyph, barWidth)) {
		t.Fatalf("empty plain row = %q, want a visible track", empty)
	}
	if !strings.Contains(empty, "│") || strings.Contains(empty, "┃") {
		t.Fatalf("unfocused plain row = %q, want a light frame", empty)
	}
	focusedTop := ansi.Strip(plain.renderBarCell(device, 0, true, false, columnWidth))
	focusedMid := ansi.Strip(plain.renderBarCell(device, 1, true, false, columnWidth))
	focusedBottom := ansi.Strip(plain.renderBarCell(device, barHeight-1, true, false, columnWidth))
	if !strings.Contains(focusedTop, "┏") || !strings.Contains(focusedMid, "┃") || !strings.Contains(focusedBottom, "┛") {
		t.Fatalf("focused plain frame = %q / %q / %q, want heavy edges", focusedTop, focusedMid, focusedBottom)
	}

	for _, profile := range []colorprofile.Profile{colorprofile.ANSI, colorprofile.TrueColor} {
		updated, _ = plain.Update(tea.ColorProfileMsg{Profile: profile})
		if updated.(model).plainColor {
			t.Fatalf("profile %v still treated as colourless", profile)
		}
	}
}
