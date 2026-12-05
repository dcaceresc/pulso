package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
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

// guidedFooterWidth es el ancho donde se reparten las teclas al pie.
func (m *setupModel) guidedFooterWidth(mode setupLayoutMode) int {
	if mode == setupLayoutSplit {
		return max(1, m.width)
	}
	return max(1, m.width-2)
}

// guidedBody es el alto reservado al cuerpo, sin el pie ni las reglas.
func (m *setupModel) guidedBody(mode setupLayoutMode, footerRows int) int {
	if mode == setupLayoutSplit {
		return max(0, m.height-1-footerRows)
	}
	return max(0, m.height-3-footerRows)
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

// setupFocusStyle conserva el foco en negrita y, fuera del tema estándar, usa
// el acento del tema. El tema estándar hereda el primer plano normal del
// terminal: su cian brillante sobre un fondo blanco no es contraste seguro.
func (m *setupModel) setupFocusStyle() lipgloss.Style {
	if m.preferences.Theme == "standard" {
		return lipgloss.NewStyle().Bold(true)
	}
	return lipgloss.NewStyle().Bold(true).Foreground(m.preferences.Palette().Accent)
}

func (m *setupModel) setupMutedStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(m.preferences.Palette().Muted)
}

func (m *setupModel) setupDoneStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "2", Dark: "10"})
}

func (m *setupModel) setupRule(width int) string {
	return m.setupMutedStyle().Render(strings.Repeat("─", max(0, width)))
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
func (m *setupModel) setupStepStyle(state setupStepState) lipgloss.Style {
	switch state {
	case setupStepDone:
		return m.setupDoneStyle()
	case setupStepCurrent:
		return m.setupFocusStyle()
	default:
		return m.setupMutedStyle()
	}
}

func (m *setupModel) setupNavRow(step setupNavStep) string {
	marker := m.setupStepMarker(step.state)
	word := m.setupStepWord(step.state)
	left := "  " + marker + " " + step.label
	gap := max(1, setupNavWidth-lipgloss.Width(left)-lipgloss.Width(word))
	labelStyle := m.setupMutedStyle()
	if step.state == setupStepCurrent {
		labelStyle = m.setupFocusStyle()
	}
	return "  " + m.setupStepStyle(step.state).Render(marker) + " " +
		labelStyle.Render(step.label) + strings.Repeat(" ", gap) +
		m.setupStepStyle(step.state).Render(word)
}

func (m *setupModel) setupNavRows(nav setupNavigator) []string {
	muted, focus := m.setupMutedStyle(), m.setupFocusStyle()
	rows := []string{
		focus.Render(m.text("SETUP", "CONFIGURACIÓN")),
		muted.Render(m.text("This session's path", "Ruta de esta sesión")),
		"",
		muted.Render(m.text("REQUIRED", "REQUERIDO")),
		muted.Render(strings.Repeat("─", lipgloss.Width(m.text("REQUIRED", "REQUERIDO")))),
	}
	for _, step := range nav.required {
		rows = append(rows, m.setupNavRow(step))
	}
	if len(nav.optional) > 0 {
		optional := m.text("OPTIONAL", "OPCIONAL")
		rows = append(rows, "", muted.Render(optional),
			muted.Render(strings.Repeat("─", lipgloss.Width(optional))))
		for _, step := range nav.optional {
			rows = append(rows, m.setupNavRow(step))
		}
	}
	rows = append(rows, "", muted.Render(strings.Repeat("─", setupNavWidth-2)),
		muted.Render(fmt.Sprintf(m.text("Required %d/3", "Requerido %d/3"), nav.requiredDone)))
	if len(nav.optional) > 0 {
		rows = append(rows, muted.Render(fmt.Sprintf(m.text("Optional %d", "Opcional %d"), len(nav.optional))))
	}
	return rows
}

// guidedSummary compone la única línea de orientación del preset estrecho.
func (m *setupModel) guidedSummary(nav setupNavigator) string {
	parts := []string{fmt.Sprintf(m.text("Required %d/3", "Requerido %d/3"), nav.requiredDone)}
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
		parts = append(parts, m.text("checking", "comprobando"))
		if optional != "" {
			parts = append(parts, optional)
		} else if len(nav.optional) > 0 {
			parts = append(parts, m.text("optional: catalog", "opcional: catálogo"))
		}
		return strings.Join(parts, " · ")
	}
	switch {
	case nav.current >= 0 && nav.current < 3:
		parts = append(parts, m.text("now: ", "ahora: ")+nav.required[nav.current].label)
		if m.phase == setupPairingDetail {
			parts = append(parts, m.text("diagnosis open", "diagnóstico abierto"))
			return strings.Join(parts, " · ")
		}
		if optional != "" {
			parts = append(parts, optional)
		} else if len(nav.optional) > 0 {
			parts = append(parts, m.text("optional: catalog", "opcional: catálogo"))
		}
	case m.phase == setupCheckFailed:
		parts = append(parts, m.text("retry needed", "reintento necesario"))
	case nav.current == 3:
		catalog := m.text("Catalog (optional)", "Catálogo (opcional)")
		switch m.spotify {
		case setupSpotifyPending:
			catalog = m.text("Catalog (pending)", "Catálogo (pendiente)")
		case setupSpotifyFailed:
			catalog = m.text("Catalog (retry needed)", "Catálogo (reintento necesario)")
		}
		parts = append(parts, m.text("now: ", "ahora: ")+catalog)
	default:
		if optional != "" {
			parts = append(parts, optional)
		}
		parts = append(parts, m.text("ready", "listo"))
	}
	return strings.Join(parts, " · ")
}

