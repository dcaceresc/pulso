package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// La vista guiada reproduce el reparto del artboard con datos reales del
// asistente: un navegador de 27 columnas con los pasos requeridos y el catálogo
// opcional, y una tarea a su derecha. En el preset estrecho el navegador se
// sustituye por una sola línea de orientación; en terminales muy pequeñas no se
// dibuja ninguno de los dos y se conserva la prioridad de siempre (S1, S3).

const (
	setupNavWidth        = 27
	setupSplitMinWidth   = 95
	setupSplitMinHeight  = 22
	setupNarrowMinWidth  = 60
	setupNarrowMinHeight = 22
)

type setupLayoutMode uint8

const (
	setupLayoutTiny setupLayoutMode = iota
	setupLayoutNarrow
	setupLayoutSplit
)

// setupLayout elige el reparto por dimensiones reales de la terminal. El ancho
// mínimo del reparto parte del límite lateral que ya usaba el asistente (95) y
// exige el alto del preset del artboard (22); por debajo queda el resumen
// estrecho y, si tampoco cabe una fila de orientación, la vista pequeña.
func (m *setupModel) setupLayout() setupLayoutMode {
	switch {
	case m.width >= setupSplitMinWidth && m.height >= setupSplitMinHeight:
		return setupLayoutSplit
	case m.width >= setupNarrowMinWidth && m.height >= setupNarrowMinHeight:
		return setupLayoutNarrow
	default:
		return setupLayoutTiny
	}
}

// guidedWidth es el ancho útil de la región de tarea. En el reparto se
// descuentan el navegador, su separador y los márgenes; en estrecho solo quedan
// los dos márgenes de una celda.
func (m *setupModel) guidedWidth(mode setupLayoutMode) int {
	if mode == setupLayoutSplit {
		return max(1, m.width-setupNavWidth-5)
	}
	return max(1, m.width-2)
}

type setupStepState uint8

const (
	setupStepPending setupStepState = iota
	setupStepCurrent
	setupStepDone
	setupStepSkipped
)

type setupNavStep struct {
	label string
	state setupStepState
}

type setupNavigator struct {
	required     []setupNavStep
	optional     []setupNavStep
	requiredDone int
	current      int
	checking     bool
}

// setupNav deriva el estado de cada paso de las fases y del último estado
// confirmado. No guarda progreso propio ni añade pasos: el catálogo solo existe
// cuando el servicio ofrece autorización (S1).
func (m *setupModel) setupNav() setupNavigator {
	labels := []string{
		m.text("Install", "Instalar"),
		m.text("Key", "Clave"),
		m.text("Pair", "Vincular"),
	}
	done := min(3, max(0, int(m.progress)))
	current := -1
	switch m.phase {
	case setupChecking, setupCheckFailed, setupConfirmInstall, setupInstalling, setupInstallFailed:
		current = 0
	case setupEnterKey, setupStartFailed, setupStarting:
		current = 1
	case setupPairing, setupPairingChecking, setupPairingStopped, setupPairingDetail, setupRestoringSpotify:
		current = 2
	case setupSpotify:
		current = 3
	}
	// Una fase automática puede conservar un estado confirmado por delante de la
	// etapa que se está mostrando; el paso ya hecho no vuelve a ser el actual.
	if current >= 0 && current < 3 && current < done {
		current = -1
	}
	checking := false
	switch m.phase {
	case setupChecking, setupPairingChecking, setupRestoringSpotify:
		// Comprobar o restaurar no es estar listo: el resumen lo dice mientras
		// la inspección automática está en curso.
		checking = true
	}
	nav := setupNavigator{requiredDone: done, current: current, checking: checking}
	for i, label := range labels {
		state := setupStepPending
		switch {
		case i < done:
			state = setupStepDone
		case i == current:
			state = setupStepCurrent
		}
		nav.required = append(nav.required, setupNavStep{label: label, state: state})
	}
	if m.service.Authorize != nil {
		state := setupStepPending
		switch {
		case m.phase == setupSpotify:
			state = setupStepCurrent
		case m.spotifyDone && m.spotifyAPI != nil:
			state = setupStepDone
		case m.spotifyDone:
			state = setupStepSkipped
		}
		nav.optional = append(nav.optional, setupNavStep{label: m.text("Catalog", "Catálogo"), state: state})
	}
	return nav
}

