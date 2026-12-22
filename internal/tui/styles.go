package tui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/olujicz/macmix/internal/audio"
)

// hasDarkBackground picks the palette. It starts dark and follows the
// terminal's answer to the background query the mixer sends from Init. Lip
// Gloss's compat package offers the same thing but queries the terminal as
// soon as it is imported, which would leak escape sequences into the one-shot
// commands' output.
var hasDarkBackground = true

// adaptiveColor resolves to its light or dark variant when it is rendered.
type adaptiveColor struct {
	Light, Dark color.Color
}

func (c adaptiveColor) RGBA() (r, g, b, a uint32) {
	if hasDarkBackground {
		return c.Dark.RGBA()
	}
	return c.Light.RGBA()
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(adaptiveColor{Light: lipgloss.Color("#0F766E"), Dark: lipgloss.Color("#8BD5D0")})

	mutedStyle = lipgloss.NewStyle().
			Foreground(adaptiveColor{Light: lipgloss.Color("#64748B"), Dark: lipgloss.Color("#94A3B8")})

	defaultStyle = lipgloss.NewStyle().
			Foreground(adaptiveColor{Light: lipgloss.Color("#15803D"), Dark: lipgloss.Color("#4ADE80")})

	focusStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(adaptiveColor{Light: lipgloss.Color("#0369A1"), Dark: lipgloss.Color("#67E8F9")})

	focusFrameStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(adaptiveColor{Light: lipgloss.Color("#0369A1"), Dark: lipgloss.Color("#67E8F9")})

	keyStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(adaptiveColor{Light: lipgloss.Color("#0369A1"), Dark: lipgloss.Color("#67E8F9")})

	barFilledStyle = lipgloss.NewStyle().
			Foreground(adaptiveColor{Light: lipgloss.Color("#15803D"), Dark: lipgloss.Color("#4ADE80")})

	barAmberStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(adaptiveColor{Light: lipgloss.Color("#B45309"), Dark: lipgloss.Color("#FBBF24")})

	barRedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(adaptiveColor{Light: lipgloss.Color("#B91C1C"), Dark: lipgloss.Color("#F87171")})

	barMutedFilledStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(adaptiveColor{Light: lipgloss.Color("#7C3AED"), Dark: lipgloss.Color("#C084FC")})

	// barTrackColor backs every cell of a live bar. A partial row is drawn as a
	// partial-height block over this colour, so the unfilled part of that cell
	// matches the empty track above it instead of letting the terminal
	// background show through a hole.
	barTrackColor = adaptiveColor{Light: lipgloss.Color("#E2E8F0"), Dark: lipgloss.Color("#1E293B")}

	// barMutedPartialColor is what barMutedFilledStyle's "▒" resolves to once
	// it is blended 50/50 with barMutedTrackColor behind it. A partial block
	// is solid, so drawing it in the undiluted fill colour would make the
	// topmost row read brighter than the patterned rows below it.
	barMutedPartialStyle = lipgloss.NewStyle().
				Foreground(adaptiveColor{Light: lipgloss.Color("#B491F5"), Dark: lipgloss.Color("#774AB0")})

	// barMutedTrackColor keeps the muted tint on the unfilled part of a bar.
	barMutedTrackColor = adaptiveColor{Light: lipgloss.Color("#EDE9FE"), Dark: lipgloss.Color("#2E1065")}

	barTrackStyle = lipgloss.NewStyle().Background(barTrackColor)

	barMutedTrackStyle = lipgloss.NewStyle().Background(barMutedTrackColor)

	barFixedStyle = lipgloss.NewStyle().
			Foreground(adaptiveColor{Light: lipgloss.Color("#475569"), Dark: lipgloss.Color("#94A3B8")})

	focusSummaryStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(adaptiveColor{Light: lipgloss.Color("#0E7490"), Dark: lipgloss.Color("#67E8F9")})

	barFrameStyle = lipgloss.NewStyle().
			Foreground(adaptiveColor{Light: lipgloss.Color("#64748B"), Dark: lipgloss.Color("#64748B")})

	mutedStatusStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(adaptiveColor{Light: lipgloss.Color("#7C3AED"), Dark: lipgloss.Color("#C084FC")})

	busyFrameStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(adaptiveColor{Light: lipgloss.Color("#B45309"), Dark: lipgloss.Color("#FBBF24")})

	errorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(adaptiveColor{Light: lipgloss.Color("#B91C1C"), Dark: lipgloss.Color("#F87171")})

	noticeStyle = lipgloss.NewStyle().
			Foreground(adaptiveColor{Light: lipgloss.Color("#B45309"), Dark: lipgloss.Color("#FBBF24")})

	helpStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(adaptiveColor{Light: lipgloss.Color("#0369A1"), Dark: lipgloss.Color("#67E8F9")}).
			Padding(1, 2)
)

func renderActionStatus(err error) string {
	if err == nil {
		return ""
	}
	return errorStyle.Render("Error: " + err.Error())
}

type statusToken struct {
	label string
	style lipgloss.Style
}

func renderStatusTokensAtOffset(tokens []statusToken, width, offset int) string {
	if width <= 0 {
		return ""
	}
	labels := make([]string, 0, len(tokens))
	for _, token := range tokens {
		labels = append(labels, token.label)
	}
	labelText := strings.Join(labels, " ")
	if lipgloss.Width(labelText) > width {
		for index := range tokens {
			switch tokens[index].label {
			case "DEFAULT":
				tokens[index].label = "DEF"
			case "FIXED":
				tokens[index].label = "FIX"
			case "MUTED":
				tokens[index].label = "MUTE"
			}
		}
		labels = labels[:0]
		for _, token := range tokens {
			labels = append(labels, token.label)
		}
		labelText = strings.Join(labels, " ")
	}
	if lipgloss.Width(labelText) > width {
		return centerWithOffset(truncate(labelText, width), width, offset)
	}

	parts := make([]string, 0, len(tokens))
	for _, token := range tokens {
		parts = append(parts, token.style.Render(token.label))
	}
	return centerWithOffset(strings.Join(parts, " "), width, offset)
}

func renderStatusRows(device audio.Device, width int) (role, state string) {
	return renderStatusRowsAtOffset(device, width, 0)
}

func renderStatusRowsAtOffset(device audio.Device, width, offset int) (role, state string) {
	roleTokens := make([]statusToken, 0, 2)
	if device.IsDefaultOutput {
		roleTokens = append(roleTokens, statusToken{label: "DEFAULT", style: defaultStyle})
	}
	if device.Output == nil || device.Output.Volume == nil {
		roleTokens = append(roleTokens, statusToken{label: "FIXED", style: barFixedStyle})
	}

	stateTokens := make([]statusToken, 0, 1)
	if device.Output == nil || device.Output.Muted == nil {
		stateTokens = append(stateTokens, statusToken{label: "MUTE N/A", style: barFixedStyle})
	} else if *device.Output.Muted {
		stateTokens = append(stateTokens, statusToken{label: "MUTED", style: mutedStatusStyle})
	}

	return renderStatusTokensAtOffset(roleTokens, width, offset), renderStatusTokensAtOffset(stateTokens, width, offset)
}
