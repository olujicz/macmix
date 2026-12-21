package tui

import (
	"fmt"
	"math"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/olujicz/macmix/internal/audio"
)

func (m model) View() tea.View {
	if m.height > 0 && m.height < 8 {
		if m.showHelp {
			return m.renderMinimalHelpView()
		}
		return m.renderMinimalView()
	}

	topChrome := centerBlock(m.renderHeader(), m.width) + "\n" + m.renderDivider()

	if m.showHelp {
		stage := centerBlock(m.renderHelp(), m.width)
		var bottomChrome string
		if m.height > 0 && m.height <= 10 {
			bottomChrome = centerBlock(m.renderHelpFooter(), m.width)
		} else {
			bottomChrome = m.renderDivider() + "\n" + centerBlock(m.renderHelpFooter(), m.width)
		}
		return m.renderView(m.assembleViewport(topChrome, stage, bottomChrome))
	}

	stage := m.renderStage()
	bottomChrome := centerBlock(m.renderStatusLine(), m.width) + "\n" +
		m.renderDivider() + "\n" +
		centerBlock(m.renderFooter(), m.width)
	return m.renderView(m.assembleViewport(topChrome, stage, bottomChrome))
}

func (m model) renderStage() string {
	if m.loading && len(m.devices) == 0 {
		return centerBlock(truncateBlock("Loading audio devices…", m.width), m.width)
	}
	if len(m.devices) == 0 {
		return centerBlock(truncateBlock("No live output devices found.", m.width), m.width)
	}
	if m.compactLayout() {
		return centerBlock(truncateBlock(m.renderCompactTerminal(), m.width), m.width)
	}
	if m.terminalTooNarrow() {
		return centerBlock(truncateBlock(m.renderNarrowTerminal(), m.width), m.width)
	}

	parts := []string{
		centerBlock(m.renderFocusSummary(), m.width),
		"",
	}
	if m.isWindowed() {
		parts = append(parts, centerBlock(m.renderWindowIndicator(), m.width))
	}
	parts = append(parts, centerBlock(truncateBlock(m.renderColumns(), m.width), m.width))
	return strings.Join(parts, "\n")
}

func (m model) stagePadding(topLines, stageLines, bottomLines int) (padTop, padBottom int) {
	if m.height <= 0 {
		return 0, 0
	}
	available := m.height - topLines - bottomLines
	if available <= stageLines {
		return 0, 0
	}
	padTop = (available - stageLines) / 2
	padBottom = available - stageLines - padTop
	return padTop, padBottom
}

func (m model) assembleViewport(topChrome, stage, bottomChrome string) string {
	topLines := countLines(topChrome)
	stageLines := countLines(stage)
	bottomLines := countLines(bottomChrome)
	padTop, padBottom := m.stagePadding(topLines, stageLines, bottomLines)

	var builder strings.Builder
	builder.WriteString(topChrome)
	builder.WriteByte('\n')
	for range padTop {
		builder.WriteByte('\n')
	}
	builder.WriteString(stage)
	builder.WriteByte('\n')
	for range padBottom {
		builder.WriteByte('\n')
	}
	builder.WriteString(bottomChrome)
	return builder.String()
}

func countLines(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(s, "\n") + 1
}

func (m model) renderView(content string) tea.View {
	view := tea.NewView(content)
	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion
	view.ReportFocus = true
	view.KeyboardEnhancements.ReportEventTypes = true
	view.WindowTitle = "MacMix"
	return view
}

func (m model) appendBoundedLines(lines *[]string, content string) {
	for _, line := range strings.Split(content, "\n") {
		if m.height > 0 && len(*lines) >= m.height {
			return
		}
		if m.width > 0 {
			line = truncate(line, m.width)
		}
		*lines = append(*lines, line)
	}
}