type guidedTask struct {
	heading string
	blocks  []assistantBlock
}

// guidedTask compone la tarea de la fase con sus prioridades de reserva. Las
// filas se dibujan sin sangría: el marco añade los márgenes de la región.
func (m *setupModel) guidedTask(screen setupScreen, width int, applyVisible bool) guidedTask {
	var task guidedTask
	add := func(rows []string, priority int) {
		if len(rows) > 0 {
			task.blocks = append(task.blocks, assistantBlock{variants: [][]string{rows}, priority: priority})
		}
	}
	addVariants := func(variants [][]string, priority, upgrade int) {
		if kept := assistantVariants(variants...); len(kept) > 0 {
			task.blocks = append(task.blocks, assistantBlock{variants: kept, priority: priority, upgrade: upgrade})
		}
	}
	wrap := func(text string) []string { return installWrap(text, width) }
	status := func() []string {
		rows := wrap(m.text("STATUS  ", "ESTADO  ") + screen.status)
		for i := range rows {
			rows[i] = setupLabel.Render(rows[i])
		}
		return rows
	}
	target := func() []string {
		if m.installTarget == "" {
			return nil
		}
		return installPathRows(m.text("Target: ", "Destino: "), m.installTarget, width)
	}
	link := func() []string {
		if screen.link == "" {
			return nil
		}
		return installWrap(screen.link, width)
	}
	notice := func() []string {
		return wrap(m.text("Enlarge the window to review and apply the rules.",
			"Amplía la ventana para revisar y aplicar las reglas."))
	}

	switch {
	case installPhase(m.phase):
		task.heading = m.installHeading()
		switch m.phase {
		case setupInstallFailed:
			add(wrap(screen.reason), 1)
			add(status(), 3)
			add(wrap(screen.action), 4)
			add(wrap(screen.advice), 5)
			add(target(), 6)
			add(link(), 6)
		case setupInstalling:
			add(status(), 1)
			add(wrap(screen.action), 2)
			add(target(), 3)
		default:
			addVariants(m.installOfferBlocks(screen, width, ""), 4, 4)
			add(target(), 6)
		}
	case m.phase == setupEnterKey || m.phase == setupStartFailed:
		task.heading = screen.heading
		add(status(), 5)
		add(wrap(screen.action), 4)
		add(wrap(screen.reason), 2)
		add(m.assistantKeyRows(width, ""), 1)
	case m.phase == setupStarting:
		task.heading = m.text("Starting Soloist", "Iniciando Soloist")
		add(status(), 1)
		add(wrap(screen.action), 2)
	case m.phase == setupPairingChecking:
		task.heading = screen.heading
		add(status(), 1)
		add(wrap(screen.action), 2)
	case m.phase == setupPairing || m.phase == setupPairingStopped:
		task.heading = screen.heading
		add(status(), 2)
		add(assistantLiteralRows(screen.device, width, ""), 1)
		add(wrap(screen.reason), 4)
		add(wrap(screen.action), 5)
		if screen.summary != "" {
			add([]string{playerFit(screen.summary, width)}, 6)
		}
	case m.phase == setupPairingDetail:
		task.heading = screen.heading
		switch {
		case m.applying:
			add(status(), 0)
		case m.diagnosisApplicable() && !applyVisible:
			add(notice(), 0)
		}
		task.blocks = append(task.blocks, m.guidedDetailSections(screen, width)...)
	case catalogPhase(m.phase):
		task.heading = m.catalogHeading()
		switch m.spotify {
		case setupSpotifyClientID:
			add(status(), 4)
			add(wrap(m.catalogOptionalLine()), 3)
			add(wrap(screen.action), 6)
			add(wrap(screen.reason), 2)
			add(m.catalogSavedIDRows(width, ""), 5)
			add(m.catalogFieldRows(width, ""), 1)
		case setupSpotifyFailed:
			add(status(), 1)
			add(wrap(screen.reason), 2)
			add(wrap(screen.action), 4)
		default:
			add(status(), 4)
			if screen.link != "" {
				task.blocks = append(task.blocks, assistantBlock{
					variants: assistantVariants(m.catalogLinkVariants(screen.link, width, "")...),
					priority: 1,
					upgrade:  3,
				})
			} else {
				add(wrap(screen.action), 3)
			}
			add(wrap(screen.reason), 2)
		}
	default:
		switch m.phase {
		case setupCheckFailed:
			task.heading = m.text("Soloist check", "Comprobación de Soloist")
			add(wrap(screen.action), 1)
			add(status(), 2)
		case setupRestoringSpotify:
			task.heading = m.text("Spotify session", "Sesión de Spotify")
			add(status(), 1)
			add(wrap(screen.action), 2)
		case setupDone:
			task.heading = m.text("All set", "Todo listo")
			add(wrap(screen.reason), 1)
			add(wrap(screen.action), 1)
			add(status(), 2)
		default:
			task.heading = m.text("Checking Soloist", "Comprobando Soloist")
			add(wrap(screen.reason), 1)
			add(status(), 1)
			add(wrap(screen.action), 2)
		}
	}
	return task
}

