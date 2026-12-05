package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// startupView mantiene la marca centrada sin revelar las etapas automáticas.
func (m *setupModel) startupView() string {
	const icon = "▂▅█▅▂"
	const logo = "█▀▀█ █  █ █    █▀▀▀ █▀▀█\n█  █ █  █ █    █    █  █\n█▀▀▀ █  █ █    ▀▀▀█ █  █\n█    ▀▄▄▀ █▄▄▄ ▄▄▄█ █▄▄█"
	rows := []string{icon, "", "PULSO"}
	if m.width >= lipgloss.Width(logo) && m.height >= 6 {
		rows = append([]string{icon, ""}, strings.Split(logo, "\n")...)
	} else if m.height < len(rows) {
		rows = []string{"PULSO"}
	}
	accent := lipgloss.NewStyle().Foreground(m.preferences.Palette().Accent)
	view := make([]string, m.height)
	top := (m.height - len(rows)) / 2
	for i, row := range rows {
		row = playerFit(row, m.width)
		left := (m.width - lipgloss.Width(row)) / 2
		view[top+i] = strings.Repeat(" ", left) + accent.Render(row)
	}
	return strings.Join(view, "\n")
}
