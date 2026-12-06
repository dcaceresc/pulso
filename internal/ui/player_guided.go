package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

type guidedPlayerPalette struct {
	surface, dim, rule, selected, warning lipgloss.Style
}

const guidedNoticeRows = 3

func guidedPlayerStyles(styles playerStyles, theme string) playerStyles {
	c := guidedThemeColors(theme)
	color := lipgloss.Color
	p := guidedPlayerPalette{}
	p.surface = lipgloss.NewStyle().Foreground(color(c.text)).Background(color(c.bg))
	p.dim = p.surface.Foreground(color(c.dim))
	p.rule = p.surface.Foreground(color(c.line))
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
	case playerFocusCollection:
		return m.text("player | Library", "reproductor | Biblioteca")
	case playerFocusPlayback:
		return m.text("player | Playback", "reproductor | Reproducción")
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

func (m *playerModel) playerLegend(styles playerStyles, items []string) string {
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
