package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func changeTestSetting(m tea.Model, theme bool) (tea.Model, tea.Cmd) {
	m, _ = m.Update(textKey(","))
	if theme {
		m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m, closeCmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	return m, playerCommands(cmd, closeCmd)
}

func TestSettingsKeepsSelectedOptionVisibleInBothLayouts(t *testing.T) {
	p := preferences{Language: "es", Theme: "standard"}
	panel := openSettings(p)
	panel.update(tea.KeyPressMsg{Code: tea.KeyDown}, p)
	panel.update(tea.KeyPressMsg{Code: tea.KeyRight}, p)
	panel.update(tea.KeyPressMsg{Code: tea.KeyUp}, p)
	for _, size := range [][2]int{{26, 6}, {45, 9}, {60, 22}, {120, 30}} {
		view := ansi.Strip(panel.view(p, size[0], size[1]))
		rows := strings.Split(view, "\n")
		if len(rows) != size[1] || !strings.Contains(view, "Claro") || !strings.Contains(view, "<Esc>") {
			t.Fatalf("settings lost its options or close key at %v:\n%s", size, view)
		}
		for _, row := range rows {
			if width := lipgloss.Width(row); width != size[0] {
				t.Fatalf("settings row is %d columns at %v: %q", width, size, row)
			}
		}
	}
	next, apply := panel.update(tea.KeyPressMsg{Code: tea.KeyEnter}, p)
	if !apply || next.Theme != "light" || next.Language != p.Language {
		t.Fatalf("expected to apply the selected light theme: %+v, %t", next, apply)
	}
}

func TestSettingsEnterAndEscapeFollowTheFocusedPanel(t *testing.T) {
	p := preferences{Language: "es", Theme: "standard"}
	panel := openSettings(p)
	update := func(code rune) (preferences, bool) {
		return panel.update(tea.KeyPressMsg{Code: code}, p)
	}
	update(tea.KeyDown)
	if !panel.theme || panel.inOptions {
		t.Fatal("down in the menu should select Theme without entering it")
	}
	if _, apply := update(tea.KeyEnter); apply || !panel.inOptions {
		t.Fatal("enter in the menu should focus the options without saving")
	}
	update(tea.KeyDown)
	next, apply := update(tea.KeySpace)
	if !apply || next.Theme != "dark" || next.Language != "es" {
		t.Fatalf("space in the options should apply the selected theme: %+v", next)
	}
	update(tea.KeyLeft)
	if !panel.open || panel.inOptions || !panel.theme {
		t.Fatal("left in the options should return to the selected category")
	}
	update(tea.KeyRight)
	update(tea.KeyEsc)
	if !panel.open || panel.inOptions {
		t.Fatal("the first escape should return to the menu")
	}
	update(tea.KeyEsc)
	if panel.open {
		t.Fatal("escape in the menu should close settings")
	}
}