func centerBlock(content string, width int) string {
	if content == "" || width <= 0 {
		return content
	}

	lines := strings.Split(content, "\n")
	blockWidth := 0
	for _, line := range lines {
		blockWidth = max(blockWidth, lipgloss.Width(line))
	}
	if blockWidth >= width {
		return content
	}

	leftPadding := (width - blockWidth) / 2
	prefix := strings.Repeat(" ", leftPadding)
	for index := range lines {
		lines[index] = prefix + lines[index]
	}
	return strings.Join(lines, "\n")
}

func truncateBlock(content string, width int) string {
	if content == "" || width <= 0 {
		return content
	}
	lines := strings.Split(content, "\n")
	for index := range lines {
		lines[index] = truncate(lines[index], width)
	}
	return strings.Join(lines, "\n")
}

func (m model) renderMinimalView() tea.View {
	lines := make([]string, 0, m.height)
	m.appendBoundedLines(&lines, centerBlock(m.renderHeader(), m.width))
	if m.height >= 2 {
		m.appendBoundedLines(&lines, m.renderDivider())
	}

	if m.height >= 3 {
		if len(m.devices) > 0 {
			compact := strings.Split(centerBlock(m.renderCompactTerminal(), m.width), "\n")
			if m.height >= 5 {
				m.appendBoundedLines(&lines, compact[0])
			}
			m.appendBoundedLines(&lines, compact[len(compact)-1])
		} else if m.loading {
			m.appendBoundedLines(&lines, "Loading audio devices…")
		} else {
			m.appendBoundedLines(&lines, "No live output devices found.")
		}
	}
	if m.height >= 6 && (m.err != nil || m.notice != "") {
		m.appendBoundedLines(&lines, m.renderStatusLine())
	}
	if m.height >= 7 {
		m.appendBoundedLines(&lines, centerBlock(m.renderFooter(), m.width))
	}

	return m.renderView(strings.Join(lines, "\n"))
}

func (m model) renderMinimalHelpView() tea.View {
	lines := make([]string, 0, m.height)
	k := m.activeKeyMap()
	add := func(content string) {
		if m.width > 0 {
			content = truncate(content, m.width)
		}
		lines = append(lines, mutedStyle.Render(centerBlock(content, m.width)))
	}

	add("? close help · q quit")
	if m.height >= 2 {
		add(strings.Repeat("─", max(m.width, 1)))
	}
	if m.height >= 3 {
		actions := []string{"←→ focus", "Enter switch"}
		if k.VolumeUp.Enabled() {
			actions = append([]string{"↑↓ volume"}, actions...)
		}
		add(strings.Join(actions, " · "))
	}
	if m.height >= 4 {
		actions := []string{"r refresh", "Esc close"}
		if k.Mute.Enabled() {
			actions = append([]string{k.Mute.Help().Key + " " + k.Mute.Help().Desc}, actions...)
		}
		add(strings.Join(actions, " · "))
	}

	return m.renderView(strings.Join(lines, "\n"))
}

func (m model) renderStatusLine() string {
	if m.err != nil {
		message := "× Error: " + m.err.Error()
		if m.width > 0 {
			message = truncate(message, m.width)
		}
		return errorStyle.Render(message)
	}
	if m.notice == "" {
		if m.loading && len(m.devices) > 0 {
			return m.renderOperationStatus()
		}
		return " "
	}

	message := "✓ " + m.notice
	style := defaultStyle
	if m.level == statusWarning {
		message = "! " + m.notice
		style = noticeStyle
	}
	if m.width > 0 {
		message = truncate(message, m.width)
	}
	return style.Render(message)
}

func (m model) renderOperationStatus() string {
	message := "Refreshing audio devices…"
	if m.busyUID != "" {
		message = "Saving audio changes…"
	}
	content := mutedStyle.Render(message)
	if m.width > 0 {
		content = truncate(content, m.width)
	}
	return content
}