func (m *setupModel) setupStepWord(state setupStepState) string {
	switch state {
	case setupStepDone:
		return m.text("done", "hecho")
	case setupStepCurrent:
		return m.text("now", "ahora")
	case setupStepSkipped:
		return m.text("skipped", "omitido")
	default:
		return m.text("pending", "pendiente")
	}
}

func (m *setupModel) setupStepMarker(state setupStepState) string {
	switch state {
	case setupStepDone:
		return "✓"
	case setupStepSkipped:
		return "–"
	case setupStepCurrent:
		return "▸"
	default:
		return "○"
	}
}

// setupStepStyle elige el color del marcador, la etiqueta y el estado. El
// marcador nunca sustituye a la palabra: el estado se lee también sin color.
func (m *setupModel) setupStepStyle(state setupStepState) guidedStyle {
	switch state {
	case setupStepDone:
		return m.guidedColors().ok
	case setupStepCurrent:
		return m.guidedColors().focus
	default:
		return m.guidedColors().dim
	}
}

func (m *setupModel) setupNavRow(step setupNavStep) string {
	marker := m.setupStepMarker(step.state)
	word := m.setupStepWord(step.state)
	left := "  " + marker + " " + step.label
	gap := max(1, setupNavWidth-lipgloss.Width(left)-lipgloss.Width(word))
	labelStyle := m.guidedColors().muted
	if step.state == setupStepCurrent {
		labelStyle = m.guidedColors().focus
	}
	return m.guidedSpace(2) + m.setupStepStyle(step.state).Render(marker) + m.guidedSpace(1) +
		labelStyle.Render(step.label) + m.guidedSpace(gap) +
		m.setupStepStyle(step.state).Render(word)
}

func (m *setupModel) setupNavRows(nav setupNavigator) []string {
	muted, focus := m.guidedColors().muted, m.guidedColors().focus
	rows := []string{
		focus.Render(m.text("SETUP", "CONFIGURACIÓN")),
		m.guidedColors().dim.Render(m.text("This session's path", "Ruta de esta sesión")),
		"",
		muted.Render(m.text("REQUIRED", "REQUERIDO")),
		m.guidedColors().line.Render(strings.Repeat("─", lipgloss.Width(m.text("REQUIRED", "REQUERIDO")))),
	}
	for _, step := range nav.required {
		rows = append(rows, m.setupNavRow(step))
	}
	if len(nav.optional) > 0 {
		optional := m.text("OPTIONAL", "OPCIONAL")
		rows = append(rows, "", muted.Render(optional),
			m.guidedColors().line.Render(strings.Repeat("─", lipgloss.Width(optional))))
		for _, step := range nav.optional {
			rows = append(rows, m.setupNavRow(step))
		}
	}
	rows = append(rows, "", m.guidedColors().line.Render(strings.Repeat("─", setupNavWidth-2)),
		muted.Render(fmt.Sprintf(m.text("Required %d/3", "Requerido %d/3"), nav.requiredDone)))
	if len(nav.optional) > 0 {
		rows = append(rows, muted.Render(fmt.Sprintf(m.text("Optional %d", "Opcional %d"), len(nav.optional))))
	}
	return rows
}

