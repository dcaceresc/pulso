package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// Solo se deja la ranura vacía cuando Sixel puede codificarla. Los dos
// compositores conservan los mismos respaldos de bloques e iniciales.
func (m *playerModel) playerCoverFallback(slot artSlot) ([]string, bool) {
	if art, ok := m.coverGraphicArt(); ok {
		if _, ok := m.coverGraphicData(art); ok {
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
		return m.text("Playing", "Reproduciendo"), styles.accent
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
// coverGraphicColumn y separa la imagen de los metadatos con el mismo hueco del
// artboard.
const (
	guidedStripIndent = coverGraphicColumn - 1
	guidedStripGap    = 2
)

// guidedPlayback dibuja el interior con la carátula, la identidad y el progreso.
// El borde superior se compone por separado con el estado y los controles.
func (m *playerModel) guidedPlayback(styles playerStyles, width int, reflow string) []string {
	w := width
	p := styles.guided
	slot := playerSceneArtSlot(m.width, m.height)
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
	details := styles.muted.Render(playerEllipsis(album, textWidth))
	if reflow != "" {
		// Los controles desplazados conservan su color y tienen prioridad sobre el álbum.
		details = reflow
		if room := textWidth - lipgloss.Width(reflow) - 3; album != "" && room > 0 {
			details = styles.muted.Render(playerEllipsis(album, room)+" · ") + reflow
		}
	}
	progress := ""
	if live {
		progress = m.guidedStripProgress(styles, textWidth)
	}
	lines := []string{
		styles.accent.Render(playerEllipsis(title, textWidth)),
		styles.muted.Render(playerEllipsis(artist, textWidth)),
		details,
		progress,
	}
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
// (Soloist ↔ dispositivo), no la disponibilidad del catálogo. Usa el acento del tema con la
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
		return styles.accent.Render("● " + label)
	}
	if m.playerBoxCondition() == playerBoxLoading {
		return styles.guided.warning.Render("● " + m.text("Loading", "Cargando"))
	}
	return styles.guided.warning.Render("● " + m.text("Disconnected", "Sin conexión"))
}

// guidedStripStatus compone el borde superior con estado, modos, volumen y conexión.
// Si falta espacio, los modos y el volumen pasan a la fila del álbum.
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
	modeStyle := func(active bool) lipgloss.Style {
		if active {
			return styles.accent
		}
		return styles.guided.dim
	}
	modes := modeStyle(m.shuffleWanted()).Render(m.shuffleLabel()) +
		styles.guided.dim.Render(" · ") + modeStyle(m.repeatActive()).Render(m.repeatLabel())
	volume := modeStyle(m.volumeHighlighted()).Render(m.volumeLabel())
	for _, option := range []struct{ head, tail string }{
		{"  " + modes + "  " + volume, ""},
		{"  " + volume, modes},
	} {
		left := base + option.head
		if leftWidth := lipgloss.Width(left); leftWidth+1+indicatorWidth <= width {
			return compose(left, leftWidth), option.tail
		}
	}

	// En el ancho mínimo se abrevia el dispositivo para conservar el volumen.
	left := base + "  " + volume
	leftWidth := lipgloss.Width(left)
	trimmed := playerEllipsis(indicator, width-leftWidth-1)
	gap := strings.Repeat(" ", max(1, width-leftWidth-lipgloss.Width(trimmed)))
	return left + gap + trimmed, modes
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