func (m model) renderFocusSummary() string {
	device, ok := m.focusedOutput()
	if !ok {
		return mutedStyle.Render("No focused output")
	}

	percent := "n/a"
	state := "FIXED"
	stateStyle := barFixedStyle
	if device.Output != nil && device.Output.Volume != nil {
		percent = fmt.Sprintf("%d%%", volumePercent(device.Output.Volume))
		state = "READY"
		stateStyle = defaultStyle
		if device.Output.Muted == nil {
			state = "MUTE N/A"
			stateStyle = barFixedStyle
		} else if *device.Output.Muted {
			state = "MUTED"
			stateStyle = mutedStatusStyle
		}
	}
	if m.busyUID == device.UID {
		state = "SAVING…"
		stateStyle = busyFrameStyle
	}

	separator := mutedStyle.Render("  ·  ")
	percentText := defaultStyle.Render(percent)
	stateText := stateStyle.Render(state)
	channelText := ""
	if device.Output != nil && device.Output.Channels > 0 && (m.width <= 0 || m.width >= 64) {
		channelText = separator + mutedStyle.Render(fmt.Sprintf("%dch", device.Output.Channels))
	}
	defaultText := ""
	if device.IsDefaultOutput {
		defaultText = separator + defaultStyle.Render("DEFAULT")
	}
	nameWidth := lipgloss.Width(deviceDisplayName(device))
	if m.width > 0 {
		nameWidth = m.width - (lipgloss.Width("FOCUSED") + lipgloss.Width(separator) +
			lipgloss.Width(separator) + lipgloss.Width(percent) +
			lipgloss.Width(separator) + lipgloss.Width(state) +
			lipgloss.Width(channelText) + lipgloss.Width(defaultText))
	}
	name := truncateDeviceName(deviceDisplayName(device), nameWidth)
	if name == "" {
		name = "output"
	}

	content := focusSummaryStyle.Render("FOCUSED") + separator + focusStyle.Render(name) +
		separator + percentText + separator + stateText + channelText + defaultText
	if m.width > 0 {
		content = truncate(content, m.width)
	}
	return content
}

func (m model) helpModel(width int, showAll bool) help.Model {
	helpView := m.helpView
	if helpView.ShortSeparator == "" {
		helpView = help.New()
		helpView.Styles = newHelpStyles()
	}
	if width < 0 {
		width = 0
	}
	helpView.SetWidth(width)
	helpView.ShowAll = showAll
	return helpView
}

func (m model) renderHelp() string {
	// The help overlay has a fixed amount of chrome around it. On a short
	// terminal, keep the overlay useful and bounded instead of letting the
	// full keymap push the footer below the viewport.
	if m.height > 0 && m.height < 16 {
		if m.height <= 10 || (m.width > 0 && m.width < 12) {
			content := "? close · q quit"
			if m.width > 0 {
				content = truncate(content, m.width)
			}
			return mutedStyle.Render(content)
		}
		k := m.activeKeyMap()
		innerWidth := m.width - helpStyle.GetHorizontalFrameSize()
		lines := []string{titleStyle.Render("Keyboard shortcuts")}
		if k.VolumeUp.Enabled() {
			lines = append(lines, keyStyle.Render("↑↓/kj")+" "+mutedStyle.Render("vol  ")+
				keyStyle.Render("⇧↑↓")+" "+mutedStyle.Render("1%  ")+
				keyStyle.Render("0–9")+" "+mutedStyle.Render("set"))
		}
		lines = append(lines, keyStyle.Render("←→/hl")+" "+mutedStyle.Render("focus  ")+
			keyStyle.Render("d")+" "+mutedStyle.Render("default  ")+
			keyStyle.Render("Enter")+" "+mutedStyle.Render("switch"))
		third := keyStyle.Render("r") + " " + mutedStyle.Render("refresh  ") +
			keyStyle.Render("?/Esc") + " " + mutedStyle.Render("close")
		if k.Mute.Enabled() {
			third = keyStyle.Render("m/Space") + " " + mutedStyle.Render(k.Mute.Help().Desc+"  ") + third
		}
		lines = append(lines, third)
		for index := range lines {
			if innerWidth > 0 {
				lines[index] = truncate(lines[index], innerWidth)
			}
		}
		return helpStyle.Render(strings.Join(lines, "\n"))
	}

	width := m.width - helpStyle.GetHorizontalFrameSize()
	mouseHint := "Mouse  wheel or click/drag bar adjusts volume · click focuses an output"
	if !m.activeKeyMap().VolumeUp.Enabled() {
		mouseHint = "Mouse  click focuses an output"
	}
	content := strings.Join([]string{
		titleStyle.Render("Keyboard shortcuts"),
		"",
		m.renderShortcutGroups(width),
		"",
		mutedStyle.Render(truncate(mouseHint, width)),
	}, "\n")
	return helpStyle.Render(content)
}

