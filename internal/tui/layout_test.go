package tui

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/olujicz/macmix/internal/audio"
)

// Header

func TestHeaderShowsDefaultOutputInCompactStatusLine(t *testing.T) {
	m := model{
		width:   80,
		devices: []audio.Device{named("External Headphones", asDefault(), vol(0.28), withMute(false))},
	}

	header := m.renderHeader()
	for _, want := range []string{"MACMIX", "DEFAULT:", "External Headphones", "28%", "unmuted"} {
		if !strings.Contains(header, want) {
			t.Errorf("header = %q, want it to contain %q", header, want)
		}
	}
}

func TestHeaderShowsLiveOutputCount(t *testing.T) {
	m := model{
		width: 100,
		devices: []audio.Device{
			named("External Headphones", asDefault(), vol(0.28)),
			named("Display Audio", vol(0.28)),
		},
	}

	header := ansi.Strip(m.renderHeader())
	if !strings.Contains(header, "2 OUTPUTS") {
		t.Fatalf("header = %q, want live output count", header)
	}
}

func TestHeaderFitsNarrowTerminalWidth(t *testing.T) {
	m := model{
		width:   40,
		devices: []audio.Device{named("External Headphones", asDefault(), vol(0.25), withMute(false))},
	}

	if got := lipgloss.Width(m.renderHeader()); got > m.width {
		t.Fatalf("header width = %d, want at most %d", got, m.width)
	}
}

// Footer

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
		t.Run(fmt.Sprintf("width %d", width), func(t *testing.T) {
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
		})
	}
}

func TestHelpFooterFitsNarrowTerminalWidth(t *testing.T) {
	m := model{width: 14}
	if got := lipgloss.Width(m.renderHelpFooter()); got > m.width {
		t.Fatalf("help footer width = %d, want at most %d", got, m.width)
	}
}