// guidedSummary compone la única línea de orientación del preset estrecho.
func (m *setupModel) guidedSummary(nav setupNavigator) string {
	p := m.guidedColors()
	parts := []string{p.muted.Render(fmt.Sprintf(m.text("Required %d/3", "Requerido %d/3"), nav.requiredDone))}
	join := func() string { return strings.Join(parts, p.dim.Render(" · ")) }
	optional := ""
	if len(nav.optional) > 0 {
		switch nav.optional[0].state {
		case setupStepSkipped:
			optional = m.text("catalog skipped", "catálogo omitido")
		case setupStepDone:
			optional = m.text("catalog ready", "catálogo listo")
		}
	}
	if nav.checking {
		parts = append(parts, p.focus.Render(m.text("checking", "comprobando")))
		if optional != "" {
			parts = append(parts, p.dim.Render(optional))
		} else if len(nav.optional) > 0 {
			parts = append(parts, p.dim.Render(m.text("optional: catalog", "opcional: catálogo")))
		}
		return join()
	}
	switch {
	case nav.current >= 0 && nav.current < 3:
		parts = append(parts, p.focus.Render(m.text("now: ", "ahora: ")+nav.required[nav.current].label))
		if m.phase == setupPairingDetail {
			parts = append(parts, p.warn.Render(m.text("diagnosis open", "diagnóstico abierto")))
			return join()
		}
		if optional != "" {
			parts = append(parts, p.dim.Render(optional))
		} else if len(nav.optional) > 0 {
			parts = append(parts, p.dim.Render(m.text("optional: catalog", "opcional: catálogo")))
		}
	case m.phase == setupCheckFailed:
		parts = append(parts, p.bad.Render(m.text("retry needed", "reintento necesario")))
	case nav.current == 3:
		catalog := m.text("Catalog (optional)", "Catálogo (opcional)")
		switch m.spotify {
		case setupSpotifyPending:
			catalog = m.text("Catalog (pending)", "Catálogo (pendiente)")
		case setupSpotifyFailed:
			catalog = m.text("Catalog (retry needed)", "Catálogo (reintento necesario)")
		}
		parts = append(parts, p.focus.Render(m.text("now: ", "ahora: ")+catalog))
	default:
		if optional != "" {
			parts = append(parts, p.dim.Render(optional))
		}
		parts = append(parts, p.ok.Render(m.text("ready", "listo")))
	}
	return join()
}

type guidedStyle struct {
	fg, bg string
	bold   bool
}

func (s guidedStyle) Bold(bold bool) guidedStyle {
	s.bold = bold
	return s
}

func (s guidedStyle) Render(value string) string {
	if value == "" {
		return ""
	}
	if lipgloss.ColorProfile() != termenv.TrueColor {
		return lipgloss.NewStyle().Bold(s.bold).
			Foreground(lipgloss.Color(s.fg)).Background(lipgloss.Color(s.bg)).Render(value)
	}
	// La conversión flotante de termenv puede restar uno a un canal RGB.
	// Conserva los valores exactos del artboard en terminales TrueColor.
	rgb := func(hex string) string {
		n, _ := strconv.ParseUint(hex[1:], 16, 24)
		return fmt.Sprintf("%d;%d;%d", n>>16, n>>8&255, n&255)
	}
	bold := ""
	if s.bold {
		bold = "1;"
	}
	return "\x1b[" + bold + "38;2;" + rgb(s.fg) + ";48;2;" + rgb(s.bg) + "m" + value + "\x1b[0m"
}

type guidedPalette struct {
	text, muted, dim, line, focus, key, ok, warn, bad, inverse guidedStyle
}

// guidedThemePalette es la única fuente de los valores del artboard por tema
// (S2): el asistente y el reproductor guiado la consumen para que superficie,
// texto, reglas, acentos y estados coincidan en standard, dark y light.
type guidedThemePalette struct {
	bg, text, muted, dim, line, accent, binding, ink, ok, warn, bad string
}

// guidedThemeColors traduce el tema elegido a los valores exactos del
// artboard: standard y dark comparten la superficie oscura y light usa la
// clara; los acentos y estados cambian con cada tema.
func guidedThemeColors(theme string) guidedThemePalette {
	c := guidedThemePalette{
		bg: "#111720", text: "#e7eef8", muted: "#98a5b8", dim: "#7b8a9f", line: "#344052",
		accent: "#62d6ee", binding: "#a4ecfa", ink: "#04171f",
		ok: "#7ed9a0", warn: "#e8c56f", bad: "#ef8f8f",
	}
	switch theme {
	case "dark":
		c.accent, c.binding, c.ink, c.bad = "#60a5fa", "#bfdbfe", "#101827", "#fca5a5"
	case "light":
		c.bg, c.text, c.muted, c.dim, c.line = "#f8fafc", "#111827", "#4b5563", "#526276", "#94a3b8"
		c.accent, c.binding, c.ink, c.ok, c.warn, c.bad =
			"#1d4ed8", "#1e40af", "#ffffff", "#166534", "#854d0e", "#b91c1c"
	}
	return c
}