// renderShortcutGroups lays the central key map out as columns, wrapping onto
// further rows once a row would overflow. The help widget ellipsizes anything
// that does not fit on one row, which silently hides whole groups of bindings.
func (m model) renderShortcutGroups(width int) string {
	// Measure with an unbounded help model so the widget's own truncation
	// cannot mask an overflowing row.
	measure := m.helpModel(0, true)
	groups := m.activeKeyMap().FullHelp()

	rows := make([]string, 0, len(groups))
	row := make([][]key.Binding, 0, len(groups))
	flush := func() {
		if len(row) > 0 {
			rows = append(rows, measure.FullHelpView(row))
			row = row[:0]
		}
	}
	for _, group := range groups {
		candidate := append(append([][]key.Binding{}, row...), group)
		if width > 0 && len(row) > 0 && lipgloss.Width(measure.FullHelpView(candidate)) > width {
			flush()
		}
		row = append(row, group)
	}
	flush()
	return strings.Join(rows, "\n")
}

func (m model) renderHelpFooter() string {
	k := m.activeKeyMap()
	content := k.Help.Help().Key + " / " + k.Escape.Help().Key +
		" close help  " + k.Quit.Help().Key + " quit"
	if m.width > 0 {
		content = truncate(content, m.width)
	}
	return keyStyle.Render(content)
}

func (m model) minimumWidthFor(deviceCount int) int {
	if deviceCount <= 0 {
		return 0
	}
	return deviceCount*(barWidth+4) + 2*(deviceCount-1)
}

func (m model) maxVisibleColumns() int {
	if len(m.devices) == 0 {
		return 0
	}
	if m.width <= 0 {
		return len(m.devices)
	}
	minColumn := barWidth + 4
	if m.width < minColumn {
		return 0
	}
	return min(len(m.devices), (m.width+2)/(minColumn+2))
}

func (m model) visibleRange() (start, end int) {
	total := len(m.devices)
	if total == 0 {
		return 0, 0
	}
	visible := m.maxVisibleColumns()
	if visible <= 0 || visible >= total {
		return 0, total
	}
	start = m.windowStart
	if m.selected < start {
		start = m.selected
	}
	if m.selected >= start+visible {
		start = m.selected - visible + 1
	}
	if start < 0 {
		start = 0
	}
	if start+visible > total {
		start = total - visible
	}
	return start, start + visible
}

func (m model) isWindowed() bool {
	if len(m.devices) <= 1 || m.terminalTooNarrow() {
		return false
	}
	start, end := m.visibleRange()
	return end-start < len(m.devices)
}

func (m model) renderWindowIndicator() string {
	start, end := m.visibleRange()
	total := len(m.devices)
	parts := make([]string, 0, 3)
	if start > 0 {
		parts = append(parts, focusStyle.Render("‹")+mutedStyle.Render(fmt.Sprintf(" %d", start)))
	}
	parts = append(parts, mutedStyle.Render(fmt.Sprintf("Outputs %d–%d of %d", start+1, end, total)))
	if remaining := total - end; remaining > 0 {
		parts = append(parts, mutedStyle.Render(fmt.Sprintf("%d ", remaining))+focusStyle.Render("›"))
	}
	content := strings.Join(parts, mutedStyle.Render("  ·  "))
	if m.width > 0 {
		content = truncate(content, m.width)
	}
	return content
}

