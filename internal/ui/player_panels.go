package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

const pulsoVersion = "0.2.1"

// Version devuelve la versión que comparten el reproductor y la CLI.
func Version() string { return "v" + pulsoVersion }

const (
	workspaceSearchRows   = 3
	workspacePlaybackRows = guidedPlaybackRows + 2
	workspaceMinBody      = 6
)

func workspaceLibraryWidth(width int) int {
	return min(34, max(31, width/3))
}

func (m *playerModel) workspaceView(styles playerStyles) string {
	styles = guidedPlayerStyles(styles, m.preferences.Theme)
	w, h := m.width, m.height
	rows := []string{styles.banner.Render(playerSpread("Pulso", m.guidedZone(), w))}
	rows = append(rows, m.workspaceBox(w, workspaceSearchRows, m.text("[1] Search", "[1] Búsqueda"), playerFocusSearch, styles,
		[]playerRow{m.guidedSearch(styles, w-4)})...)

	confirmation := guidedConfirmationRows(m.saveTo.phase, m.removePrompt(), w)
	body := h - len(rows) - workspacePlaybackRows - 1 - len(confirmation)
	leftWidth := workspaceLibraryWidth(w)
	rightWidth := w - leftWidth - 1
	interior := rightWidth - 2
	playlists := m.libraryRows(styles, leftWidth-2)
	var notice []playerRow
	_, playlistOverflow := playerZoneState(playlists, leftWidth-2)
	_, contentOverflow := playerZoneState(m.guidedTableRows(interior, styles, body-2), interior)
	notice = append(notice, playerSentenceRows(append(playlistOverflow, contentOverflow...), w)...)
	if m.library.authURL != "" && m.library.canAuthorize() {
		notice = append(notice, playerRow{text: playerFit(m.library.authURL, 45), style: styles.muted})
	}
	notice = notice[:min(len(notice), max(0, min(guidedNoticeRows, body-workspaceMinBody)))]
	body -= len(notice)
	room := body - 2
	content, _ := playerZoneState(m.guidedTableRows(interior, styles, room), interior)
	if m.saveTo.phase == saveIdle && !m.search.active && m.collection.kind == 0 && !m.library.open() {
		context := m.guidedQueueContext(styles)
		if len(context) < room {
			content, _ = playerZoneState(m.guidedTableRows(interior, styles, room-len(context)), interior)
			content = append(content, context...)
		}
	}
	title := m.guidedTrackHeading(styles).text
	if m.saveTo.phase == saveIdle && !m.search.active && m.collection.kind == 0 && !m.library.open() {
		title = m.text("QUEUE", "COLA")
	}
	right := m.workspaceBox(rightWidth, body, m.text("[4] Content · ", "[4] Contenido · ")+title, playerFocusTable, styles, content)

	libraryHeight := min(8, max(3, body-3))
	left := m.workspaceBox(leftWidth, libraryHeight, m.text("[2] Library", "[2] Biblioteca"), playerFocusCollection, styles,
		m.collectionMenuRows(styles, libraryHeight-2))

	playlistHeight := body - libraryHeight
	playlists, _ = playerZoneState(playlists, leftWidth-2)
	playlists = playerLibraryViewport(playlists, m.library.sidebarSelected, playlistHeight-2)
	playlistTitle := m.text("[3] Playlists", "[3] Listas de reproducción")
	left = append(left, m.workspaceBox(leftWidth, playlistHeight, playlistTitle, playerFocusSidebar, styles, playlists)...)
	for i := range right {
		rows = append(rows, left[i]+" "+right[i])
	}
	for _, row := range append(notice, confirmation...) {
		rows = append(rows, guidedPlayerCell(row, w, styles))
	}

	heading, reflow := m.guidedStripStatus(styles, w-5)
	play := m.guidedPlayback(styles, w-2, reflow)
	playback := make([]playerRow, 0, len(play))
	for _, line := range play {
		playback = append(playback, playerRow{text: line, painted: true})
	}
	artTop := len(rows) + 1
	box := m.workspaceBox(w, workspacePlaybackRows, "", playerFocusPlayback, styles, playback)
	edge := m.zoneEdge(playerFocusPlayback, styles)
	box[0] = edge.Render("┌─ ") + playerPad(heading, w-5) + edge.Render(" ┐")
	rows = append(rows, box...)
	rows = append(rows, m.workspaceLegend(styles))
	rows[len(rows)-1] = m.coverGraphicFrame(rows, artTop, coverGraphicColumn+1)
	if toast := m.playerNoticeText(); toast != "" {
		overlayWorkspaceToast(rows, w, styles, toast)
	}
	return strings.Join(rows, "\n")
}

