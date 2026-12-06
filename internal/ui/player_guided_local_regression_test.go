package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func localRegressionColor(t *testing.T, profile termenv.Profile) {
	t.Helper()
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(profile)
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
}

func localRegressionRow(t *testing.T, m *playerModel, needle string) string {
	t.Helper()
	for _, row := range strings.Split(m.View(), "\n") {
		if strings.Contains(ansi.Strip(row), needle) {
			return row
		}
	}
	t.Fatalf("missing %q in frame", needle)
	return ""
}

func TestLocalStatusUsesThemeAcrossWideRow(t *testing.T) {
	localRegressionColor(t, termenv.TrueColor)
	m := guidedSplitModel(t, 108, 23, "en", false, "")
	for _, theme := range []string{"standard", "light", "dark"} {
		t.Run(theme, func(t *testing.T) {
			m.preferences.Theme = theme
			row := localRegressionRow(t, m, "● Playing")
			if strings.Contains(row, "\x1b[0m"+strings.Repeat(" ", 10)) {
				t.Fatalf("status row contains unpainted spaces: %q", row)
			}
		})
	}
}

func TestLocalWideSearchRetainsVisibleCursor(t *testing.T) {
	for _, w := range []int{96, 108} {
		t.Run(fmt.Sprint(w), func(t *testing.T) {
			m := guidedSplitModel(t, w, 23, "en", false, "")
			m.Update(playerViewKey("/"))
			query := strings.Repeat("q", 82)
			m.Update(playerViewKey(query))
			row := ansi.Strip(localRegressionRow(t, m, "Search: "))
			if m.quit || m.query != query || !strings.HasSuffix(strings.TrimRight(row, "│ "), "_") {
				t.Fatalf("focused query lost its cursor (or input): %q", row)
			}
		})
	}
}

func TestLocalSimpleQueueRetainsTwoRowsAtFrameBoundary(t *testing.T) {
	m := guidedSplitModel(t, 95, 22, "en", false, "")
	for _, w := range []int{95, 96, 97, 108, 95} {
		t.Run(fmt.Sprint(w), func(t *testing.T) {
			m.Update(tea.WindowSizeMsg{Width: w, Height: 22})
			localRegressionRow(t, m, "Huelga de Dolores")
			localRegressionRow(t, m, "Mañana en el puerto")
		})
	}
}

func TestLocalPlayingQueueRowShowsFocusWithoutColor(t *testing.T) {
	localRegressionColor(t, termenv.Ascii)
	m := guidedSplitModel(t, 64, 22, "en", false, "")
	m.state.Queue[0].URI = m.state.Track.URI
	focused := localRegressionRow(t, m, "Huelga de Dolores")
	m.Update(playerViewKey("l"))
	unfocused := localRegressionRow(t, m, "Huelga de Dolores")
	if focused == unfocused || !strings.Contains(focused, "▶") || !strings.Contains(unfocused, "▶") {
		t.Fatalf("cannot distinguish queue focus on playing track: focused=%q unfocused=%q", focused, unfocused)
	}
}
