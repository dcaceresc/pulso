package ui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
)

const settingsKey = ","

type settingsPanel struct {
	open      bool
	theme     bool
	inOptions bool
	cursor    int
	failed    bool
}

func (s settingsPanel) options(p preferences) (values, labels []string, current int) {
	if s.theme {
		values = []string{"standard", "dark", "light"}
		labels = []string{p.Text("Standard", "Estándar"), p.Text("Dark", "Oscuro"), p.Text("Light", "Claro")}
		return values, labels, max(0, slices.Index(values, p.Theme))
	}
	values = []string{"es", "en"}
	labels = []string{"Español", "English"}
	return values, labels, max(0, slices.Index(values, p.Language))
}

func openSettings(p preferences) settingsPanel {
	panel := settingsPanel{open: true}
	_, _, panel.cursor = panel.options(p)
	return panel
}

// update separa el foco del menú del foco de la lista de opciones.
func (s *settingsPanel) update(key tea.KeyPressMsg, p preferences) (preferences, bool) {
	if !s.inOptions {
		switch key.Keystroke() {
		case "esc":
			s.open = false
		case "up", "k", "down", "j":
			s.theme = !s.theme
			_, _, s.cursor = s.options(p)
		case "enter", "right", "l":
			s.inOptions = true
		}
		return p, false
	}

	values, _, _ := s.options(p)
	switch key.Keystroke() {
	case "esc", "left", "h":
		s.inOptions = false
		_, _, s.cursor = s.options(p)
	case "up", "k":
		s.cursor = (s.cursor + len(values) - 1) % len(values)
	case "down", "j":
		s.cursor = (s.cursor + 1) % len(values)
	case "enter", "space", "right", "l":
		next := p
		if s.theme {
			next.Theme = values[s.cursor]
		} else {
			next.Language = values[s.cursor]
		}
		return next, next != p || s.failed
	}
	return p, false
}

func settingsHint(p preferences) string {
	return p.Text("Settings: ", "Configuración: ") + settingsKey
}

func (s settingsPanel) view(p preferences, width, height int) string {
	styles := guidedPlayerStyles(playerStyles{}, p.Theme)
	palette := styles.guided
	title := p.Text("Settings", "Configuración")
	menuTitle := p.Text("Preferences", "Preferencias")
	categories := []string{p.Text("Language", "Idioma"), p.Text("Theme", "Tema")}
	selectedCategory := 0
	if s.theme {
		selectedCategory = 1
	}
	category := categories[selectedCategory]
	menu := make([]playerRow, 0, len(categories))
	for i, label := range categories {
		mark, style := " ", palette.surface
		if i == selectedCategory {
			mark, style = "›", styles.accent
			if !s.inOptions {
				style = palette.selected
			}
		}
		menu = append(menu, playerRow{text: mark + " " + label, style: style})
	}
	rows := []string{styles.banner.Render(playerSpread("Pulso", title, width))}
	if height == 1 {
		return rows[0]
	}
	actions := []string{
		p.Text("Back: <Esc>", "Volver: <Esc>"),
		p.Text("Open: <Enter>/<→>", "Abrir: <Enter>/<→>"),
		p.Text("Move: <↑↓>", "Mover: <↑↓>"),
	}
	if s.inOptions {
		actions[0] = p.Text("Menu: <Esc>/<←>", "Menú: <Esc>/<←>")
		actions[1] = p.Text("Apply: <Enter>/<Space>", "Aplicar: <Enter>/<Espacio>")
	}
	hints := installGroups(actions, " | ", width)
	hints = hints[:min(len(hints), max(1, height-6))]
	room := height - len(rows) - len(hints)
	_, labels, current := s.options(p)
	content := make([]playerRow, 0, len(labels))
	for i, label := range labels {
		mark, style := "○", palette.surface
		if i == current {
			mark, style = "●", styles.accent
		}
		if s.inOptions && i == s.cursor {
			style = palette.selected
		}
		content = append(content, playerRow{text: mark + " " + label, style: style})
	}
	if s.failed && room >= 4 {
		rows = append(rows, guidedPlayerCell(playerRow{text: p.Text("Could not save preferences.", "No se pudieron guardar las preferencias."), style: styles.failure}, width, styles))
		room--
	}
	activeTitle, activeRows, activeCursor := menuTitle, menu, selectedCategory
	menuEdge, optionsEdge := styles.accent, palette.rule
	if s.inOptions {
		activeTitle, activeRows, activeCursor = category, content, s.cursor
		menuEdge, optionsEdge = palette.rule, styles.accent
	}
	switch {
	case width >= 55 && room >= 5:
		const menuWidth = 21
		left := renderPanelBox(menuWidth, room, menuTitle, menuEdge, styles, menu)
		right := renderPanelBox(width-menuWidth-1, room, category, optionsEdge, styles, content)
		for i := range left {
			rows = append(rows, left[i]+palette.surface.Render(" ")+right[i])
		}
	case width >= 25 && room >= 4:
		start := max(0, activeCursor-room+3)
		rows = append(rows, renderPanelBox(width, room, activeTitle, styles.accent, styles, activeRows[start:])...)
	default:
		if room >= 2 {
			rows = append(rows, guidedPlayerCell(playerRow{text: activeTitle, style: styles.accent}, width, styles))
			room--
		}
		start := max(0, activeCursor-room+1)
		for i := start; i < min(len(activeRows), start+room); i++ {
			rows = append(rows, guidedPlayerCell(activeRows[i], width, styles))
		}
	}
	for len(rows)+len(hints) < height {
		rows = append(rows, guidedPlayerCell(playerRow{}, width, styles))
	}
	for _, hint := range hints {
		rows = append(rows, guidedPlayerCell(playerRow{text: hint, style: styles.muted}, width, styles))
	}
	return strings.Join(rows, "\n")
}