// guidedDetailSections devuelve la causa y todos los comandos. Es lo que el
// aviso completo debe dibujar entero antes de ofrecer `a` (S3).
func (m *setupModel) guidedDetailSections(screen setupScreen, width int) []assistantBlock {
	var blocks []assistantBlock
	add := func(rows []string, priority int) {
		if len(rows) > 0 {
			blocks = append(blocks, assistantBlock{variants: [][]string{rows}, priority: priority})
		}
	}
	add(assistantSection(m.text("CAUSE", "CAUSA"), m.diagnosisCauseLines(), width, ""), 1)
	add(assistantSection(m.text("COMMANDS", "COMANDOS"), m.diagnosisCommandLines(), width, ""), 2)
	return blocks
}

// guidedPreviewVisible mide el aviso en el alto real de la tarea, ya descontada
// la fila del encabezado. Nunca usa el ancho original de la terminal (S3).
func (m *setupModel) guidedPreviewVisible(width, available int) bool {
	if available <= 0 {
		return false
	}
	blocks := m.guidedDetailSections(m.screen(), width)
	if len(blocks) == 0 {
		return false
	}
	for _, chosen := range assistantFit(blocks, available) {
		if chosen < 0 {
			return false
		}
	}
	return true
}

// guidedApplyPreviewVisible reserva el pie más largo —la confirmación con su
// consecuencia— para que el aviso y la tecla `a` no dependan de la fase de
// confirmación en la que se midan.
func (m *setupModel) guidedApplyPreviewVisible() bool {
	mode := m.setupLayout()
	if mode == setupLayoutTiny {
		return false
	}
	footerWidth := m.guidedFooterWidth(mode)
	core, _ := m.detailHints(true, true)
	hints := m.hintsWithPreferences(core, footerWidth)
	footer := installGroups(hints, " | ", footerWidth)
	body := m.guidedBody(mode, len(footer))
	return m.guidedPreviewVisible(m.guidedWidth(mode), max(0, body-1))
}

// guidedHints elige las teclas de la fase. En el detalle, `offerApply` decide
// si el pie puede prometer la aplicación de reglas.
func (m *setupModel) guidedHints(screen setupScreen, footerWidth int, offerApply bool) []string {
	var hints []string
	switch {
	case m.phase == setupPairingDetail:
		core, _ := m.detailHints(offerApply, m.confirm)
		hints = core
	case catalogPhase(m.phase):
		core, _ := m.catalogHints()
		hints = core
	case m.phase == setupPairing || m.phase == setupPairingStopped:
		core, _ := m.pairingHints()
		hints = core
	default:
		hints = screen.hints
	}
	return m.hintsWithPreferences(hints, footerWidth)
}