// overlayWorkspaceToast compone solo las primeras filas y deja intacta la carátula gráfica.
func overlayWorkspaceToast(rows []string, width int, styles playerStyles, message string) {
	lines := playerWrap(message, min(108, width-8))
	if len(lines) > 2 {
		lines = lines[:2]
		lines[1] = playerEllipsis(lines[1]+"…", min(108, width-8))
	}
	toast := styles.accent.Padding(0, 1).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.accent.GetForeground()).
		Render(strings.Join(lines, "\n"))
	const top = 1
	height := top + lipgloss.Height(toast)
	compositor := lipgloss.NewCompositor(
		lipgloss.NewLayer(strings.Join(rows[:height], "\n")),
		lipgloss.NewLayer(toast).X(width-lipgloss.Width(toast)-2).Y(top).Z(1),
	)
	for i, row := range strings.Split(compositor.Render(), "\n") {
		rows[i] = playerPad(row, width)
	}
}

func (m *playerModel) workspaceBox(width, height int, title string, panel playerPanel, styles playerStyles, content []playerRow) []string {
	return renderPanelBox(width, height, title, m.zoneEdge(panel, styles), styles, content)
}

func renderPanelBox(width, height int, title string, edge lipgloss.Style, styles playerStyles, content []playerRow) []string {
	inner := width - 2
	label := "─ " + playerEllipsis(title, inner-3) + " "

	lines := make([]string, 0, height)
	lines = append(lines, edge.Render("┌"+playerFit(label+strings.Repeat("─", inner), inner)+"┐"))
	for i := 0; i < height-2; i++ {
		lines = append(lines, edge.Render("│")+guidedPlayerCell(playerRowAt(content, i), inner, styles)+edge.Render("│"))
	}
	lines = append(lines, edge.Render("└"+strings.Repeat("─", inner)+"┘"))
	return lines
}

func (m *playerModel) workspaceLegend(styles playerStyles) string {
	if m.focus == playerFocusSearch {
		return m.playerLegend(styles, []string{
			m.text("Search: <Enter>", "Buscar: <Enter>"),
			m.text("Back: <Esc>", "Volver: <Esc>"),
			m.text("Quit: <Ctrl+C>", "Salir: <Ctrl+C>"),
		})
	}
	if m.saveTo.phase != saveIdle {
		return m.playerLegend(styles, []string{
			m.text("Close: <Esc>", "Cerrar: <Esc>"),
			m.text("Help: ?", "Ayuda: ?"),
			m.text("Quit: q", "Salir: q"),
		})
	}
	items := make([]string, 0, 5)
	if m.playerBoxCondition() == playerBoxLive {
		action := m.text("Play: <Space>", "Reproducir: <Espacio>")
		if playerPlaying(m.state.Status) {
			action = m.text("Pause: <Space>", "Pausa: <Espacio>")
		}
		items = append(items, action)
	}
	items = append(items,
		m.text("Open: <Enter>", "Abrir: <Enter>"),
		settingsHint(m.preferences),
		m.text("Move: <↑↓>", "Mover: <↑↓>"),
		m.text("Help: ?", "Ayuda: ?"),
		m.text("Quit: q", "Salir: q"),
	)
	return m.playerLegend(styles, items)
}