func (m model) terminalTooNarrow() bool {
	if m.width <= 0 || len(m.devices) == 0 {
		return false
	}
	visible := m.maxVisibleColumns()
	if visible == 0 {
		return true
	}
	return visible == 1 && len(m.devices) > 1
}

func (m model) minimumHeightFor(barRows int) int {
	if barRows < minBarHeight {
		barRows = minBarHeight
	}
	overhead := 9 + m.footerLineCount()
	if m.hasFocusSummary() {
		overhead++
	}
	if m.isWindowed() {
		overhead++
	}
	return overhead + barRows
}

func (m model) footerLineCount() int {
	count := len(strings.Split(m.renderFooter(), "\n"))
	if count < 1 {
		return 1
	}
	return count
}

func (m model) compactLayout() bool {
	return m.height > 0 && len(m.devices) > 0 && m.height < m.minimumHeightFor(minBarHeight)
}

func (m model) barHeightForLayout() int {
	if m.height <= 0 {
		return barHeight
	}
	overhead := 9 + m.footerLineCount()
	if m.hasFocusSummary() {
		overhead++
	}
	if m.isWindowed() {
		overhead++
	}
	available := m.height - overhead
	if available < minBarHeight {
		return minBarHeight
	}
	return min(maxBarHeight, available)
}

func (m model) hasFocusSummary() bool {
	return len(m.devices) > 0 && !m.terminalTooNarrow()
}

func (m model) renderNarrowTerminal() string {
	if m.width > 0 && m.width < m.minimumWidthFor(1) {
		message := fmt.Sprintf("Resize terminal — mixer needs %d columns", m.minimumWidthFor(1))
		return mutedStyle.Render(truncate(message, m.width))
	}

	device, ok := m.focusedOutput()
	if !ok {
		return mutedStyle.Render("No focused output")
	}
	columnWidth := columnWidth
	if m.width > 0 && m.width < columnWidth {
		columnWidth = m.width
	}
	barRows := m.barHeightForLayout()
	position := fmt.Sprintf("Output %d/%d · ←/→ select", m.selected+1, len(m.devices))
	return strings.Join([]string{
		mutedStyle.Render(truncate(position, m.width)),
		m.renderDeviceColumnsAtHeight([]audio.Device{device}, 0, columnWidth, barRows),
	}, "\n")
}

func (m model) renderCompactTerminal() string {
	device, ok := m.focusedOutput()
	if !ok {
		return mutedStyle.Render("No focused output")
	}
	percent := "n/a"
	if device.Output != nil {
		if value := volumePercent(device.Output.Volume); value >= 0 {
			percent = fmt.Sprintf("%d%%", value)
		}
	}
	position := fmt.Sprintf("Output %d/%d · ←/→", m.selected+1, len(m.devices))
	name := deviceDisplayName(device)
	summary := name + " · " + percent
	if m.width > 0 {
		position = truncate(position, m.width)
		nameWidth := m.width - lipgloss.Width(" · "+percent)
		if nameWidth < 1 {
			summary = truncate(summary, m.width)
		} else {
			summary = truncateDeviceName(name, nameWidth) + " · " + percent
		}
	}
	return strings.Join([]string{
		mutedStyle.Render(position),
		focusStyle.Render(summary),
	}, "\n")
}

