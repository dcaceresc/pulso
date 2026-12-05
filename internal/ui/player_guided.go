package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type guidedPlayerPalette struct {
	surface, dim, rule, selected, success, warning lipgloss.Style
}

// guidedPlayerStyles aplica la paleta guiada compartida en los tres temas
// (S2): la superficie, las reglas y los estados salen de guidedThemeColors,
// igual que en el asistente, en vez de caer a la paleta de preferencias.
func guidedPlayerStyles(styles playerStyles, theme string) playerStyles {
	c := guidedThemeColors(theme)
	color := func(hex string) lipgloss.Color { return lipgloss.Color(hex) }
	p := guidedPlayerPalette{}
	p.surface = lipgloss.NewStyle().Foreground(color(c.text)).Background(color(c.bg))
	p.dim = p.surface.Foreground(color(c.dim))
	p.rule = p.surface.Foreground(color(c.line))
	p.success = p.surface.Foreground(color(c.ok))
	p.warning = p.surface.Foreground(color(c.warn))
	p.selected = p.surface.Foreground(color(c.ink)).Background(color(c.binding))
	styles.accent = p.surface.Bold(true).Foreground(color(c.accent))
	styles.label = styles.accent
	styles.muted = p.surface.Foreground(color(c.muted))
	styles.failure = p.surface.Foreground(color(c.bad))
	// El banner empareja la tinta con el acento, igual que la barra del
	// asistente, para que ambas escenas compartan cabecera y selección.
	styles.banner = p.selected.Bold(true).Background(color(c.accent))
	styles.guided = &p
	return styles
}

func guidedPlayerCell(row playerRow, width int, styles playerStyles) string {
	// Las filas compuestas ya pintan sus segmentos; el relleno sigue teniendo
	// el fondo de la escena, sin tapar el inverso ni los colores de la carátula.
	if row.painted {
		return playerFit(row.text, width) + styles.guided.surface.Render(strings.Repeat(" ", max(0, width-lipgloss.Width(row.text))))
	}
	return playerRenderRow(playerRow{text: row.text, style: row.style.Inherit(styles.guided.surface)}, width)
}

func (m *playerModel) guidedPlayerView(styles playerStyles) string {
	styles = guidedPlayerStyles(styles, m.preferences.Theme)
	w, h := m.width, m.height
	catalog := m.library.source != nil
	context := m.text("player", "reproductor")
	if catalog {
		context += m.text(" · catalog", " · catálogo")
	}
	rows := []string{styles.banner.Render(playerSpread("Pulso", context, w))}
	rule := styles.guided.rule.Render(strings.Repeat("─", w))
	appendRows := func(content []playerRow) {
		for _, row := range content {
			rows = append(rows, guidedPlayerCell(row, w, styles))
		}
	}
	play := m.guidedPlayback(styles, catalog)
	notice := playerSentenceRows(m.statusRows(), w)
	// El aviso real conserva sus filas antes de la leyenda; el cuerpo cede primero.
	if len(notice) > 3 {
		notice = notice[:3]
	}
	limit := h - 2 - len(notice)
	var boxTop int
	if catalog {
		appendRows([]playerRow{m.guidedCatalogStatus(styles), m.guidedSearch(styles)})
		rows = append(rows, rule)
		var summary, overflow []playerRow
		if m.guidedNarrow() {
			summary = m.guidedQueueSummary(styles)
		} else {
			overflow = m.guidedOverflow(styles)
			// Una frase excepcionalmente larga no puede sacar del cuadro
			// ni la carátula ni las filas imprescindibles de navegación.
			if maxOverflow := limit - len(rows) - len(play) - playerMinBodyRoom; len(overflow) > maxOverflow {
				overflow = overflow[:maxOverflow]
				last := &overflow[len(overflow)-1]
				last.text = playerFit(last.text, w-1) + "…"
			}
		}
		room := limit - len(rows) - len(play) - len(summary) - len(overflow)
		if m.guidedNarrow() {
			body := m.guidedStackedRows(styles, room)
			for i := 0; i < room; i++ {
				appendRows([]playerRow{playerRowAt(body, i)})
			}
		} else {
			appendRows(m.guidedSplitRows(styles, room))
		}
		appendRows(overflow)
		boxTop = len(rows)
		rows = append(rows, play...)
		appendRows(summary)
	} else {
		// En modo local la pista va primero. No se pinta la biblioteca ni una
		// segunda cola, aunque el mismo modelo siga atendiendo sus teclas.
		appendRows([]playerRow{{}})
		boxTop = len(rows)
		rows = append(rows, play...)
		options := m.guidedLocalOptions(styles)
		appendRows(m.guidedLocalQueue(styles, max(1, limit-len(rows)-len(options)-1)))
		for len(rows)+len(options) < limit {
			appendRows([]playerRow{{}})
		}
		appendRows(options)
	}
	appendRows(notice)
	for len(rows) < h-2 {
		appendRows([]playerRow{{}})
	}
	rows = append(rows, rule, m.guidedLegend(styles, catalog))
	rows[h-1] = m.coverSixelFrame(rows, boxTop)
	return strings.Join(rows, "\n")
}

