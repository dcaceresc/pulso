package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// La escena local sigue el artboard de la etapa 2: contexto veraz y regla,
// panel centrado de 96 columnas cuando cabe y escena sin marco por debajo. El
// panel tiene 18 filas en el preset 108×23 y crece en ventanas más altas
// solo cuando quedan pistas por mostrar.
const (
	guidedLocalPanelWidth = 96
	guidedLocalPanelRows  = 18
	guidedLocalMargin     = 2
)

// guidedLocalPanel resuelve el ancho y la sangría del panel sin catálogo:
// centrado en la ventana cuando alcanza 96 columnas, a todo el ancho debajo.
func (m *playerModel) guidedLocalPanel() (width, indent int) {
	if m.width >= guidedLocalPanelWidth {
		return guidedLocalPanelWidth, (m.width - guidedLocalPanelWidth) / 2
	}
	return m.width, 0
}

// guidedLocalPlayerView dibuja la escena sin catálogo desde su propia
// composición. No usa el banner del catálogo ni la caja compartida: el
// panorámico repite el panel del artboard y el estrecho quita el marco exterior
// conservando la carátula compacta, la cola real y la conexión.
func (m *playerModel) guidedLocalPlayerView(styles playerStyles) string {
	w, h := m.width, m.height
	rows := make([]string, 0, h)
	appendRow := func(row playerRow) {
		rows = append(rows, guidedPlayerCell(row, w, styles))
	}
	// La cabecera del artboard: la misma franja del asistente, con Pulso a la
	// izquierda y el contexto localizado del reproductor a la derecha, encima
	// de la línea de contexto veraz y su regla.
	appendRow(playerRow{text: styles.banner.Render(playerSpread("Pulso", m.text("player", "reproductor"), w)), painted: true})
	appendRow(playerRow{text: m.text("Local playback · catalog optional", "Reproducción local · catálogo opcional"), style: styles.muted})
	appendRow(playerRow{text: strings.Repeat("─", w), style: styles.guided.rule})
	headerRows := len(rows)
	room := max(1, h-2-headerRows)
	artTop, artColumn := -1, guidedLocalMargin+1

	if w >= guidedLocalPanelWidth {
		panelWidth, indent := m.guidedLocalPanel()
		panelRoom := max(3, room)
		panelHeight := min(guidedLocalPanelRows, panelRoom)
		inner := panelWidth - 2
		body, cover, hidden := m.guidedLocalBody(styles, inner, panelHeight-2, true)
		if grown := min(panelRoom, panelHeight+hidden); grown > panelHeight {
			panelHeight = grown
			body, cover, _ = m.guidedLocalBody(styles, inner, panelHeight-2, true)
		}
		label := m.guidedLocalHeading(styles)
		heading := "─ " + label + " "
		top := styles.guided.rule.Render("┌─ ") + styles.label.Render(label) +
			styles.guided.rule.Render(" "+strings.Repeat("─", max(0, panelWidth-2-lipgloss.Width(heading)))+"┐")
		panelTop := len(rows)
		rows = append(rows, guidedSurfacePad(styles, indent)+top+guidedSurfacePad(styles, max(0, w-indent-panelWidth)))
		for i := 0; i < panelHeight-2; i++ {
			line := guidedPlayerCell(playerRowAt(body, i), inner, styles)
			framed := styles.guided.rule.Render("│") + line + styles.guided.rule.Render("│")
			rows = append(rows, guidedSurfacePad(styles, indent)+framed+guidedSurfacePad(styles, max(0, w-indent-panelWidth)))
		}
		bottom := styles.guided.rule.Render("└" + strings.Repeat("─", panelWidth-2) + "┘")
		rows = append(rows, guidedSurfacePad(styles, indent)+bottom+guidedSurfacePad(styles, max(0, w-indent-panelWidth)))
		artTop = panelTop + 1 + cover
		artColumn = coverSixelColumn + indent
	} else {
		body, cover, _ := m.guidedLocalBody(styles, w, room, false)
		for i := 0; i < room; i++ {
			appendRow(playerRowAt(body, i))
		}
		artTop = headerRows + cover
		artColumn = guidedLocalMargin + 1
	}

	for len(rows) < h-2 {
		appendRow(playerRow{})
	}
	appendRow(playerRow{text: strings.Repeat("─", w), style: styles.guided.rule})
	appendRow(playerRow{text: m.guidedLegend(styles, false), painted: true})
	rows[h-1] = m.coverSixelFrame(rows, artTop, artColumn)
	return strings.Join(rows, "\n")
}