func (m model) renderHeader() string {
	if m.width > 0 && m.width < m.minimumWidthFor(1) {
		return titleStyle.Render(truncate(" MACMIX  │  terminal too narrow", m.width))
	}

	device, ok := m.defaultOutput()
	name := "unavailable"
	percent := "n/a"
	mutedState := "mute n/a"
	if ok {
		name = deviceDisplayName(device)
		if device.Output != nil {
			if value := volumePercent(device.Output.Volume); value >= 0 {
				percent = fmt.Sprintf("%d%%", value)
			}
			if device.Output.Muted != nil {
				mutedState = "unmuted"
				if *device.Output.Muted {
					mutedState = "muted"
				}
			}
		}
	}

	label := "DEFAULT:"
	countLabel := fmt.Sprintf("%d OUTPUTS", len(m.devices))
	if len(m.devices) == 1 {
		countLabel = "1 OUTPUT"
	}
	prefix := " MACMIX  │  " + countLabel + "  │  DEFAULT: "
	suffix := "  │  " + percent + "  " + mutedState

	nameStyle := defaultStyle
	if !ok {
		nameStyle = mutedStyle
	}
	stateStyle := mutedStyle
	if mutedState == "unmuted" {
		stateStyle = defaultStyle
	} else if mutedState == "muted" {
		stateStyle = mutedStatusStyle
	}

	if m.width > 0 {
		nameWidth := m.width - lipgloss.Width(prefix) - lipgloss.Width(suffix)
		if nameWidth < 4 || lipgloss.Width(prefix)+nameWidth+lipgloss.Width(suffix) > m.width {
			label = "DEF:"
			prefix = " MACMIX  │  " + countLabel + "  │  DEF: "
			nameWidth = m.width - lipgloss.Width(prefix) - lipgloss.Width(suffix)
		}
		if nameWidth < 4 {
			compact := fmt.Sprintf(" MACMIX │ %s %s", percent, mutedState)
			return titleStyle.Render(truncate(compact, m.width))
		}
		name = truncateDeviceName(name, nameWidth)
	}

	return titleStyle.Render(" MACMIX ") +
		mutedStyle.Render("│") +
		"  " + mutedStyle.Render(countLabel) +
		"  " + mutedStyle.Render("│") +
		"  " + mutedStyle.Render(label) + " " + nameStyle.Render(name) +
		"  " + mutedStyle.Render("│") +
		"  " + defaultStyle.Render(percent) + "  " + stateStyle.Render(mutedState)
}

func (m model) renderDivider() string {
	width := m.width
	if width <= 0 {
		width = lipgloss.Width(m.renderHeader())
	}
	if width < 1 {
		width = 1
	}
	return mutedStyle.Render(strings.Repeat("─", width))
}

func (m model) renderFooter() string {
	k := m.activeKeyMap()
	if m.width <= 0 || (m.width >= 90 && !m.hasContextualFooter()) {
		return m.helpModel(m.width, false).View(k)
	}

	compact := m.width < 30
	items := m.contextualFooterItems(compact)
	return wrapFooterItems(items, m.width)
}

func (m model) hasContextualFooter() bool {
	device, ok := m.focusedOutput()
	return ok && (!hasSoftwareVolume(device) || device.Output.Muted == nil)
}

func (m model) contextualFooterItems(compact bool) []footerItem {
	return footerItems(m.activeKeyMap(), compact)
}

type footerItem struct {
	label       string
	description string
}

func footerItems(k keyMap, compact bool) []footerItem {
	bindings := []key.Binding{
		k.volumeHelp(),
		k.focusHelp(),
		k.Switch,
		k.Mute,
		k.Refresh,
		k.Help,
		k.Quit,
	}
	items := make([]footerItem, 0, len(bindings))
	for _, binding := range bindings {
		if !binding.Enabled() {
			continue
		}
		help := binding.Help()
		label := help.Key
		description := help.Desc
		if compact {
			label = compactKeyLabel(label)
			description = ""
		}
		items = append(items, footerItem{label: label, description: description})
	}
	return items
}

func compactKeyLabel(label string) string {
	if index := strings.IndexByte(label, ' '); index >= 0 {
		return label[:index]
	}
	return label
}

