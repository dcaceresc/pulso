package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const guidedDividerWidth = 3 // Un espacio a cada lado del separador del artboard.

func (m *playerModel) guidedTableWidth() int {
	return m.width - playerSplitLibraryZone - 2*guidedDividerWidth - playerSplitQueueZone
}

func (m *playerModel) guidedTrackHeading(styles playerStyles) playerRow {
	title := m.mainTitle()
	if m.saveTo.phase == saveIdle && !m.search.active && m.library.open() {
		title = m.text("TRACKS · ", "PISTAS · ") + title
	}
	return playerRow{text: title, style: m.zoneEdge(playerFocusTable, styles)}
}

func (m *playerModel) guidedOverflow(styles playerStyles) []playerRow {
	_, left := playerZoneState(m.libraryRows(styles, playerSplitLibraryZone), playerSplitLibraryZone)
	_, middle := playerZoneState(m.guidedTableRows(m.guidedTableWidth(), styles, 0), m.guidedTableWidth())
	return playerSentenceRows(append(left, middle...), m.width)
}

// guidedTableRows es tableRows sin la confirmación destructiva: esa frase se
// promueve entera sobre la caja en las dos escenas guiadas, así que la tabla no
// conserva una copia recortada ni la cuenta como desbordamiento.
func (m *playerModel) guidedTableRows(width int, styles playerStyles, room int) []playerRow {
	rows := m.tableRows(width, styles, room)
	if m.saveTo.phase == saveConfirming && len(rows) > 0 {
		rows = rows[1:]
	}
	return rows
}

func (m *playerModel) guidedSplitRows(styles playerStyles, room int) []playerRow {
	p := styles.guided
	widths := [3]int{playerSplitLibraryZone, m.guidedTableWidth(), playerSplitQueueZone}
	left := m.libraryRows(styles, widths[0])
	if m.focus == playerFocusSidebar {
		left = playerLibraryViewport(left, m.library.sidebarSelected, room-2)
	}
	left, _ = playerZoneState(left, widths[0])
	middle, _ := playerZoneState(m.guidedTableRows(widths[1], styles, max(0, room-2)), widths[1])
	upNext := m.guidedQueueColumn(styles, max(0, room-2))
	divider := p.rule.Render(" │ ")
	heads := [3]playerRow{
		{text: m.text("LIBRARY", "BIBLIOTECA"), style: m.zoneEdge(playerFocusSidebar, styles)},
		m.guidedTrackHeading(styles),
		{text: m.text("QUEUE", "COLA"), style: m.queueEdge(styles)},
	}
	body := [3][]playerRow{left, middle, upNext}
	rows := make([]playerRow, 0, max(0, room))
	for i := 0; i < room; i++ {
		var cells [3]string
		for col, width := range widths {
			row := playerRowAt(body[col], i-2)
			switch i {
			case 0:
				row = heads[col]
			case 1:
				row = playerRow{text: strings.Repeat("─", width), style: p.rule}
			}
			cells[col] = guidedPlayerCell(row, width, styles)
		}
		rows = append(rows, playerRow{text: strings.Join(cells[:], divider), painted: true})
	}
	return rows
}

// guidedStackedLibrary dibuja el selector real de la biblioteca antes de la
// búsqueda en la escena apilada, con el marcador de foco en su propia celda.
func (m *playerModel) guidedStackedLibrary(styles playerStyles) playerRow {
	marker := ""
	if m.focus == playerFocusSidebar {
		marker = "> "
	}
	return playerRow{
		text:  marker + m.librarySwitcher(m.width-lipgloss.Width(marker)),
		style: m.zoneEdge(playerFocusSidebar, styles),
	}
}

func (m *playerModel) guidedStackedRows(styles playerStyles, room int) []playerRow {
	body := []playerRow{m.guidedTrackHeading(styles)}
	return append(body, m.guidedTableRows(m.width, styles, max(0, room-len(body)))...)
}

