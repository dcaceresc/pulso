package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

func (m *playerModel) guidedTrackHeading(styles playerStyles) playerRow {
	title := m.mainTitle()
	if m.saveTo.phase == saveIdle && !m.search.active && m.library.open() {
		title = m.text("TRACKS · ", "PISTAS · ") + title
	}
	return playerRow{text: title, style: m.zoneEdge(playerFocusTable, styles)}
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
	if !playerGuidedEligible(m.width, m.height) {
		return true
	}
	notice := len(playerSentenceRows(m.playerOverflowRows(m.styles()), m.width))
	room := m.height - 2 - workspaceSearchRows - workspacePlaybackRows - workspaceMinBody - min(guidedNoticeRows, notice)
	return len(lines) <= room
}

// El cursor y la reproducción se distinguen con el marcador y el color de la fila.
func (m *playerModel) guidedTrackRow(width, index int, selected bool, track playerTrack, styles playerStyles) playerRow {
	p := styles.guided
	focused := selected && m.focus == playerFocusTable
	playing := m.playerBoxCondition() == playerBoxLive && playerPlaying(m.state.Status) &&
		track.URI != "" && track.URI == m.state.Track.URI
	mark := "·"
	if focused {
		mark = "›"
	}
	if playing {
		mark = "▶"
	}
	title := m.guidedTrackTitle(track)
	artist := playerText(track.Artist)
	duration := ""
	if track.DurationMS > 0 {
		duration = playerElapsed(track.DurationMS)
	}
	durationWidth := max(4, lipgloss.Width(duration))
	if width < 30 {
		durationWidth, duration = 0, ""
	}
	prefix := fmt.Sprintf("%s %2d  ", mark, index+1)
	available := max(0, width-lipgloss.Width(prefix)-durationWidth-2)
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
	timeCell := playerPad(duration, durationWidth)
	if focused {
		return playerRow{text: prefix + nameCell + " " + artistCell + timeCell, style: p.selected}
	}
	if playing {
		return playerRow{text: prefix + nameCell + " " + artistCell + timeCell, style: styles.accent}
	}
	return playerRow{text: p.dim.Render(prefix) + p.surface.Render(nameCell+" ") + styles.muted.Render(artistCell) +
		p.dim.Render(timeCell), painted: true}
}

func (m *playerModel) guidedTrackTitle(track playerTrack) string {
	if name := playerText(track.Title); name != "" {
		return name
	}
	return m.text("Unknown track", "Pista desconocida")
}

// guidedQueueContext es el bloque CONTEXTO de la columna: la lista que Soloist
// informa y la cantidad de pistas próximas que están disponibles.
func (m *playerModel) guidedQueueContext(styles playerStyles) []playerRow {
	context := []playerRow{{text: m.text("CONTEXT", "CONTEXTO"), style: styles.guided.dim}}
	if name := playerText(m.state.PlaylistContext); name != "" {
		context = append(context, playerRow{text: name, style: styles.muted})
	}
	return append(context, playerRow{text: fmt.Sprintf(m.text("Upcoming: %d", "Próximas: %d"), len(m.state.Queue)), style: styles.muted})
}
