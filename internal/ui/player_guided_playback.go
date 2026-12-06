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

// guidedConnectionIndicator es el indicador compacto del extremo derecho de la
// primera fila de la franja (S3): describe la conexión de la reproducción
// (Soloist ↔ dispositivo), no la disponibilidad del catálogo. Es verde con la
// sesión viva, haya o no fuente del catálogo —de eso avisa la llamada de
// conexión de la biblioteca—; con la sesión cargando o caída, el estado
// negativo es explícito y usa el rol de aviso. El dispositivo solo acompaña al
// estado conectado y se omite cuando Soloist no lo nombra.
func (m *playerModel) guidedConnectionIndicator(styles playerStyles) string {
	if m.playerBoxCondition() == playerBoxLive {
		label := m.text("Connected", "Conectado")
		if device := playerRemoteDevice(m.state.Device); device != "" {
			label += " | " + device
		}
		return styles.guided.success.Render("● " + label)
	}
	if m.playerBoxCondition() == playerBoxLoading {
		return styles.guided.warning.Render("● " + m.text("Loading", "Cargando"))
	}
	return styles.guided.warning.Render("● " + m.text("Disconnected", "Sin conexión"))
}

// guidedStripStatus compone la primera fila de la franja: el estado real a la
// izquierda, el volumen junto a los modos y el indicador de conexión al extremo
// derecho (S3, S5). Cuando la franja es estrecha los modos ceden primero su
// hueco a la fila del álbum y el volumen después; el estado y el indicador
// nunca desaparecen y la fila no desborda.
func (m *playerModel) guidedStripStatus(styles playerStyles, width int) (string, string) {
	status, tone := m.guidedPlaybackStatus(styles)
	base := tone.Render("● " + status)
	baseWidth := lipgloss.Width("● " + status)
	indicator := m.guidedConnectionIndicator(styles)
	indicatorWidth := lipgloss.Width(indicator)
	compose := func(left string, leftWidth int) string {
		return left + strings.Repeat(" ", max(1, width-leftWidth-indicatorWidth)) + indicator
	}
	if m.playerBoxCondition() != playerBoxLive {
		// Sin sesión viva la franja no anuncia modos ni volumen: solo el estado
		// real y el indicador honesto.
		return compose(base, baseWidth), ""
	}
	modes := "⇄ " + m.shuffleMode() + " · ↻ " + m.repeatMode()
	volumeWord := fmt.Sprintf(m.text("Volume %d%%", "Volumen %d%%"), playerVolume(m.state.Volume))
	volumeStyle := styles.guided.dim
	if m.volumeHighlighted() {
		volumeStyle = styles.accent
	}
	fits := func(withModes, withVolume bool) (string, int, bool) {
		left := base
		leftWidth := baseWidth
		if withModes {
			left += styles.guided.surface.Render("  ") + styles.guided.dim.Render(modes)
			leftWidth += 2 + lipgloss.Width(modes)
		}
		if withVolume {
			left += styles.guided.surface.Render("  ") + volumeStyle.Render(volumeWord)
			leftWidth += 2 + lipgloss.Width(volumeWord)
		}
		if leftWidth+1+indicatorWidth > width {
			return "", 0, false
		}
		return compose(left, leftWidth), leftWidth, true
	}
	if line, _, ok := fits(true, true); ok {
		return line, ""
	}
	if line, _, ok := fits(false, true); ok {
		return line, " · " + modes
	}
	if line, _, ok := fits(false, false); ok {
		return line, " · " + modes + " · " + volumeWord
	}
	// Sin sitio ni para el estado y el indicador: el indicador se recorta antes
	// que desaparecer el estado real de la fila.
	trimmed := playerEllipsis(indicator, max(0, width-baseWidth-1))
	gap := strings.Repeat(" ", max(1, width-baseWidth-lipgloss.Width(trimmed)))
	return base + gap + trimmed, " · " + modes + " · " + volumeWord
}

// guidedStripProgress llena la última fila de la franja con el tiempo y la
// barra estirada hasta la última celda útil (S5): sin tope de 34/22 ni hueco
// reservado, porque el volumen ya vive junto a los modos.
func (m *playerModel) guidedStripProgress(styles playerStyles, width int) string {
	p := styles.guided
	pos, duration := m.playhead(), m.state.Track.DurationMS
	times := p.surface.Bold(true).Render(playerTime(pos, duration))
	bar := playerBar(pos, duration, width-lipgloss.Width(playerTime(pos, duration))-2)
	line := times + p.surface.Render("  ")
	if bar != "" {
		cursor := strings.Index(bar, "─")
		if cursor < 0 {
			cursor = len(bar)
		}
		line += styles.accent.Render(bar[:cursor]) + p.dim.Render(bar[cursor:])
	}
	return line
}
