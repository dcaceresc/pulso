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
	_, middle := playerZoneState(m.tableRows(m.guidedTableWidth(), styles, 0), m.guidedTableWidth())
	return playerSentenceRows(append(left, middle...), m.width)
}

func (m *playerModel) guidedSplitRows(styles playerStyles, room int) []playerRow {
	p := styles.guided
	widths := [3]int{playerSplitLibraryZone, m.guidedTableWidth(), playerSplitQueueZone}
	left := m.libraryRows(styles, widths[0])
	if m.focus == playerFocusSidebar {
		left = playerLibraryViewport(left, m.library.sidebarSelected, room-2)
	}
	left, _ = playerZoneState(left, widths[0])
	middle, _ := playerZoneState(m.tableRows(widths[1], styles, max(0, room-2)), widths[1])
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

func (m *playerModel) guidedStackedRows(styles playerStyles, room int) []playerRow {
	w := m.width
	marker := ""
	if m.focus == playerFocusSidebar {
		marker = "> "
	}
	body := []playerRow{{text: marker + m.librarySwitcher(w-lipgloss.Width(marker)), style: m.zoneEdge(playerFocusSidebar, styles)},
		m.guidedTrackHeading(styles)}
	return append(body, m.tableRows(w, styles, max(0, room-len(body)))...)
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
	if state, ok := m.queueStateRow(styles); ok {
		return []playerRow{state}
	}
	context := []playerRow{{text: m.text("CONTEXT", "CONTEXTO"), style: styles.guided.dim}}
	if name := playerText(m.state.PlaylistContext); name != "" {
		context = append(context, playerRow{text: name, style: styles.muted})
	}
	context = append(context, playerRow{text: fmt.Sprintf(m.text("%d queued", "%d en cola"), len(m.state.Queue)), style: styles.muted})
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

// guidedLocalQueue pinta la cola local al ancho del panel: el título ocupa el
// interior de la caja y la tabla de la cola cede filas antes que la conexión.
func (m *playerModel) guidedLocalQueue(styles playerStyles, width, room int) []playerRow {
	heading := m.text("── LOCAL QUEUE ", "── COLA LOCAL ")
	rows := []playerRow{{text: heading + strings.Repeat("─", width-lipgloss.Width(heading)), style: styles.guided.dim}}
	return append(rows, m.queueTableRows(width, styles, room)...)
}