func wrapFooterItems(items []footerItem, width int) string {
	if width <= 0 {
		return ""
	}

	separator := mutedStyle.Render(" • ")
	separatorWidth := lipgloss.Width(separator)
	lines := make([]string, 0, len(items))
	current := ""
	currentWidth := 0
	for _, item := range items {
		text := keyStyle.Render(item.label)
		if item.description != "" {
			text += " " + mutedStyle.Render(item.description)
		}
		textWidth := lipgloss.Width(text)
		if current != "" && currentWidth+separatorWidth+textWidth > width {
			lines = append(lines, current)
			current = ""
			currentWidth = 0
		}
		if current == "" {
			current = text
			currentWidth = textWidth
		} else {
			current += separator + text
			currentWidth += separatorWidth + textWidth
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return strings.Join(lines, "\n")
}

func hasSoftwareVolume(device audio.Device) bool {
	return device.Output != nil && device.Output.Volume != nil
}

func deviceDisplayName(device audio.Device) string {
	if !hasSoftwareVolume(device) {
		return "⊘ " + device.Name
	}
	return device.Name
}

// truncateDeviceName keeps both ends of a name so similar devices stay
// distinguishable. It measures in cells, so a wide-character name cannot
// overflow its column.
func truncateDeviceName(value string, width int) string {
	if width <= 0 {
		return ""
	}
	total := ansi.StringWidth(value)
	if total <= width {
		return value
	}
	if width <= 3 {
		return truncate(value, width)
	}

	remaining := width - 1
	left := (remaining + 1) / 2
	right := remaining - left
	head := ansi.Truncate(value, left, "")
	tail := ansi.TruncateLeft(value, total-right, "")
	return head + "…" + tail
}

func (m model) renderColumns() string {
	start, end := m.visibleRange()
	visible := m.devices[start:end]
	return m.renderDeviceColumnsAtHeight(visible, m.selected-start, m.columnWidthFor(len(visible)), m.barHeightForLayout())
}

func (m model) renderDeviceColumns(devices []audio.Device, selected, width int) string {
	return m.renderDeviceColumnsAtHeight(devices, selected, width, barHeight)
}

func (m model) renderDeviceColumnsAtHeight(devices []audio.Device, selected, width, barRows int) string {
	if barRows < 1 {
		barRows = 1
	}
	rows := make([]string, 0, barRows+6)

	titles := make([]string, 0, len(devices))
	for index, device := range devices {
		name := deviceDisplayName(device)
		titleValue := truncateDeviceName(name, width)
		title := centerForSlider(titleValue, width)
		if index == selected {
			title = focusStyle.Render(title)
		}
		titles = append(titles, title)
	}
	rows = append(rows, joinCells(titles))

	for row := 0; row < barRows; row++ {
		cells := make([]string, 0, len(devices))
		for index, device := range devices {
			busy := m.busyUID != "" && device.UID == m.busyUID
			cells = append(cells, m.renderBarCellAtHeight(device, row, index == selected, busy, width, barRows))
		}
		rows = append(rows, joinCells(cells))
	}

	volumes := make([]string, 0, len(devices))
	roles := make([]string, 0, len(devices))
	states := make([]string, 0, len(devices))
	for index, device := range devices {
		percent := "n/a"
		if device.Output != nil {
			if value := volumePercent(device.Output.Volume); value >= 0 {
				percent = fmt.Sprintf("%d%%", value)
			}
		}
		volume := centerForSlider(percent, width)
		if index == selected {
			volume = focusStyle.Render(volume)
		}
		volumes = append(volumes, volume)
		role, state := renderStatusRowsAtOffset(device, width, sliderOffset(width))
		roles = append(roles, role)
		states = append(states, state)
	}
	rows = append(rows, joinCells(volumes))
	rows = append(rows, joinCells(roles))
	rows = append(rows, joinCells(states))

	return strings.Join(rows, "\n")
}

func (m model) columnWidthFor(deviceCount int) int {
	if deviceCount <= 0 || m.width <= 0 {
		return columnWidth
	}

	available := (m.width - 2*(deviceCount-1)) / deviceCount
	minimum := barWidth + 4
	if available < minimum {
		return minimum
	}
	return min(available, maxColumnWidth)
}

type columnHit struct {
	index   int
	onBar   bool
	barRow  int
	barRows int
}

func percentForBarRow(row, height int) int {
	if height <= 1 {
		return 100
	}
	row = max(0, min(height-1, row))
	return int(math.Round(float64(height-1-row) * 100 / float64(height-1)))
}

func (m model) columnsTopRow() (int, bool) {
	if len(m.devices) == 0 || m.width <= 0 {
		return 0, false
	}
	if m.height > 0 && m.height < 8 {
		return 0, false
	}
	if m.compactLayout() {
		return 0, false
	}

	barRows := m.barHeightForLayout()
	columnsHeight := barRows + 4
	topLines := 2
	bottomLines := 2 + m.footerLineCount()

	if m.terminalTooNarrow() {
		if m.width < m.minimumWidthFor(1) {
			return 0, false
		}
		stageLines := 1 + columnsHeight
		padTop, _ := m.stagePadding(topLines, stageLines, bottomLines)
		return topLines + padTop + 1, true
	}

	headerInStage := 2 // focus summary + blank line
	if m.isWindowed() {
		headerInStage++
	}
	stageLines := headerInStage + columnsHeight
	padTop, _ := m.stagePadding(topLines, stageLines, bottomLines)
	return topLines + padTop + headerInStage, true
}

func (m model) barVerticalBounds() (barTop, barRows int, ok bool) {
	columnsTop, ok := m.columnsTopRow()
	if !ok {
		return 0, 0, false
	}
	return columnsTop + 1, m.barHeightForLayout(), true
}

// hitTestColumn maps a terminal cell to a mixer column and, if inside the
// column's bar body, the bar row under the pointer.
func (m model) hitTestColumn(x, y int) (columnHit, bool) {
	columnsTop, ok := m.columnsTopRow()
	if !ok {
		return columnHit{}, false
	}

	barRows := m.barHeightForLayout()
	columnsHeight := barRows + 4
	if y < columnsTop || y >= columnsTop+columnsHeight {
		return columnHit{}, false
	}

	barTop := columnsTop + 1
	onBar := y >= barTop && y < barTop+barRows
	barRow := y - barTop

	if m.terminalTooNarrow() {
		colW := min(columnWidth, m.width)
		left := max(0, (m.width-colW)/2)
		if x < left || x >= left+colW {
			return columnHit{}, false
		}
		return columnHit{index: m.selected, onBar: onBar, barRow: barRow, barRows: barRows}, true
	}

	start, end := m.visibleRange()
	count := end - start
	if count == 0 {
		return columnHit{}, false
	}
	width := m.columnWidthFor(count)
	block := count*width + 2*(count-1)
	left := max(0, (m.width-block)/2)

	offset := x - left
	if offset < 0 {
		return columnHit{}, false
	}
	visibleIndex := offset / (width + 2)
	if visibleIndex >= count || offset%(width+2) >= width {
		return columnHit{}, false
	}
	return columnHit{
		index:   start + visibleIndex,
		onBar:   onBar,
		barRow:  barRow,
		barRows: barRows,
	}, true
}

// columnAtPoint maps a terminal cell to a mixer column.
func (m model) columnAtPoint(x, y int) (int, bool) {
	hit, ok := m.hitTestColumn(x, y)
	if !ok {
		return 0, false
	}
	return hit.index, true
}

func joinCells(cells []string) string {
	return strings.Join(cells, "  ")
}

func sliderOffset(width int) int {
	if !hasScaleGutter(width) {
		return 0
	}
	return scaleGutterWidth / 2
}

func centerForSlider(value string, width int) string {
	return centerWithOffset(value, width, sliderOffset(width))
}

func center(value string, width int) string {
	return centerWithOffset(value, width, 0)
}

func centerWithOffset(value string, width, offset int) string {
	value = truncate(value, width)
	padding := width - lipgloss.Width(value)
	left := min(padding, padding/2+offset)
	return strings.Repeat(" ", left) + value + strings.Repeat(" ", padding-left)
}

// truncate cuts to a cell width. It measures and slices in the same units, so
// it stays correct for wide characters and never cuts an escape sequence in
// half — both of which a rune-based slice gets wrong.
func truncate(value string, width int) string {
	if width <= 0 {
		return ""
	}
	if ansi.StringWidth(value) <= width {
		return value
	}
	return ansi.Truncate(value, width, "…")
}
