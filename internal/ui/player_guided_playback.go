package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Solo se deja la ranura vacía cuando Sixel puede codificarla. Los dos
// compositores conservan los mismos respaldos de bloques e iniciales.
func (m *playerModel) playerCoverFallback(slot artSlot) ([]string, bool) {
	if art, ok := m.coverSixelArt(); ok {
		if _, ok := m.coverSixelData(art); ok {
			return nil, false
		}
	}
	return m.playerBoxArtLines(slot)
}

func (m *playerModel) guidedPlaybackStatus(styles playerStyles) (string, lipgloss.Style) {
	switch m.playerBoxCondition() {
	case playerBoxLoading:
		return m.text("Loading", "Cargando"), styles.guided.warning
	case playerBoxDisconnected:
		return m.text("Disconnected", "Sin conexión"), styles.failure
	}
	switch strings.ToLower(playerText(m.state.Status)) {
	case "playing":
		return m.text("Playing", "Reproduciendo"), styles.guided.success
	case "paused":
		return m.text("Paused", "En pausa"), styles.guided.warning
	case "stopped":
		return m.text("Stopped", "Detenido"), styles.muted
	}
	return m.text("Connected", "Conectado"), styles.muted
}

// guidedPlaybackRows es el alto del bloque de reproducción guiado: borde
// superior, cuatro filas de metadatos y progreso, y borde inferior.
const guidedPlaybackRows = 7

// guidedPlayback dibuja la caja de reproducción del catálogo a todo el ancho
// y cerrada. La escena sin catálogo tiene su propia composición en
// player_guided_local.go.
func (m *playerModel) guidedPlayback(styles playerStyles, width int) []string {
	w := width
	p := styles.guided
	title, artist, album := m.playerBoxText()
	status, tone := m.guidedPlaybackStatus(styles)
	live := m.playerBoxCondition() == playerBoxLive
	label := m.text("NOW PLAYING", "AHORA")
	heading := "─ " + label + " "
	rows := []string{p.rule.Render("┌─ ") + styles.label.Render(label) + p.rule.Render(" "+strings.Repeat("─", w-2-lipgloss.Width(heading))+"┐")}
	slot := playerSceneArtSlot(w, m.height)
	var art []string
	var colored bool
	if live {
		art, colored = m.playerCoverFallback(slot)
	}
	// La primera celda de la ranura sigue en columna 4, justo bajo el borde:
	// coverSixelFrame usa esta misma coordenada para pintar al final del cuadro.
	statusLine := tone.Render("● " + status)
	if live {
		modes := " · ⇄ " + m.shuffleMode() + " · ↻ " + m.repeatMode()
		device := playerRemoteDevice(m.state.Device)
		if device != "" && m.guidedNarrow() {
			modes += " · " + device
		}
		statusLine += styles.muted.Render(playerEllipsis(modes, w-slot.columns-8-lipgloss.Width(statusLine)))
	}
	metadata := []string{styles.accent.Render(playerEllipsis(title, w-slot.columns-8)),
		styles.muted.Render(playerEllipsis(artist, w-slot.columns-8)),
		styles.muted.Render(playerEllipsis(album, w-slot.columns-8)), statusLine}
	bodyLine := func(text string) string {
		return p.rule.Render("│") + guidedPlayerCell(playerRow{text: text, painted: true}, w-2, styles) + p.rule.Render("│")
	}
	for i, text := range metadata {
		left := p.surface.Render("  ")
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
		rows = append(rows, bodyLine(left+text))
	}
	progress := ""
	if live {
		progress = p.surface.Render("  ") + m.guidedProgress(styles)
	}
	rows = append(rows, bodyLine(progress))
	rows = append(rows, p.rule.Render("└"+strings.Repeat("─", w-2)+"┘"))
	return rows
}

func (m *playerModel) guidedProgress(styles playerStyles) string {
	p := styles.guided
	pos, duration := m.playhead(), m.state.Track.DurationMS
	times := playerTime(pos, duration)
	volume := fmt.Sprintf(m.text("Volume %d%%", "Volumen %d%%"), playerVolume(m.state.Volume))
	limit := 34
	if m.guidedNarrow() {
		limit = 22
	}
	bar := playerBar(pos, duration, min(limit, m.width-10-lipgloss.Width(times)-lipgloss.Width(volume)))
	cursor := strings.Index(bar, "─")
	if cursor < 0 {
		cursor = len(bar)
	}
	volumeStyle := styles.muted
	if m.volumeHighlighted() {
		volumeStyle = styles.accent
	}
	line := p.surface.Bold(true).Render(times) + p.surface.Render("  ")
	if bar != "" {
		line += styles.accent.Render(bar[:cursor]) + p.dim.Render(bar[cursor:]) + p.surface.Render("  ")
	}
	return line + volumeStyle.Render(volume)
}