// La superficie guiada tiene fondo explícito; el estándar no depende del color
// de fondo del emulador. Los valores salen de la paleta compartida por tema.
func (m *setupModel) guidedColors() guidedPalette {
	c := guidedThemeColors(m.preferences.Theme)
	style := func(color string) guidedStyle { return guidedStyle{fg: color, bg: c.bg} }
	return guidedPalette{
		text: style(c.text), muted: style(c.muted), dim: style(c.dim), line: style(c.line),
		focus: style(c.accent).Bold(true), key: style(c.binding).Bold(true),
		ok: style(c.ok), warn: style(c.warn), bad: style(c.bad),
		inverse: guidedStyle{fg: c.ink, bg: c.accent},
	}
}

func (m *setupModel) guidedSpace(width int) string {
	return m.guidedColors().text.Render(strings.Repeat(" ", max(0, width)))
}

func (m *setupModel) guidedFill(row string, width int) string {
	if used := lipgloss.Width(row); used <= width {
		return row + m.guidedSpace(width-used)
	}
	return playerFit(row, width)
}

func guidedSpread(left, right string, width int) string {
	return left + strings.Repeat(" ", max(1, width-lipgloss.Width(left)-lipgloss.Width(right))) + right
}

func (m *setupModel) guidedBar() string {
	inverse := m.guidedColors().inverse
	left, right := " Pulso", m.text("setup", "configuración")+" "
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	return inverse.Bold(true).Render(left) + inverse.Render(strings.Repeat(" ", gap)+right)
}

func (m *setupModel) guidedFooter() string {
	exit := " " + m.text("Esc: quit", "Esc: salir")
	settings := strings.Join(m.preferenceHints(m.width), " · ") + " "
	if lipgloss.Width(exit)+lipgloss.Width(settings) >= m.width {
		settings = m.text("F2: language · F3: theme", "F2: idioma · F3: tema") + " "
	}
	return m.guidedColors().muted.Render(guidedSpread(exit, settings, m.width))
}

// guidedGeometry reserva la franja, el pie y las reglas antes de ajustar la
// tarea. El diagnóstico usa exactamente estas mismas dimensiones al aceptar a.
func (m *setupModel) guidedGeometry(mode setupLayoutMode) (width, body int) {
	body = m.height - 3
	if mode == setupLayoutNarrow {
		body -= 2
	}
	return m.guidedWidth(mode), body
}

func (m *setupModel) guidedView() string {
	mode := m.setupLayout()
	width, body := m.guidedGeometry(mode)
	screen := m.screen()
	if catalogPhase(m.phase) {
		screen = m.catalogScreen()
	}
	var work []string
	if m.phase == setupPairingDetail {
		work, _ = m.guidedDetailPlan(screen, width, body)
	} else {
		work, _ = m.guidedTask(screen, width).fit(body)
	}
	p := m.guidedColors()
	rule := p.line.Render(strings.Repeat("─", m.width))
	rows := []string{m.guidedBar()}
	nav := m.setupNav()
	var side []string
	if mode == setupLayoutSplit {
		side = m.setupNavRows(nav)
	} else {
		rows = append(rows, m.guidedSpace(1)+m.guidedFill(m.guidedSummary(nav), width)+m.guidedSpace(1), rule)
	}
	for i := 0; i < body; i++ {
		row := ""
		if i < len(work) {
			row = work[i]
		}
		row = m.guidedSpace(1) + m.guidedFill(row, width) + m.guidedSpace(1)
		if mode == setupLayoutSplit {
			left := ""
			if i < len(side) {
				left = side[i]
			}
			row = m.guidedFill(left, setupNavWidth) + m.guidedSpace(1) + p.line.Render("│") + m.guidedSpace(1) + row
		}
		rows = append(rows, row)
	}
	return strings.Join(append(rows, rule, m.guidedFooter()), "\n")
}