// guidedTaskRows dibuja el encabezado y los bloques elegidos, con el mismo
// ajuste por prioridad que la vista pequeña.
func (m *setupModel) guidedTaskRows(task guidedTask, width, body int) []string {
	if body <= 0 {
		return nil
	}
	var rows []string
	if task.heading != "" {
		rows = append(rows, m.setupFocusStyle().Render(playerFit(task.heading, width)))
	}
	chosen := assistantFit(task.blocks, max(0, body-len(rows)))
	for i, block := range task.blocks {
		if chosen[i] >= 0 {
			rows = append(rows, block.variants[chosen[i]]...)
		}
	}
	return rows[:min(len(rows), body)]
}

func (m *setupModel) guidedFinish(rows []string) string {
	rows = rows[:min(len(rows), m.height)]
	for len(rows) < m.height {
		rows = append(rows, "")
	}
	return strings.Join(rows, "\n")
}

func (m *setupModel) guidedSplitView(nav setupNavigator, task guidedTask, footer []string, body int) string {
	navRows := m.setupNavRows(nav)
	width := m.guidedWidth(setupLayoutSplit)
	taskRows := m.guidedTaskRows(task, width, body)
	separator := m.setupMutedStyle().Render("│")
	rows := make([]string, 0, body+1+len(footer))
	for i := 0; i < body; i++ {
		left, right := "", ""
		if i < len(navRows) {
			left = navRows[i]
		}
		if i < len(taskRows) {
			right = taskRows[i]
		}
		rows = append(rows, playerPad(left, setupNavWidth)+" "+separator+" "+" "+playerPad(right, width)+" ")
	}
	rows = append(rows, m.setupRule(m.width))
	for _, row := range footer {
		rows = append(rows, playerPad(row, m.width))
	}
	return m.guidedFinish(rows)
}

func (m *setupModel) guidedNarrowView(nav setupNavigator, task guidedTask, footer []string, body int) string {
	width := m.guidedWidth(setupLayoutNarrow)
	taskRows := m.guidedTaskRows(task, width, body)
	rows := []string{" " + playerPad(m.guidedSummary(nav), width) + " ", m.setupRule(m.width)}
	for i := 0; i < body; i++ {
		row := ""
		if i < len(taskRows) {
			row = taskRows[i]
		}
		rows = append(rows, " "+playerPad(row, width)+" ")
	}
	rows = append(rows, m.setupRule(m.width))
	for _, row := range footer {
		rows = append(rows, " "+playerPad(row, width)+" ")
	}
	return m.guidedFinish(rows)
}

// guidedView dibuja el reparto guiado. El aviso de reglas y el respaldo del
// enlace se miden con el ancho y el alto de esta región, no con los de la
// terminal completa (S3).
func (m *setupModel) guidedView() string {
	if m.phase == setupQuit || m.width < 1 || m.height < 1 {
		return ""
	}
	mode := m.setupLayout()
	if mode == setupLayoutTiny {
		return ""
	}
	screen := m.screen()
	if catalogPhase(m.phase) {
		screen = m.catalogScreen()
	}
	footerWidth := m.guidedFooterWidth(mode)
	offerApply := m.diagnosisApplicable() && !m.applying
	detailGate := m.phase == setupPairingDetail && offerApply

	hints := m.guidedHints(screen, footerWidth, offerApply)
	if detailGate {
		// Reserva la confirmación completa aunque todavía no esté armada: el
		// pie no puede crecer hasta ocultar la causa o los comandos.
		core, _ := m.detailHints(true, true)
		hints = m.hintsWithPreferences(core, footerWidth)
	}
	footer := installGroups(hints, " | ", footerWidth)
	body := m.guidedBody(mode, len(footer))
	applyVisible := true
	if detailGate {
		applyVisible = m.guidedPreviewVisible(m.guidedWidth(mode), max(0, body-1))
		hints = m.guidedHints(screen, footerWidth, applyVisible)
		footer = installGroups(hints, " | ", footerWidth)
		body = m.guidedBody(mode, len(footer))
	}

	task := m.guidedTask(screen, m.guidedWidth(mode), applyVisible)
	nav := m.setupNav()
	if mode == setupLayoutSplit {
		return m.guidedSplitView(nav, task, footer, body)
	}
	return m.guidedNarrowView(nav, task, footer, body)
}
