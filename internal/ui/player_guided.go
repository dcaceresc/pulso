package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type guidedPlayerPalette struct {
	surface, dim, rule, selected, success, warning lipgloss.Style
}

// Filas fijas de la escena con catálogo. La vista y removePromptFits comparten
// estas cuentas, así una confirmación que se dibuja entera no puede quedarse sin
// filas de cuerpo ni al contrario.
const (
	guidedCatalogHeaderRows = 4 // banner, estado, búsqueda y su regla
	guidedNarrowLibraryRows = 1 // selector de biblioteca antes de la búsqueda
	guidedStripRuleRows     = 1 // regla que separa el cuerpo de la franja
	guidedNoticeRows        = 3 // avisos de sesión como máximo
)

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

// guidedZone nombra la zona con el foco real para el contexto del banner
// (T2, S2): la misma fuente de verdad que la tabla y su acento de cola usan
// (m.focus, la búsqueda activa y la lista abierta), no una adivinanza. La
// tabla con cola dice cola, porque es lo que el usuario está mirando; con
// resultados de búsqueda dice búsqueda aunque el foco vuelva a la tabla.
func (m *playerModel) guidedZone() string {
	switch m.focus {
	case playerFocusSidebar:
		return m.text("player | Library", "reproductor | Biblioteca")
	case playerFocusSearch:
		return m.text("player | Search", "reproductor | Búsqueda")
	}
	if m.search.active {
		return m.text("player | Search", "reproductor | Búsqueda")
	}
	if m.library.open() {
		return m.text("player | Tracks", "reproductor | Pistas")
	}
	return m.text("player | Queue", "reproductor | Cola")
}

func (m *playerModel) guidedPlayerView(styles playerStyles) string {
	// S5: el catálogo es obligatorio y la escena es única. Sin fuente, la misma
	// composición del catálogo sigue dibujándose con la llamada de conexión de
	// la biblioteca y la franja de transporte operativa; nunca vuelve la escena
	// local retirada (S6).
	styles = guidedPlayerStyles(styles, m.preferences.Theme)
	w, h := m.width, m.height
	rows := []string{styles.banner.Render(playerSpread("Pulso", m.guidedZone(), w))}
	rule := styles.guided.rule.Render(strings.Repeat("─", w))
	appendRows := func(content []playerRow) {
		for _, row := range content {
			rows = append(rows, guidedPlayerCell(row, w, styles))
		}
	}
	notice := playerSentenceRows(m.statusRows(), w)
	// El aviso real conserva sus filas antes que el cuerpo; la leyenda no cede.
	if len(notice) > guidedNoticeRows {
		notice = notice[:guidedNoticeRows]
	}
	limit := h - 2 - len(notice)
	play := m.guidedPlayback(styles, w)
	appendRows([]playerRow{m.guidedCatalogStatus(styles)})
	narrow := m.guidedNarrow()
	if narrow {
		// La maqueta apilada abre con la biblioteca real y después busca.
		appendRows([]playerRow{m.guidedStackedLibrary(styles)})
	}
	appendRows([]playerRow{m.guidedSearch(styles, w-2)})
	rows = append(rows, rule)
	var summary, overflow []playerRow
	// La confirmación destructiva se promueve entera y envuelta por palabras
	// en las dos escenas guiadas: la tabla no guarda una copia recortada y
	// Enter nunca se ejecuta sobre un nombre partido.
	confirmation := guidedConfirmationRows(m.saveTo.phase, m.removePrompt(), w)
	if narrow {
		summary = m.guidedQueueSummary(styles)
	} else {
		overflow = m.guidedOverflow(styles)
		// Una frase excepcionalmente larga no puede sacar de la escena la
		// franja ni las filas imprescindibles de navegación; la confirmación no
		// cede sus filas.
		maxOverflow := limit - len(rows) - guidedStripRuleRows - len(play) - playerMinBodyRoom - len(confirmation)
		if maxOverflow < 0 {
			maxOverflow = 0
		}
		if len(overflow) > maxOverflow {
			if maxOverflow == 0 {
				overflow = nil
			} else {
				overflow = overflow[:maxOverflow]
				last := &overflow[len(overflow)-1]
				last.text = playerFit(last.text, w-1) + "…"
			}
		}
	}
	room := limit - len(rows) - guidedStripRuleRows - len(play) - len(summary) - len(overflow) - len(confirmation)
	room = max(0, room)
	if narrow {
		body := m.guidedStackedRows(styles, room)
		for i := 0; i < room; i++ {
			appendRows([]playerRow{playerRowAt(body, i)})
		}
	} else {
		appendRows(m.guidedSplitRows(styles, room))
	}
	appendRows(overflow)
	appendRows(confirmation)
	// La regla separa el cuerpo de la franja; la franja no dibuja marco.
	rows = append(rows, rule)
	stripTop := len(rows)
	rows = append(rows, play...)
	appendRows(summary)
	appendRows(notice)
	for len(rows) < h-2 {
		appendRows([]playerRow{{}})
	}
	rows = append(rows, rule, m.guidedLegend(styles, true))
	// La imagen se ancla a la primera fila real de la franja, sin borde previo.
	rows[h-1] = m.coverSixelFrame(rows, stripTop, coverSixelColumn)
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
	if m.library.source == nil {
		// Sin fuente la única escena sigue honesta: el catálogo aún no está
		// conectado, aunque la reproducción siga funcionando (S6).
		label = m.text("catalog not connected", "catálogo no conectado")
	}
	left := playerEllipsis("● "+status, m.width-lipgloss.Width(label)-2)
	return playerRow{text: tone.Render(left) + styles.muted.Render(playerPad("", m.width-lipgloss.Width(left)-lipgloss.Width(label))+label), painted: true}
}

// guidedSearch dibuja la búsqueda del catálogo reservando el cursor: una
// consulta más larga que el campo se recorta antes que perder el guion bajo. La
// cuenta real solo ocupa el hueco que sobre.
func (m *playerModel) guidedSearch(styles playerStyles, width int) playerRow {
	key := styles.muted.Render("/ ")
	labelText := m.text("Search: ", "Buscar: ")
	label := styles.label.Render(labelText)
	account := ""
	if m.profileName != "" {
		account = m.profileText()
	}
	rightWidth := 0
	if account != "" && width-lipgloss.Width(labelText)-lipgloss.Width(account)-3 >= 8 {
		rightWidth = lipgloss.Width(account) + 2
	}
	fieldWidth := max(0, width-lipgloss.Width(labelText)-rightWidth)
	field, fieldStyle := m.query, styles.guided.surface
	switch {
	case m.focus == playerFocusSearch:
		field = playerFit(field, max(0, fieldWidth-1)) + "_"
	case field == "":
		field, fieldStyle = m.text("type to search", "escribe para buscar"), styles.muted
	}
	field = playerFit(field, fieldWidth)
	left := label + fieldStyle.Render(field)
	gap := width - lipgloss.Width(labelText) - lipgloss.Width(field) - rightWidth
	text := key + left + styles.guided.surface.Render(strings.Repeat(" ", max(0, gap)))
	if rightWidth > 0 {
		text += styles.guided.surface.Render("  ") + styles.muted.Render(account)
	}
	return playerRow{text: text, painted: true}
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
