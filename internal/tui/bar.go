package tui

import (
	"math"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/olujicz/macmix/internal/audio"
)

// verticalBarFill reports how full each bar row is, from 0 to barFillLevels.
func verticalBarFill(percent, height int) []int {
	if height < 1 {
		return nil
	}
	units := 0
	if percent > 0 {
		units = int(math.Round(float64(percent) * float64(height) * barFillLevels / 100))
	}
	if units > height*barFillLevels {
		units = height * barFillLevels
	}

	rows := make([]int, height)
	for index := range rows {
		fromBottom := height - 1 - index
		switch {
		case fromBottom < units/barFillLevels:
			rows[index] = barFillLevels
		case fromBottom == units/barFillLevels:
			rows[index] = units % barFillLevels
		}
	}
	return rows
}

func verticalBar(percent, height int) []bool {
	fills := verticalBarFill(percent, height)
	rows := make([]bool, len(fills))
	for index, fill := range fills {
		rows[index] = fill > 0
	}
	return rows
}

// barPartialGlyphs are the partial-height blocks for fills 1 to
// barFillLevels-1. They fill a cell from its bottom edge upwards.
const barPartialGlyphs = "▁▂▃▄▅▆▇"

// barGlyph returns the glyph for a row at the given fill. A partial glyph
// covers only part of its cell, so it must always be drawn over barTrackColor.
func barGlyph(fill int, muted bool) string {
	if fill >= barFillLevels {
		if muted {
			return "▒"
		}
		return "█"
	}
	return string([]rune(barPartialGlyphs)[fill-1])
}

func volumeBand(percent, row, height int) string {
	if height <= 0 || row < 0 || row >= height {
		return "green"
	}
	if percent < amberVolume {
		return "green"
	}
	filled := int(math.Round(float64(percent) * float64(height) / 100))
	if filled > height {
		filled = height
	}
	topFilled := height - filled
	level := (height - row) * 100 / height
	if row == topFilled {
		level = percent
	}
	switch {
	case level >= redVolume:
		return "red"
	case level >= amberVolume:
		return "amber"
	default:
		return "green"
	}
}

func volumeBarStyle(percent, row, height int) lipgloss.Style {
	switch volumeBand(percent, row, height) {
	case "red":
		return barRedStyle
	case "amber":
		return barAmberStyle
	default:
		return barFilledStyle
	}
}

func scaleMarker(row, height int) string {
	switch row {
	case 0:
		return "100"
	case height - 1:
		return "  0"
	case (height - 1) / 2:
		return " 50"
	default:
		return "   "
	}
}

// hasScaleGutter reports whether a column has room for the scale markers
// alongside its bar.
func hasScaleGutter(width int) bool {
	return width >= barWidth+2+scaleGutterWidth
}

func (m model) renderBarCell(device audio.Device, row int, focused, busy bool, width int) string {
	return m.renderBarCellAtHeight(device, row, focused, busy, width, barHeight)
}

func (m model) renderBarCellAtHeight(device audio.Device, row int, focused, busy bool, width, height int) string {
	percent := -1
	if device.Output != nil {
		percent = volumePercent(device.Output.Volume)
	}
	fill := verticalBarFill(percent, height)[row]
	muted := device.Output != nil && device.Output.Muted != nil && *device.Output.Muted
	bar := barFixedStyle.Render(strings.Repeat("·", barWidth))
	if percent >= 0 {
		trackColor, style := barTrackColor, barTrackStyle
		if muted {
			trackColor, style = barMutedTrackColor, barMutedTrackStyle
		}
		glyph := " "
		if m.plainColor {
			// Without colour the track background is stripped, so draw it.
			glyph = barPlainTrackGlyph
		}
		if fill > 0 {
			fillStyle := volumeBarStyle(percent, row, height)
			if muted {
				fillStyle = barMutedFilledStyle
				if fill < barFillLevels {
					fillStyle = barMutedPartialStyle
				}
			}
			// The track colour also backs the fill, so a partial block blends
			// into the empty track directly above it.
			style = fillStyle.Background(trackColor)
			glyph = barGlyph(fill, muted)
		}
		bar = style.Render(strings.Repeat(glyph, barWidth))
	}

	left, right := barFrame(row, height, m.plainColor && (focused || busy))
	frameStyle := barFrameStyle
	if busy {
		frameStyle = busyFrameStyle
	} else if focused {
		frameStyle = focusFrameStyle
	}
	contents := frameStyle.Render(left) + bar + frameStyle.Render(right)
	if hasScaleGutter(width) {
		marker := "   "
		if focused && percent >= 0 {
			marker = mutedStyle.Render(scaleMarker(row, height))
		}
		contents = marker + " " + contents
	}
	cell := center(contents, width)
	return cell
}

// barPlainTrackGlyph draws the empty track when the terminal has no colour.
// It must differ from the "·" of a fixed-level output.
const barPlainTrackGlyph = "░"

// barFrame returns the frame edges for a bar row. Heavy edges mark focus
// without colour, so the focused column still stands out under NO_COLOR.
func barFrame(row, height int, heavy bool) (left, right string) {
	top, side, bottom := [2]string{"┌", "┐"}, [2]string{"│", "│"}, [2]string{"└", "┘"}
	if heavy {
		top, side, bottom = [2]string{"┏", "┓"}, [2]string{"┃", "┃"}, [2]string{"┗", "┛"}
	}
	switch row {
	case 0:
		return top[0], top[1]
	case height - 1:
		return bottom[0], bottom[1]
	}
	return side[0], side[1]
}