func (m *playerModel) guidedCatalogStatus(styles playerStyles) playerRow {
	status, tone := m.guidedPlaybackStatus(styles)
	if m.playerBoxCondition() == playerBoxLive {
		status, tone = m.text("Playback connected", "Reproducción conectada"), styles.guided.success
		if device := playerText(m.state.Device); device != "" {
			status += " · " + device
		}
	}
	label := m.text("catalog active", "catálogo activo")
	left := playerEllipsis("● "+status, m.width-lipgloss.Width(label)-2)
	return playerRow{text: tone.Render(left) + styles.muted.Render(playerPad("", m.width-lipgloss.Width(left)-lipgloss.Width(label))+label), painted: true}
}

func (m *playerModel) guidedSearch(styles playerStyles) playerRow {
	key := styles.muted.Render("/ ")
	return playerRow{text: key + m.searchRow(m.width-2, styles), painted: true}
}

func (m *playerModel) guidedLegend(styles playerStyles, catalog bool) string {
	w := m.width
	left := m.text("Space Play · ← → 10 s", "Espacio Reproducir · ← → 10 s")
	if m.playerBoxCondition() != playerBoxLive {
		left = ""
	} else if playerPlaying(m.state.Status) {
		left = m.text("Space Pause · ← → 10 s", "Espacio Pausa · ← → 10 s")
	}
	right := m.text("? help · q quit", "? ayuda · q salir")
	switch {
	case m.focus == playerFocusSearch:
		left = m.text("Esc back", "Esc volver")
		if catalog {
			left = m.text("Enter Search · Esc back", "Enter Buscar · Esc volver")
		}
		right = m.text("Ctrl+C quit", "Ctrl+C salir")
	case m.saveTo.phase != saveIdle:
		left = m.text("Esc close", "Esc cerrar")
	case catalog:
		nav := m.text("c queue", "c cola")
		if !m.guidedNarrow() {
			nav = m.text("l library · / search · c queue", "l biblioteca · / buscar · c cola")
		}
		if left == "" {
			left = nav
		} else if lipgloss.Width(left+nav+right)+6 <= w {
			left += "  ·  " + nav
		}
	}
	return styles.muted.Render(playerSpread(left, right, w))
}

func (m *playerModel) guidedLocalOptions(styles playerStyles) []playerRow {
	rows := []playerRow{{text: m.text("Without catalog: search, playlists and editing unavailable.",
		"Sin catálogo: búsqueda, listas y edición no disponibles."), style: styles.muted}}
	if m.focus == playerFocusSearch {
		rows = append(rows, m.guidedSearch(styles))
	}
	if !m.library.canAuthorize() {
		return rows
	}
	if m.library.authorizing() || m.library.notice == libraryNoticeClientID {
		return append(rows, m.libraryStateRows(styles)...)
	}
	if m.library.notice == libraryNoticeAuthFailed {
		if m.focus == playerFocusSidebar || m.search.active {
			return append(rows, m.libraryStateRows(styles)...)
		}
		return append(rows, playerRow{text: m.text("Spotify unavailable; playback works. l then Enter: retry.",
			"Spotify no disponible. l luego Enter: reintentar."), style: styles.failure})
	}
	connect := m.text("Connect catalog · l then Enter", "Conectar catálogo · l luego Enter")
	style := styles.accent
	if m.focus == playerFocusSidebar || m.search.active {
		connect = m.text("› Connect catalog · Enter", "› Conectar catálogo · Enter")
		style = styles.guided.selected
	}
	return append(rows, playerRow{text: connect, style: style})
}