// guidedPromptLines envuelve la confirmación destructiva por palabras. Una
// palabra más ancha que la ventana no se parte: el corte dentro de una palabra
// deja de ser una lectura inequívoca del nombre, así que se informa que no cabe
// y se usa el respaldo seguro.
func guidedPromptLines(text string, width int) ([]string, bool) {
	if width <= 0 {
		return nil, false
	}
	var lines []string
	line := ""
	for _, word := range strings.Fields(text) {
		if lipgloss.Width(word) > width {
			return nil, false
		}
		switch {
		case line == "":
			line = word
		case lipgloss.Width(line)+1+lipgloss.Width(word) <= width:
			line += " " + word
		default:
			lines = append(lines, line)
			line = word
		}
	}
	if line == "" {
		return nil, false
	}
	return append(lines, line), true
}

// guidedConfirmationRows dibuja la confirmación destructiva con los mismos
// cortes por palabra que valida removePromptFits.
func guidedConfirmationRows(phase savePhase, prompt string, width int) []playerRow {
	if phase != saveConfirming {
		return nil
	}
	lines, ok := guidedPromptLines(prompt, width)
	if !ok {
		return nil
	}
	rows := make([]playerRow, 0, len(lines))
	for _, line := range lines {
		rows = append(rows, playerRow{text: line})
	}
	return rows
}

// removePromptFits informa si la confirmación destructiva cabe entera y sin
// cortar palabras en la escena guiada. Sin sitio no se abre una confirmación que
// Enter ejecutaría a ciegas: la acción se queda en el respaldo seguro de
// siempre, el aviso de retirada fallida, que no toca Spotify. En el respaldo
// clásico no cambia nada. La cuenta usa las mismas filas fijas y la misma
// franja que la vista, para que el diálogo y el dibujo no puedan discrepar.
func (m *playerModel) removePromptFits() bool {
	lines, ok := guidedPromptLines(m.removePrompt(), m.width)
	if !ok {
		return false
	}
	notice := playerSentenceRows(m.statusRows(), m.width)
	if len(notice) > guidedNoticeRows {
		notice = notice[:guidedNoticeRows]
	}
	limit := m.height - 2 - len(notice)
	switch {
	case playerGuidedNarrow(m.width, m.height):
		summary := len(m.guidedQueueSummary(m.styles()))
		return len(lines) <= limit-guidedCatalogHeaderRows-guidedNarrowLibraryRows-guidedStripRuleRows-guidedPlaybackRows-summary
	case playerGuidedWide(m.width, m.height):
		// El cuerpo conserva sus filas mínimas; el resto de frases promovidas
		// ceden antes que la confirmación y que la franja.
		return len(lines) <= limit-guidedCatalogHeaderRows-guidedStripRuleRows-guidedPlaybackRows-playerMinBodyRoom
	}
	return true
}

// Los tres contenidos de la tabla comparten cursor y desplazamiento. En las
// filas guiadas el estado ocupa su propia celda, incluso si coincide con el foco.
func (m *playerModel) guidedTrackRow(width, index int, selected bool, track playerTrack, styles playerStyles) playerRow {
	p := styles.guided
	focused := selected && m.focus == playerFocusTable
	playing := m.playerBoxCondition() == playerBoxLive && playerPlaying(m.state.Status) &&
		track.URI != "" && track.URI == m.state.Track.URI
	mark, state := "·", ""
	if focused {
		mark, state = "›", m.text("focused", "en foco")
	}
	if playing {
		mark = "▶"
		if state != "" {
			state = " · " + state
		}
		state = m.text("playing", "sonando") + state
	}
	title := m.guidedTrackTitle(track)
	artist := playerText(track.Artist)
	duration := ""
	if track.DurationMS > 0 {
		duration = playerElapsed(track.DurationMS)
	}
	// Las pistas disponen de dos columnas de metadatos. Si toca mostrar los
	// dos estados juntos se abrevia primero el artista, no la identidad.
	stateWidth := max(7, lipgloss.Width(state))
	durationWidth := max(4, lipgloss.Width(duration))
	prefix := fmt.Sprintf("%s %2d  ", mark, index+1)
	available := max(0, width-lipgloss.Width(prefix)-durationWidth-stateWidth-3)
	artistWidth := max(0, min(available/2, available-20))
	if artist == "" || artistWidth == 0 {
		artistWidth = 0
		available++
	}
	nameCell := playerPad(playerEllipsis(title, available-artistWidth), available-artistWidth)
	artistCell := ""
	if artistWidth > 0 {
		artistCell = playerPad(playerEllipsis(artist, artistWidth), artistWidth) + " "
	}
	stateCell := " " + playerPad(state, stateWidth)
	timeCell := playerPad(duration, durationWidth)
	if focused {
		return playerRow{text: prefix + nameCell + " " + artistCell + timeCell + stateCell, style: p.selected}
	}
	markStyle := p.dim
	if playing {
		markStyle = p.success
	}
	return playerRow{text: markStyle.Render(prefix) + p.surface.Render(nameCell+" ") + styles.muted.Render(artistCell) +
		p.dim.Render(timeCell) + markStyle.Render(stateCell), painted: true}
}