func TestLoadingStatusUsesOperationTextWithoutSpinner(t *testing.T) {
	m := newModel(&fakeBackend{})
	m.width = 100
	m.height = 30
	m.devices = []audio.Device{named("Speakers", vol(0.5))}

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

// Help

func TestHelpListsCentralKeyMapBindings(t *testing.T) {
	for _, test := range []struct {
		name  string
		width int
		want  []string
	}{
		{name: "wide", width: 100, want: []string{"volume", "previous output", "next output", "switch", "mute", "refresh", "quit"}},
		{name: "narrow stacks groups", width: 40, want: []string{"volume up", "previous output", "switch", "mute", "refresh", "quit"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			help := (model{width: test.width}).renderHelp()
			for _, want := range test.want {
				if !strings.Contains(help, want) {
					t.Errorf("help at width %d = %q, want %q from central key map", test.width, help, want)
				}
			}
		})
	}
}

// Every binding in the central key map must be visible in the overlay. The
// help widget ellipsizes a row that does not fit, which hides whole groups.
func TestHelpOverlayWrapsInsteadOfHidingBindings(t *testing.T) {
	for _, width := range []int{120, 100, 80, 60, 44} {
		t.Run(fmt.Sprintf("width %d", width), func(t *testing.T) {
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
		})
	}
}

func TestHelpViewFitsShortTerminalHeight(t *testing.T) {
	for _, height := range []int{10, 5, 1} {
		t.Run(fmt.Sprintf("height %d", height), func(t *testing.T) {
			m := model{width: 40, height: height, showHelp: true}
			if got := len(strings.Split(m.View().Content, "\n")); got > m.height {
				t.Fatalf("help view height = %d, want at most %d at terminal height %d", got, m.height, height)
			}
		})
	}
}

func TestShortHelpOverlayRetainsCoreShortcuts(t *testing.T) {
	m := model{
		width:    60,
		height:   13,
		showHelp: true,
		devices:  []audio.Device{named("Speakers", vol(0.5), withMute(false))},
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

func TestUnavailableFocusedControlsAreOmittedFromFooterAndHelp(t *testing.T) {
	m := model{
		width:   100,
		devices: []audio.Device{named("HDMI Display", fixedLevel())},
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
	for _, test := range []struct {
		muted bool
		want  string
	}{
		{muted: false, want: "m mute"},
		{muted: true, want: "m unmute"},
	} {
		t.Run(test.want, func(t *testing.T) {
			m := model{
				width:   100,
				devices: []audio.Device{named("Speakers", vol(0.5), withMute(test.muted))},
			}
			footer := ansi.Strip(m.renderFooter())
			help := ansi.Strip(m.renderHelp())
			for name, view := range map[string]string{"footer": footer, "help": help} {
				if !strings.Contains(view, test.want) {
					t.Errorf("%s = %q, want %q", name, view, test.want)
				}
			}
		})
	}
}

// Columns

func TestColumnsOmitRedundantText(t *testing.T) {
	for _, test := range []struct {
		name   string
		m      model
		banned string
	}{
		{
			name:   "busy output has no status text",
			m:      model{busyUID: "speakers", devices: []audio.Device{output("speakers", withName("Speakers"), vol(0.5))}},
			banned: "UPDATING",
		},
		{
			name:   "focus has no title marker",
			m:      model{devices: []audio.Device{named("Speakers", vol(0.5))}},
			banned: ">",
		},
		{
			name:   "focus has no status label",
			m:      model{devices: []audio.Device{named("Focused Output", vol(0.5))}},
			banned: "FOCUS",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if columns := test.m.renderColumns(); strings.Contains(columns, test.banned) {
				t.Fatalf("columns = %q, should omit %q", columns, test.banned)
			}
		})
	}
}

func TestColumnMetadataAlignsWithSliderBody(t *testing.T) {
	device := named("Focused Output", asDefault(), vol(0.25))
	columns := ansi.Strip((model{selected: 0}).renderDeviceColumns([]audio.Device{device}, 0, columnWidth, barHeight))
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

func TestFixedOutputTitleShowsUnavailableVolumeIndicator(t *testing.T) {
	device := named("HDMI Display", fixedLevel())
	columns := ansi.Strip((model{}).renderDeviceColumns([]audio.Device{device}, 0, columnWidth, barHeight))
	if !strings.Contains(columns, "⊘") {
		t.Fatalf("fixed output columns = %q, want unavailable-volume indicator", columns)
	}
}

func TestColumnWidthShrinksForNarrowTerminal(t *testing.T) {
	m := model{width: 50}
	if got := m.columnWidthFor(3); got != 15 {
		t.Fatalf("columnWidthFor(3) = %d, want 15", got)
	}
}

func TestLongDeviceNamesKeepTheirDistinguishingSuffix(t *testing.T) {
	got := truncateDeviceName("Left Channel Headphones", 14)
	if got != "Left Ch…phones" {
		t.Fatalf("truncateDeviceName() = %q, want %q", got, "Left Ch…phones")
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

func TestCenterBlockPadsContentWithinTerminalWidth(t *testing.T) {
	got := centerBlock("AA\nBBBB", 10)
	want := "   AA\n   BBBB"
	if got != want {
		t.Fatalf("centerBlock() = %q, want %q", got, want)
	}
}

// Narrow, compact and windowed layouts

func TestNarrowTerminalShowsFocusedOutputInsteadOfOnlyResizeWarning(t *testing.T) {
	m := model{
		width:    40,
		selected: 1,
		devices: []audio.Device{
			named("Speakers", vol(0.5)),
			named("Headphones", vol(0.5)),
			named("HDMI", vol(0.5)),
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

func TestNarrowTerminalShowsFocusedOutputInsteadOfOverflowingColumns(t *testing.T) {
	m := model{
		width:   28,
		devices: []audio.Device{named("", vol(0.5)), named("", vol(0.5)), named("", vol(0.5))},
	}

	if !m.terminalTooNarrow() {
		t.Fatal("terminalTooNarrow() = false, want true")
	}
	if got := m.renderNarrowTerminal(); !strings.Contains(got, "Output 1/3") {
		t.Fatalf("renderNarrowTerminal() = %q, want focused output view", got)
	}
}

func TestCompactFocusedOutputOmitsStructuralMarker(t *testing.T) {
	m := model{devices: []audio.Device{named("Headphones", vol(0.5))}}

	if summary := m.renderCompactTerminal(); strings.Contains(summary, ">") {
		t.Fatalf("compact summary = %q, want focus without a title marker", summary)
	}
}

func TestHorizontalSlidingWindowShowsVisibleOutputsAndIndicators(t *testing.T) {
	devices := make([]audio.Device, 5)
	for i := range devices {
		devices[i] = output(fmt.Sprintf("out-%d", i+1), withName(fmt.Sprintf("Output %d", i+1)), vol(0.5))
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

func TestFocusSummaryIncludesChannelCountWhenRoomy(t *testing.T) {
	m := model{
		width:   100,
		devices: []audio.Device{named("Speakers", stereo(), vol(0.5))},
	}

	summary := ansi.Strip(m.renderFocusSummary())
	if !strings.Contains(summary, "2ch") {
		t.Fatalf("focus summary = %q, want channel count 2ch", summary)
	}
}

// Whole view

func TestViewDeclaresTerminalModes(t *testing.T) {
	view := (model{}).View()
	if !view.AltScreen {
		t.Fatal("view.AltScreen = false, want declarative alternate-screen mode")
	}
	if !view.ReportFocus {
		t.Fatal("view.ReportFocus = false, want terminal focus reporting")
	}
	if !view.KeyboardEnhancements.ReportEventTypes {
		t.Fatal("keyboard enhancements do not request event types")
	}
	if got := view.MouseMode; got != tea.MouseModeCellMotion {
		t.Fatalf("view mouse mode = %v, want cell motion tracking", got)
	}
}

// A Bluetooth name is chosen by whoever owns the device, so the mixer must
// never pass its escape sequences or invisible characters to the terminal.
func TestViewStripsEscapesFromDeviceNames(t *testing.T) {
	rlo := string(rune(0x202e))
	lineSep := string(rune(0x2028))
	m := model{width: 100, height: 30}
	m.setDevices([]audio.Device{
		output("evil", withName("Evil\x1b]0;pwned\x07\nPods"+rlo+lineSep), alive(), asDefault(), vol(0.5)),
	})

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
	m := model{
		width:    100,
		height:   30,
		selected: 1,
		devices: []audio.Device{
			named("Speakers", vol(0.72)),
			named("Studio Headphones", vol(0.72), withMute(true)),
		},
	}

	view := ansi.Strip(m.View().Content)
	for _, want := range []string{"FOCUSED", "Studio Headphones", "72%", "MUTED"} {
		if !strings.Contains(view, want) {
			t.Errorf("view = %q, want focused summary to contain %q", view, want)
		}
	}
}

func TestViewFitsConfiguredTerminalBounds(t *testing.T) {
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
				devices[index] = named(fmt.Sprintf("Output %d", index+1), vol(0.5))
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
		t.Run(fmt.Sprintf("loading=%t", loading), func(t *testing.T) {
			m := model{width: 20, height: 12, loading: loading}
			for lineNumber, line := range strings.Split(m.View().Content, "\n") {
				if got := lipgloss.Width(line); got > m.width {
					t.Fatalf("loading=%t line %d width = %d, want at most %d: %q", loading, lineNumber+1, got, m.width, line)
				}
			}
		})
	}
}

func TestMinimalViewShowsError(t *testing.T) {
	m := model{
		client:  &fakeBackend{},
		devices: []audio.Device{output("speakers", withName("Speakers"), vol(0.5))},
		width:   60,
		height:  6,
		err:     errors.New("set volume failed"),
	}
	if view := ansi.Strip(m.View().Content); !strings.Contains(view, "set volume failed") {
		t.Fatalf("minimal view hides the error:\n%s", view)
	}
}

func TestViewCentersMixerColumnsHorizontally(t *testing.T) {
	m := model{
		width: 100,
		devices: []audio.Device{
			named("Speakers", vol(0.5)),
			named("Headphones", vol(0.5)),
			named("HDMI", vol(0.5)),
		},
	}

	var barLine string
	for line := range strings.SplitSeq(ansi.Strip(m.View().Content), "\n") {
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
	width, left := columnGeometry(m)
	want := left + (width-(barWidth+6))/2

	firstMarker := strings.Index(barLine, "100")
	if firstMarker != want {
		t.Fatalf("first scale marker column = %d, want centered column %d: %q", firstMarker, want, barLine)
	}
	if left <= 0 || left*2 > m.width {
		t.Fatalf("column block starting at %d in a %d-wide view is not centred", left, m.width)
	}
}

func TestViewCentersHeaderAndFooterHorizontally(t *testing.T) {
	m := model{
		width:   100,
		devices: []audio.Device{named("External Headphones", asDefault(), vol(0.5), withMute(false))},
	}

	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	headerWidth := lipgloss.Width(ansi.Strip(m.renderHeader()))
	wantHeaderLeading := (m.width-headerWidth)/2 + 1 // renderHeader starts with one space.
	headerLeading := len(lines[0]) - len(strings.TrimLeft(lines[0], " "))
	if headerLeading != wantHeaderLeading {
		t.Fatalf("header leading spaces = %d, want %d: %q", headerLeading, wantHeaderLeading, lines[0])
	}

	footerWidth := 0
	for line := range strings.SplitSeq(ansi.Strip(m.renderFooter()), "\n") {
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

func TestViewVerticallyCentersStageAndPinsFooterToBottom(t *testing.T) {
	m := model{
		width:  100,
		height: 36,
		devices: []audio.Device{
			output("speakers", withName("MacBook Pro Speakers"), asDefault(), stereo(), vol(0.5), withMute(false)),
		},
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

// Hit-testing

func TestMouseClickFocusesTheColumnUnderThePointer(t *testing.T) {
	m := model{
		width:  80,
		height: 30,
		devices: []audio.Device{
			output("a", withName("a"), vol(0.5)),
			output("b", withName("b"), vol(0.5)),
			output("c", withName("c"), vol(0.5)),
		},
	}
	width, left := columnGeometry(m)

	clicked, _ := update(t, m, tea.MouseClickMsg{X: left + width + 2 + width/2, Y: 8, Button: tea.MouseLeft})
	if clicked.selected != 1 {
		t.Fatalf("selected = %d, want the clicked column", clicked.selected)
	}

	m.selected = 2
	clicked, _ = update(t, m, tea.MouseClickMsg{X: left + width + 1, Y: 8, Button: tea.MouseLeft})
	if clicked.selected != 2 {
		t.Fatal("a click in the gutter between columns changed the focus")
	}

	clicked, _ = update(t, m, tea.MouseClickMsg{X: left + width/2, Y: 0, Button: tea.MouseLeft})
	if clicked.selected != 2 {
		t.Fatal("a click on the header row changed the focus")
	}
}

// A drag belongs to the output it started on. When focus lands elsewhere with
// the button still down, motion must not write to the newly focused output.
func TestDragNeverMovesToAnotherOutput(t *testing.T) {
	speakers := output("a", withName("Speakers"), vol(0.5), alive())
	headphones := output("b", withName("Headphones"), vol(0.5), alive())
	for name, moveFocus := range map[string]tea.Msg{
		"focus moved by key":  keyPress(tea.KeyTab),
		"output disconnected": devicesMsg{devices: []audio.Device{headphones}},
	} {
		t.Run(name, func(t *testing.T) {
			m := model{client: &fakeBackend{}, width: 80, height: 30, devices: []audio.Device{speakers, headphones}}
			width, left := columnGeometry(m)
			barTop, barRows, ok := m.barVerticalBounds()
			if !ok {
				t.Fatal("barVerticalBounds() = ok=false, want valid bounds")
			}

			// Press on the bar, let that write finish, then lose the focus.
			m, _ = update(t, m,
				tea.MouseClickMsg{X: left + width/2, Y: barTop, Button: tea.MouseLeft},
				actionMsg{volume: &volumeRequest{uid: "a", percent: 100}},
				moveFocus,
			)
			if !m.draggingBar || m.focusedUID() != "b" {
				t.Fatalf("setup: dragging = %t, focus = %q; want a held drag and focus on b", m.draggingBar, m.focusedUID())
			}

			m, cmd := update(t, m, tea.MouseMotionMsg{X: left + width/2, Y: barTop + barRows - 1, Button: tea.MouseLeft})
			focused, _ := m.focusedOutput()
			if got := volumePercent(focused.Output.Volume); got != 50 {
				t.Errorf("drag moved %s to %d%%, want it left at 50%%", focused.Name, got)
			}
			if cmd != nil || len(m.queued) > 0 {
				t.Errorf("drag issued a write: queued = %v", m.queued)
			}
		})
	}
}

func TestMouseClickOnFocusedBarSetsVolumeAndDragScrubs(t *testing.T) {
	fake := &fakeBackend{}
	m := model{
		client: fake,
		width:  80,
		height: 30,
		devices: []audio.Device{
			output("a", withName("Speakers"), vol(0.5)),
			output("b", withName("Headphones"), vol(0.5)),
		},
	}

	width, left := columnGeometry(m)
	secondColumn := left + width + 2 + width/2
	barTop, barRows, ok := m.barVerticalBounds()
	if !ok {
		t.Fatal("barVerticalBounds() = ok=false, want valid bounds")
	}

	// Clicking an unfocused column focuses it without changing volume.
	m, cmd := update(t, m, tea.MouseClickMsg{X: secondColumn, Y: barTop, Button: tea.MouseLeft})
	if m.selected != 1 {
		t.Fatalf("selected = %d, want 1 after clicking second column", m.selected)
	}
	if cmd != nil {
		t.Fatal("clicking an unfocused column should not immediately change its volume")
	}

	// Clicking the top row of the now-focused column sets volume to 100%.
	m, cmd = update(t, m, tea.MouseClickMsg{X: secondColumn, Y: barTop, Button: tea.MouseLeft})
	if cmd == nil {
		t.Fatal("clicking focused bar top row did not issue a volume command")
	}
	cmd()
	if fake.setVolume != 100 {
		t.Fatalf("top-row click SetVolume() = %d, want 100", fake.setVolume)
	}

	// Dragging to the bottom row scrubs volume to 0%.
	m, _ = update(t, m, tea.MouseMotionMsg{X: secondColumn, Y: barTop + barRows - 1, Button: tea.MouseLeft})
	if got := volumePercent(m.devices[1].Output.Volume); got != 0 {
		t.Fatalf("dragged preview volume = %d%%, want 0%%", got)
	}

	// Releasing stops the drag so further motion does not move the level.
	m, _ = update(t, m,
		tea.MouseReleaseMsg{Button: tea.MouseLeft},
		tea.MouseMotionMsg{X: secondColumn, Y: barTop, Button: tea.MouseLeft},
	)
	if got := volumePercent(m.devices[1].Output.Volume); got != 0 {
		t.Fatalf("post-release motion volume = %d%%, want unchanged 0%%", got)
	}
}
