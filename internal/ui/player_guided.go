package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// guidedLocalPanelWidth es el ancho del panel del artboard para la escena sin
// catálogo: 96 columnas cuando la ventana alcanza ese ancho, todo el ancho
// debajo.
const guidedLocalPanelWidth = 96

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

// guidedLocalPanel resuelve el ancho y la sangría del panel sin catálogo:
// centrado en la ventana cuando alcanza 96 columnas, a todo el ancho debajo.
func (m *playerModel) guidedLocalPanel() (width, indent int) {
	if m.width >= guidedLocalPanelWidth {
		return guidedLocalPanelWidth, (m.width - guidedLocalPanelWidth) / 2
	}
	return m.width, 0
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
	notice := playerSentenceRows(m.statusRows(), w)
	// El aviso real conserva sus filas antes de la leyenda; el cuerpo cede primero.
	if len(notice) > 3 {
		notice = notice[:3]
	}
	limit := h - 2 - len(notice)
	var boxTop, panelIndent int
	if catalog {
		play := m.guidedPlayback(styles, catalog, w, nil)
		appendRows([]playerRow{m.guidedCatalogStatus(styles), m.guidedSearch(styles, w-2)})
		rows = append(rows, rule)
		var summary, overflow []playerRow
		// La confirmación destructiva se promueve entera y envuelta por palabras
		// en las dos escenas guiadas: la tabla no guarda una copia recortada y
		// Enter nunca se ejecuta sobre un nombre partido.
		confirmation := guidedConfirmationRows(m.saveTo.phase, m.removePrompt(), w)
		if m.guidedNarrow() {
			summary = m.guidedQueueSummary(styles)
		} else {
			overflow = m.guidedOverflow(styles)
			// Una frase excepcionalmente larga no puede sacar del cuadro ni la
			// carátula ni las filas imprescindibles de navegación; la
			// confirmación no cede sus filas.
			maxOverflow := limit - len(rows) - len(play) - playerMinBodyRoom - len(confirmation)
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
		room := limit - len(rows) - len(play) - len(summary) - len(overflow) - len(confirmation)
		if m.guidedNarrow() {
			body := m.guidedStackedRows(styles, room)
			for i := 0; i < room; i++ {
				appendRows([]playerRow{playerRowAt(body, i)})
			}
		} else {
			appendRows(m.guidedSplitRows(styles, room))
		}
		appendRows(overflow)
		appendRows(confirmation)
		boxTop = len(rows)
		rows = append(rows, play...)
		appendRows(summary)
	} else {
		// La escena sin catálogo tiene su propia composición (S3): el panel del
		// artboard se centra en 96 columnas cuando la ventana alcanza ese ancho
		// y usa todo el ancho debajo; la cola local y la conexión viven dentro
		// del panel, sin el marco de columnas ni la leyenda del catálogo.
		appendRows([]playerRow{{}})
		boxTop = len(rows)
		panelWidth, indent := m.guidedLocalPanel()
		panelIndent = indent
		inner := panelWidth - 2
		options := m.guidedLocalOptions(styles, inner)
		// La cola cede filas antes que la conexión; los huecos restantes
		// quedan entre la cola y la acción, como en el artboard.
		queue := m.guidedLocalQueue(styles, inner, max(1, limit-12-len(options)))
		extra := []playerRow{{}}
		extra = append(extra, queue...)
		extra = append(extra, playerRow{})
		for i := 0; i < max(0, limit-11-len(queue)-len(options)); i++ {
			extra = append(extra, playerRow{})
		}
		extra = append(extra, options...)
		play := m.guidedPlayback(styles, catalog, panelWidth, extra)
		// El centrado reparte el margen a los dos lados con la superficie del
		// tema pintada: si los márgenes quedaran en blanco, la tarjeta flotaría
		// sobre el fondo del terminal en los temas claro y oscuro (S2).
		pad := guidedSurfacePad(styles, panelIndent)
		margin := guidedSurfacePad(styles, max(0, w-panelIndent-panelWidth))
		for _, line := range play {
			rows = append(rows, pad+line+margin)
		}
	}
	appendRows(notice)
	for len(rows) < h-2 {
		appendRows([]playerRow{{}})
	}
	rows = append(rows, rule, m.guidedLegend(styles, catalog))
	// La imagen se ancla a la columna de su caja: el catálogo comparte el borde
	// izquierdo y el panel centrado suma su sangría.
	column := coverSixelColumn
	if !catalog {
		column += panelIndent
	}
	rows[h-1] = m.coverSixelFrame(rows, boxTop, column)
	return strings.Join(rows, "\n")
}

// guidedSurfacePad devuelve espacios con la superficie del tema ya pintada,
// para que el margen del panel centrado pertenezca a la escena y no al
// terminal. Un margen vacío no se pinta para no emitir secuencias inútiles.
func guidedSurfacePad(styles playerStyles, width int) string {
	if width <= 0 || styles.guided == nil {
		return ""
	}
	return styles.guided.surface.Render(strings.Repeat(" ", width))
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

func (m *playerModel) guidedSearch(styles playerStyles, width int) playerRow {
	key := styles.muted.Render("/ ")
	return playerRow{text: key + m.searchRow(width, styles), painted: true}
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

// guidedLocalOptions dibuja el cierre del panel sin catálogo: el aviso, la
// búsqueda cuando tiene foco y la conexión, todo al ancho interior del panel.
func (m *playerModel) guidedLocalOptions(styles playerStyles, width int) []playerRow {
	rows := []playerRow{{text: m.text("Without catalog: search, playlists and editing unavailable.",
		"Sin catálogo: búsqueda, listas y edición no disponibles."), style: styles.muted}}
	if m.focus == playerFocusSearch {
		rows = append(rows, m.guidedSearch(styles, width-2))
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
