package tui

import (
	"errors"
	imagecolor "image/color"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestMuteStylesUsePurpleInsteadOfWarningRed(t *testing.T) {
	for name, style := range map[string]lipgloss.Style{
		"muted bar":    barMutedFilledStyle,
		"muted status": mutedStatusStyle,
	} {
		color, ok := style.GetForeground().(adaptiveColor)
		if !ok {
			t.Fatalf("%s foreground has type %T, want adaptiveColor", name, style.GetForeground())
		}
		if color.Dark == nil || color.Light == nil {
			t.Errorf("%s colors = %#v, want light and dark purple values", name, color)
		}
	}
}

func TestBackgroundColorMessageUpdatesAdaptiveStyles(t *testing.T) {
	wasDark := hasDarkBackground
	defer func() { hasDarkBackground = wasDark }()

	light, _ := update(t, newModel(nil), tea.BackgroundColorMsg{Color: imagecolor.RGBA{R: 255, G: 255, B: 255, A: 255}})
	if hasDarkBackground {
		t.Fatal("light background message left adaptive palette in dark mode")
	}
	if got := foregroundOf(t, titleStyle); got != "38;2;15;118;110" {
		t.Fatalf("title on a light background renders %s, want the light teal", got)
	}
	if light.helpView.Styles.ShortKey.GetForeground() == nil {
		t.Fatal("light background message removed help key styling")
	}

	_, _ = update(t, light, tea.BackgroundColorMsg{Color: imagecolor.RGBA{A: 255}})
	if !hasDarkBackground {
		t.Fatal("dark background message left adaptive palette in light mode")
	}
	if got := foregroundOf(t, titleStyle); got != "38;2;139;213;208" {
		t.Fatalf("title on a dark background renders %s, want the dark teal", got)
	}
}

func TestStatusRowsSeparateRoleAndMute(t *testing.T) {
	device := named("", asDefault(), vol(0.5), withMute(true))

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

func TestUnknownMuteStateIsExplicit(t *testing.T) {
	_, state := renderStatusRows(named("", vol(0.5)), columnWidth)

	if !strings.Contains(state, "MUTE N/A") {
		t.Fatalf("state row = %q, want explicit MUTE N/A state", state)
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
	for _, test := range []struct {
		name string
		m    model
		want string
	}{
		{name: "error", m: model{err: errors.New("audio device unavailable")}, want: "× Error:"},
		{name: "warning", m: model{notice: "Volume unavailable", level: statusWarning}, want: "! Volume unavailable"},
		{name: "success", m: model{notice: "Default output: Studio Headphones", level: statusNotice}, want: "✓ Default output:"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := ansi.Strip(test.m.renderStatusLine()); !strings.HasPrefix(got, test.want) {
				t.Fatalf("%s status = %q, want a %s marker plus text", test.name, got, test.name)
			}
		})
	}
}