// guidedLocalBody compone el interior local con el orden del artboard. Devuelve
// la fila inicial de la carátula y cuántas pistas no caben en el panel.
func (m *playerModel) guidedLocalBody(styles playerStyles, width, room int, framed bool) (rows []playerRow, cover, hidden int) {
	notice := playerSentenceRows(m.statusRows(), max(1, width-guidedLocalMargin))
	if len(notice) > 3 {
		notice = notice[:3]
	}
	note := m.guidedLocalNoteRows(styles, width)
	tail := m.guidedLocalTailRows(styles, width)
	queueRoom := 1
	if _, ok := m.queueStateRow(styles); !ok {
		queueRoom = max(1, len(m.state.Queue))
	}
	// La cola reserva primero sus filas visibles; los blancos opcionales —el de
	// debajo del borde o la cabecera, los tres del cuerpo y el de la nota— solo
	// reciben lo que sobra después. Así ningún blanco desplaza una pista, y los
	// avisos y controles conservan sus filas antes de ceder.
	heading := 0
	if !framed {
		heading = 1
	}
	q := 1
	for {
		fixed := heading + 4 + 2 + 1 + len(notice) + len(note) + len(tail)
		q = room - fixed
		if q < 1 {
			q = 1
		}
		if q > queueRoom {
			q = queueRoom
		}
		if fixed+q <= room {
			slack := room - fixed - q
			headerBlank := slack > 0
			if headerBlank {
				slack--
			}
			seps := min(3, slack)
			slack -= seps
			suffixBlank := len(notice) == 0 && slack > 0
			rows, cover = m.guidedLocalBuild(styles, width, framed, notice, note, tail, q, seps, suffixBlank, headerBlank)
			return rows, cover, queueRoom - q
		}
		switch {
		case len(note) > 1:
			note = note[:1]
		case len(notice) > 0:
			notice = notice[:len(notice)-1]
		case len(tail) > 1:
			tail = tail[1:]
		default:
			rows, cover = m.guidedLocalBuild(styles, width, framed, notice, note, tail, 1, 0, false, false)
			return rows, cover, queueRoom - 1
		}
	}
}

func (m *playerModel) guidedLocalBuild(styles playerStyles, width int, framed bool, notice, note, tail []playerRow, q, seps int, suffixBlank, headerBlank bool) ([]playerRow, int) {
	rows := make([]playerRow, 0, 24)
	if framed {
		if headerBlank {
			rows = append(rows, playerRow{})
		}
	} else {
		rows = append(rows, m.guidedLocalHeadingRow(styles, width))
		if headerBlank {
			rows = append(rows, playerRow{})
		}
	}
	cover := len(rows)
	rows = append(rows, m.guidedLocalCoverRows(styles, width)...)
	if seps >= 1 {
		rows = append(rows, playerRow{})
	}
	rows = append(rows, m.guidedLocalStatusRow(styles, width, framed))
	if seps >= 2 {
		rows = append(rows, playerRow{})
	}
	rows = append(rows, m.guidedLocalProgressRow(styles, width))
	if seps >= 3 {
		rows = append(rows, playerRow{})
	}
	rows = append(rows, m.guidedLocalQueueHeading(styles, width, framed))
	rows = append(rows, m.guidedLocalQueueRows(styles, width, q)...)
	if suffixBlank {
		rows = append(rows, playerRow{})
	}
	for _, row := range notice {
		row.text = strings.Repeat(" ", guidedLocalMargin) + row.text
		row.style = styles.guided.surface
		rows = append(rows, row)
	}
	rows = append(rows, note...)
	rows = append(rows, tail...)
	return rows, cover
}

func (m *playerModel) guidedLocalHeading(styles playerStyles) string {
	status, _ := m.guidedPlaybackStatus(styles)
	return strings.ToUpper(status) + m.text(" · WITHOUT CATALOG", " · SIN CATÁLOGO")
}

func (m *playerModel) guidedLocalHeadingRow(styles playerStyles, width int) playerRow {
	label := m.guidedLocalHeading(styles)
	return playerRow{text: styles.accent.Render(playerPad(label, width)), painted: true}
}

