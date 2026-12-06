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

// guidedPlaybackRows es el alto de la franja de reproducción del catálogo: una
// fila por cada fila de la ranura compacta. La franja sustituye al recuadro alto
// del artboard, así que la carátula real de 7×4 manda la geometría.
const guidedPlaybackRows = playerArtCompactRows

// La franja no dibuja marco exterior: deja la primera celda de la carátula en
// coverSixelColumn y separa la imagen de los metadatos con el mismo hueco del
// artboard.
const (
	guidedStripIndent = coverSixelColumn - 1
	guidedStripGap    = 2
)

// guidedPlayback dibuja la franja compacta del catálogo sin recuadro: cuatro
// filas alineadas con la carátula, el estado con sus modos y dispositivo, el
// título, el artista y el álbum, y el progreso real. La primera celda de la
// imagen sigue en coverSixelColumn, la coordenada que usa coverSixelFrame.
func (m *playerModel) guidedPlayback(styles playerStyles, width int) []string {
	w := width
	p := styles.guided
	slot := playerSceneArtSlot(w, m.height)
	live := m.playerBoxCondition() == playerBoxLive
	var art []string
	var colored bool
	if live {
		art, colored = m.playerCoverFallback(slot)
	}
	textColumn := guidedStripIndent
	if live {
		textColumn += slot.columns + guidedStripGap
	}
	textWidth := max(0, w-textColumn)
	title, artist, album := m.playerBoxText()
	statusLine, reflow := m.guidedStripStatus(styles, textWidth)
	const identityGap = " · "
	sharedWidth := textWidth - lipgloss.Width(identityGap)
	titleWidth := textWidth
	// Reserva primero parte de la fila para el artista, sin quitarle al título
	// más de la mitad del espacio compartido si ambos nombres son largos.
	if artist != "" && sharedWidth >= 2 {
		titleWidth = sharedWidth - min(lipgloss.Width(artist), sharedWidth/2)
	}
	visibleTitle := playerEllipsis(title, titleWidth)
	identity := styles.accent.Render(visibleTitle)
	if room := sharedWidth - lipgloss.Width(visibleTitle); artist != "" && room > 0 {
		identity += styles.muted.Render(identityGap + playerEllipsis(artist, room))
	}
	// El dispositivo y, si tampoco cabe, los modos bajan a la fila del álbum:
	// la franja conserva el estado y la identidad antes que el resto.
	details := album
	if reflow != "" {
		if details != "" {
			details += reflow
		} else {
			details = strings.TrimPrefix(reflow, " · ")
		}
	}
	progress := ""
	if live {
		progress = m.guidedStripProgress(styles, textWidth)
	}
	lines := []string{statusLine, identity, styles.muted.Render(playerEllipsis(details, textWidth)), progress}
	rows := make([]string, 0, guidedPlaybackRows)
	for i := 0; i < guidedPlaybackRows; i++ {
		left := p.surface.Render(strings.Repeat(" ", guidedStripIndent))
		if live {
			cell := p.surface.Render(strings.Repeat(" ", slot.columns))
			if i < len(art) {
				cell = art[i]
				if !colored {
					cell = p.dim.Render(cell)
				}
			}
			left += cell + p.surface.Render(strings.Repeat(" ", guidedStripGap))
		}
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		line = playerFit(line, textWidth)
		pad := max(0, w-lipgloss.Width(left)-lipgloss.Width(line))
		rows = append(rows, left+line+p.surface.Render(strings.Repeat(" ", pad)))
	}
	return rows
}

// guidedStripStatus compone la fila de estado y decide qué segmento baja de
// fila cuando la franja es estrecha. El dispositivo cede antes que los modos y
// los modos antes que el estado real.
func (m *playerModel) guidedStripStatus(styles playerStyles, width int) (string, string) {
	status, tone := m.guidedPlaybackStatus(styles)
	label := styles.guided.dim.Render(m.text("NOW PLAYING", "AHORA"))
	base := label + styles.guided.surface.Render("  ") + tone.Render("● "+status)
	if m.playerBoxCondition() != playerBoxLive {
		return base, ""
	}
	modes := "⇄ " + m.shuffleMode() + " · ↻ " + m.repeatMode()
	device := playerRemoteDevice(m.state.Device)
	baseWidth := lipgloss.Width(label) + 2 + lipgloss.Width("● "+status)
	extras := modes
	if device != "" {
		extras += " · " + device
	}
	if baseWidth+2+lipgloss.Width(extras) <= width {
		return base + styles.guided.dim.Render("  "+extras), ""
	}
	if baseWidth+2+lipgloss.Width(modes) <= width {
		reflow := ""
		if device != "" {
			reflow = " · " + device
		}
		return base + styles.guided.dim.Render("  "+modes), reflow
	}
	reflow := " · " + modes
	if device != "" {
		reflow += " · " + device
	}
	return base, reflow
}

// guidedProgress dibuja el progreso del panel local con el ancho de siempre.
func (m *playerModel) guidedProgress(styles playerStyles) string {
	return m.guidedProgressAt(styles, m.width-10)
}

// guidedStripProgress reserva el ancho que deja la carátula en la franja y las
// dos separaciones de la barra, sin cambiar el progreso del panel local.
func (m *playerModel) guidedStripProgress(styles playerStyles, width int) string {
	return m.guidedProgressAt(styles, width-4)
}

func (m *playerModel) guidedProgressAt(styles playerStyles, available int) string {
	p := styles.guided
	pos, duration := m.playhead(), m.state.Track.DurationMS
	times := playerTime(pos, duration)
	volume := fmt.Sprintf(m.text("Volume %d%%", "Volumen %d%%"), playerVolume(m.state.Volume))
	limit := 34
	if m.guidedNarrow() {
		limit = 22
	}
	bar := playerBar(pos, duration, min(limit, available-lipgloss.Width(times)-lipgloss.Width(volume)))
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
