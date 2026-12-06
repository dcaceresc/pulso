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
	guidedCatalogHeaderRows = 3 // banner, búsqueda y su regla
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

// guidedSearch dibuja la búsqueda del catálogo reservando el cursor: una
// consulta más larga que el campo se recorta antes que perder el guion bajo.
// La cuenta ya no acompaña a la búsqueda: su etiqueta se retiró (S3).
func (m *playerModel) guidedSearch(styles playerStyles, width int) playerRow {
	key := styles.muted.Render("/ ")
	labelText := m.text("Search: ", "Buscar: ")
	label := styles.label.Render(labelText)
	fieldWidth := max(0, width-lipgloss.Width(labelText))
	field, fieldStyle := m.query, styles.guided.surface
	switch {
	case m.focus == playerFocusSearch:
		field = playerFit(field, max(0, fieldWidth-1)) + "_"
	case field == "":
		field, fieldStyle = m.text("type to search", "escribe para buscar"), styles.muted
	}
	field = playerFit(field, fieldWidth)
	left := label + fieldStyle.Render(field)
	gap := width - lipgloss.Width(labelText) - lipgloss.Width(field)
	text := key + left + styles.guided.surface.Render(strings.Repeat(" ", max(0, gap)))
	return playerRow{text: text, painted: true}
}

// guidedLegendItems reúne los elementos de la leyenda en el orden global →
// zonas (T5, S6): acción primero y tecla después, y solo las teclas que de
// verdad funcionan en cada variante. Con el campo de búsqueda enfocado las
// letras de zona son texto; con el selector de guardado abierto `Esc` cierra
// el panel; sin sesión viva el transporte no se anuncia.
func (m *playerModel) guidedLegendItems(catalog bool) []string {
	switch {
	case m.focus == playerFocusSearch:
		var items []string
		if catalog {
			items = append(items, m.text("Search: Enter", "Buscar: Enter"))
		}
		return append(items, m.text("Back: Esc", "Volver: Esc"), m.text("Quit: Ctrl+C", "Salir: Ctrl+C"))
	case m.saveTo.phase != saveIdle:
		return []string{
			m.text("Close: Esc", "Cerrar: Esc"),
			m.text("Help: ?", "Ayuda: ?"),
			m.text("Quit: q", "Salir: q"),
		}
	}
	var items []string
	if m.playerBoxCondition() == playerBoxLive {
		action := m.text("Play", "Reproducir")
		if playerPlaying(m.state.Status) {
			action = m.text("Pause", "Pausa")
		}
		items = append(items, action+": "+m.text("Space", "Espacio"), m.text("10 s: ← →", "10 s: ← →"))
	}
	if catalog {
		items = append(items, m.text("Library: l", "Biblioteca: l"), m.text("Search: /", "Buscar: /"), m.text("Queue: c", "Cola: c"))
	}
	return append(items, m.text("Help: ?", "Ayuda: ?"), m.text("Quit: q", "Salir: q"))
}

// guidedLegend dibuja la leyenda del pie como una sola lista alineada a la
// izquierda (T5, S6): acción primero y tecla después, elementos separados por
// « | » y retirados enteros cuando no caben, nunca recortados. La primera
// acción y la salida quedan garantizadas en el piso guiado.
func (m *playerModel) guidedLegend(styles playerStyles, catalog bool) string {
	items := m.guidedLegendItems(catalog)
	first, last := items[0], items[len(items)-1]
	if lipgloss.Width(first)+3+lipgloss.Width(last) > m.width {
		// Por debajo del mínimo guiado la fila manda como el resto de la escena.
		return styles.muted.Render(playerFit(first+" | "+last, m.width))
	}
	// room reserva la tecla de salida: un elemento del medio solo entra si su
	// lista sigue dejando « | » más la salida dentro del ancho. El orden fijo
	// manda la prioridad: al primer elemento que no cabe se detiene la lista,
	// sin traer uno posterior que cabría.
	room := m.width - lipgloss.Width(last) - 3
	text := first
	for _, item := range items[1 : len(items)-1] {
		if lipgloss.Width(text)+3+lipgloss.Width(item) > room {
			break
		}
		text += " | " + item
	}
	text += " | " + last
	return styles.muted.Render(text + strings.Repeat(" ", max(0, m.width-lipgloss.Width(text))))
}