func (m *playerModel) guidedLocalCoverRows(styles playerStyles, width int) []playerRow {
	p := styles.guided
	slot := playerSceneArtSlot(m.width, m.height)
	live := m.playerBoxCondition() == playerBoxLive
	var art []string
	var colored bool
	if live {
		art, colored = m.playerCoverFallback(slot)
	}
	title, artist, album := m.playerBoxText()
	texts := []string{title, artist, album}
	leftWidth := guidedLocalMargin
	if live {
		leftWidth += slot.columns + 2
	}
	textWidth := max(0, width-leftWidth)
	rows := make([]playerRow, 0, slot.rows)
	for i := 0; i < slot.rows; i++ {
		left := p.surface.Render(strings.Repeat(" ", guidedLocalMargin))
		if live {
			cell := p.surface.Render(strings.Repeat(" ", slot.columns))
			if i < len(art) {
				cell = art[i]
				if !colored {
					cell = p.dim.Render(cell)
				}
			}
			left += cell + p.surface.Render("  ")
		}
		text := ""
		if i < len(texts) {
			style := styles.muted
			if i == 0 {
				style = styles.accent
			}
			text = style.Render(playerEllipsis(texts[i], textWidth))
		}
		rows = append(rows, playerRow{text: left + text, painted: true})
	}
	return rows
}

func (m *playerModel) guidedLocalStatusRow(styles playerStyles, width int, framed bool) playerRow {
	status, tone := m.guidedPlaybackStatus(styles)
	left := styles.guided.surface.Render(strings.Repeat(" ", guidedLocalMargin)) + tone.Render("● "+status)
	if !framed {
		return playerRow{text: left, painted: true}
	}
	local := m.guidedLocalMode(width - lipgloss.Width(left) - 1)
	if local == "" {
		return playerRow{text: left, painted: true}
	}
	gap := max(1, width-lipgloss.Width(left)-lipgloss.Width(local))
	text := left + styles.guided.surface.Render(strings.Repeat(" ", gap)) + styles.muted.Render(local)
	return playerRow{text: playerFit(text, width), painted: true}
}

func (m *playerModel) guidedLocalMode(available int) string {
	if available <= 0 {
		return ""
	}
	local := m.text("without catalog · local playback", "sin catálogo · reproducción local")
	if lipgloss.Width(local) <= available {
		return local
	}
	if short := m.text("without catalog · local", "sin catálogo · local"); lipgloss.Width(short) <= available {
		return short
	}
	return playerEllipsis(local, available)
}

func (m *playerModel) guidedLocalProgressRow(styles playerStyles, width int) playerRow {
	if m.playerBoxCondition() != playerBoxLive {
		return playerRow{}
	}
	line := styles.guided.surface.Render(strings.Repeat(" ", guidedLocalMargin)) + m.guidedProgress(styles)
	return playerRow{text: playerFit(line, width), painted: true}
}

func (m *playerModel) guidedLocalQueueHeading(styles playerStyles, width int, framed bool) playerRow {
	label := m.text("LOCAL QUEUE", "COLA LOCAL")
	var text string
	if framed {
		heading := "── " + label + " "
		text = strings.Repeat(" ", guidedLocalMargin) + heading +
			strings.Repeat("─", max(0, width-guidedLocalMargin-lipgloss.Width(heading)))
	} else {
		text = strings.Repeat(" ", guidedLocalMargin) + label
	}
	return playerRow{text: styles.guided.dim.Render(playerPad(text, width)), painted: true}
}

// guidedLocalQueueRows dibuja la cola numerada sencilla del artboard. La fila
// elegida se invierte solo con el foco en la tabla y la marca de la pista que
// suena se conserva por separado.
func (m *playerModel) guidedLocalQueueRows(styles playerStyles, width, room int) []playerRow {
	if room <= 0 {
		return nil
	}
	if state, ok := m.queueStateRow(styles); ok {
		return []playerRow{{text: strings.Repeat(" ", guidedLocalMargin) + state.text, style: styles.muted}}
	}
	p := styles.guided
	start := max(0, m.tableSelected-room+1)
	rows := make([]playerRow, 0, room)
	for i := start; i < len(m.state.Queue) && len(rows) < room; i++ {
		track := m.state.Queue[i]
		focused := i == m.tableSelected && m.focus == playerFocusTable && !m.search.active
		playing := m.playerBoxCondition() == playerBoxLive && playerPlaying(m.state.Status) &&
			track.URI != "" && track.URI == m.state.Track.URI
		// La marca de foco ocupa su propia celda para sobrevivir sin color:
		// «▶›» distingue la fila elegida que también suena de la que solo suena.
		mark := "· "
		switch {
		case focused && playing:
			mark = "▶›"
		case playing:
			mark = "▶ "
		case focused:
			mark = "› "
		}
		title := m.guidedTrackTitle(track)
		artist := playerText(track.Artist)
		body := fmt.Sprintf("%s%2d  %s", mark, i+1, title)
		if artist != "" {
			body += " · " + artist
		}
		duration := ""
		if track.DurationMS > 0 {
			duration = playerElapsed(track.DurationMS)
		}
		inner := max(1, width-guidedLocalMargin)
		plain := playerEllipsis(body, inner)
		if duration != "" {
			plain = playerEllipsis(body, max(1, inner-lipgloss.Width(duration)-1))
			plain += strings.Repeat(" ", max(1, inner-lipgloss.Width(plain)-lipgloss.Width(duration))) + duration
			plain = playerEllipsis(plain, inner)
		}
		if focused {
			rows = append(rows, playerRow{text: p.selected.Render(playerPad(strings.Repeat(" ", guidedLocalMargin)+plain, width)), painted: true})
			continue
		}
		markStyle := p.dim
		if playing {
			markStyle = p.success
		}
		rest := strings.TrimPrefix(plain, mark)
		line := p.surface.Render(strings.Repeat(" ", guidedLocalMargin)) + markStyle.Render(mark) + p.surface.Render(rest)
		used := guidedLocalMargin + lipgloss.Width(mark) + lipgloss.Width(rest)
		line += p.surface.Render(strings.Repeat(" ", max(0, width-used)))
		rows = append(rows, playerRow{text: line, painted: true})
	}
	return rows
}