func (m *playerModel) guidedTrackTitle(track playerTrack) string {
	if name := playerText(track.Title); name != "" {
		return name
	}
	return m.text("Unknown track", "Pista desconocida")
}

func (m *playerModel) guidedQueueColumn(styles playerStyles, room int) []playerRow {
	if room <= 0 {
		return nil
	}
	context := m.guidedQueueContext(styles)
	if state, ok := m.queueStateRow(styles); ok {
		// Una cola vacía conserva el contexto real de Soloist cuando la columna
		// tiene filas: el aviso de vacío ocupa la primera y el contexto va al pie.
		rows := []playerRow{state}
		if len(context) == 0 || len(context)+len(rows) > room {
			return rows
		}
		for len(rows)+len(context) < room {
			rows = append(rows, playerRow{})
		}
		return append(rows, context...)
	}
	if room < len(context)+2 {
		context = nil
	}
	count := min(len(m.state.Queue), room-len(context))
	rows := make([]playerRow, 0, room)
	for i, track := range m.state.Queue[:count] {
		title := fmt.Sprintf("%d  %s", i+1, m.guidedTrackTitle(track))
		if track.DurationMS > 0 {
			time := playerElapsed(track.DurationMS)
			title = playerSpread(playerEllipsis(title, playerSplitQueueZone-lipgloss.Width(time)-1), time, playerSplitQueueZone)
		}
		rows = append(rows, playerRow{text: title})
	}
	if len(context) > 0 {
		for len(rows)+len(context) < room {
			rows = append(rows, playerRow{})
		}
		rows = append(rows, context...)
	}
	return rows
}

// guidedQueueContext es el bloque CONTEXTO de la columna: la lista que Soloist
// informa y el recuento real de la cola, sin inventar filas.
func (m *playerModel) guidedQueueContext(styles playerStyles) []playerRow {
	context := []playerRow{{text: m.text("CONTEXT", "CONTEXTO"), style: styles.guided.dim}}
	if name := playerText(m.state.PlaylistContext); name != "" {
		context = append(context, playerRow{text: name, style: styles.muted})
	}
	return append(context, playerRow{text: fmt.Sprintf(m.text("%d queued", "%d en cola"), len(m.state.Queue)), style: styles.muted})
}

func (m *playerModel) guidedQueueSummary(styles playerStyles) []playerRow {
	label := m.text("QUEUE", "COLA")
	if state, ok := m.queueStateRow(styles); ok {
		return []playerRow{{text: label + "  " + state.text, style: styles.muted}}
	}
	queue := m.state.Queue
	room := m.width - lipgloss.Width(label) - 2
	first := playerEllipsis(m.guidedTrackTitle(queue[0]), room)
	if len(queue) >= 2 {
		half := (room - 3) / 2
		first = playerEllipsis(m.guidedTrackTitle(queue[0]), half) + " · " + playerEllipsis(m.guidedTrackTitle(queue[1]), room-3-half)
	}
	rows := []playerRow{{text: label + "  " + first, style: styles.muted}}
	if len(queue) >= 3 {
		third := queue[2]
		details := ""
		if third.DurationMS > 0 {
			details += " · " + playerElapsed(third.DurationMS)
		}
		if len(queue) > 3 {
			details += fmt.Sprintf(m.text(" · +%d more", " · +%d más"), len(queue)-3)
		}
		rows = append(rows, playerRow{text: strings.Repeat(" ", lipgloss.Width(label)+2) +
			playerEllipsis(m.guidedTrackTitle(third), room-lipgloss.Width(details)) + details, style: styles.muted})
	}
	return rows
}