// guidedLocalSearchRow reserva el cursor dentro del ancho interior: la consulta
// se recorta antes que el guion bajo, así una búsqueda larga nunca lo pierde.
func (m *playerModel) guidedLocalSearchRow(styles playerStyles, width int) playerRow {
	key := styles.muted.Render("/ ")
	label := m.text("Search: ", "Buscar: ")
	fieldWidth := max(0, width-2-lipgloss.Width(label)-1)
	field := playerFit(m.query, fieldWidth) + "_"
	return playerRow{text: key + styles.label.Render(label) + styles.guided.surface.Render(field), painted: true}
}

func (m *playerModel) guidedLocalNoteRows(styles playerStyles, width int) []playerRow {
	text := m.text("Without catalog: search, playlists and editing unavailable.",
		"Sin catálogo: búsqueda, listas y edición no disponibles.")
	lines := playerWrap(text, max(1, width-guidedLocalMargin))
	if len(lines) > 2 {
		lines = lines[:2]
		lines[1] = playerEllipsis(lines[1], max(0, width-guidedLocalMargin))
	}
	rows := make([]playerRow, 0, len(lines))
	for _, line := range lines {
		rows = append(rows, playerRow{text: strings.Repeat(" ", guidedLocalMargin) + line, style: styles.muted})
	}
	return rows
}

// guidedLocalTailRows cierra la escena local con lo que el artboard no copia:
// la búsqueda cuando tiene foco, el estado real de la autorización y la acción
// de conectar el catálogo, sin inventar una biblioteca vacía.
func (m *playerModel) guidedLocalTailRows(styles playerStyles, width int) []playerRow {
	rows := make([]playerRow, 0, 2)
	indent := func(row playerRow) playerRow {
		row.text = strings.Repeat(" ", guidedLocalMargin) + row.text
		return row
	}
	if m.focus == playerFocusSearch {
		search := m.guidedLocalSearchRow(styles, max(0, width-2*guidedLocalMargin))
		rows = append(rows, playerRow{text: strings.Repeat(" ", guidedLocalMargin) + search.text, painted: true})
	}
	if !m.library.canAuthorize() {
		return rows
	}
	if m.library.authorizing() || m.library.notice == libraryNoticeClientID {
		for _, row := range m.libraryStateRows(styles) {
			rows = append(rows, indent(row))
		}
		return rows
	}
	if m.library.notice == libraryNoticeAuthFailed {
		if m.focus == playerFocusSidebar || m.search.active {
			for _, row := range m.libraryStateRows(styles) {
				rows = append(rows, indent(row))
			}
			return rows
		}
		return append(rows, playerRow{text: strings.Repeat(" ", guidedLocalMargin) +
			m.text("Spotify unavailable; playback works. l then Enter: retry.",
				"Spotify no disponible. l luego Enter: reintentar."), style: styles.failure})
	}
	connect := m.text("Connect catalog · l then Enter", "Conectar catálogo · l luego Enter")
	style := styles.accent
	if m.focus == playerFocusSidebar || m.search.active {
		connect = m.text("› Connect catalog · Enter", "› Conectar catálogo · Enter")
		style = styles.guided.selected
	}
	return append(rows, playerRow{text: strings.Repeat(" ", guidedLocalMargin) + connect, style: style})
}
