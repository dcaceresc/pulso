package ui

import (
	"sort"
	"strings"
)

// La vista del asistente reorganiza la clave, el emparejamiento y su
// diagnóstico en una sola columna (S2). La instalación conserva su propia vista
// (S1) y el catálogo sigue con la suya hasta T3 (S3).

// assistantPhase acota la columna única a las etapas que T2 reorganiza.
func assistantPhase(phase setupPhase) bool {
	switch phase {
	case setupEnterKey, setupStartFailed, setupPairing, setupPairingChecking,
		setupPairingStopped, setupPairingDetail:
		return true
	}
	return false
}

// assistantPriorities es la última prioridad de la vista. El cero se reserva
// primero, así que lo que no puede faltar —la salida, el aviso que respalda
// `a`, el campo de la clave y el dispositivo— sobrevive a un terminal bajo.
const assistantPriorities = 6

// assistantBlock se dibuja entero o se omite cuando el alto no alcanza. Nunca
// se recorta a medias: un paso a medias se lee como otro paso. `variants` va de
// la más pequeña a la más completa: se reserva la mínima y, cuando queda alto,
// `upgrade` intenta cambiarla por la mayor que quepa.
type assistantBlock struct {
	variants [][]string
	priority int
	upgrade  int
}

// assistantFit reserva los bloques por prioridad y devuelve la variante elegida
// de cada uno (-1 si no cupo ninguna). La vista y la comprobación de `a` usan
// esta misma función: nunca se ofrece una acción que la pantalla no respalda.
func assistantFit(blocks []assistantBlock, room int) []int {
	chosen := make([]int, len(blocks))
	for i := range chosen {
		chosen[i] = -1
	}
	for stage := 0; stage <= assistantPriorities; stage++ {
		for i, block := range blocks {
			if block.priority == stage {
				for v, rows := range block.variants {
					if len(rows) > 0 && len(rows) <= room {
						chosen[i], room = v, room-len(rows)
						break
					}
				}
			}
			if block.upgrade != stage || chosen[i] < 0 {
				continue
			}
			for v := len(block.variants) - 1; v > chosen[i]; v-- {
				if extra := len(block.variants[v]) - len(block.variants[chosen[i]]); extra <= room {
					chosen[i], room = v, room-extra
					break
				}
			}
		}
	}
	return chosen
}

// assistantVariants ordena las variantes de la más pequeña a la más completa y
// descarta las vacías o repetidas.
func assistantVariants(sets ...[]string) [][]string {
	var variants [][]string
	seen := make(map[string]bool, len(sets))
	for _, rows := range sets {
		key := strings.Join(rows, "\n")
		if len(rows) == 0 || seen[key] {
			continue
		}
		seen[key], variants = true, append(variants, rows)
	}
	sort.SliceStable(variants, func(i, j int) bool { return len(variants[i]) < len(variants[j]) })
	return variants
}

// assistantInset devuelve el ancho útil y la sangría de la columna.
func (m *setupModel) assistantInset() (int, string) {
	inset := 0
	if m.width >= 20 {
		inset = 1
	}
	return max(1, m.width-2*inset), strings.Repeat(" ", inset)
}

// assistantFrame dibuja la marca, el encabezado y el nombre de la tarea.
func (m *setupModel) assistantFrame(heading string, width int, indent string) []string {
	title := m.text("Welcome to Pulso", "Bienvenido a Pulso")
	rows := []string{m.setupBannerRow(indent+title, m.width)}
	if m.height >= 12 && width >= 25 {
		rows = append(rows, indent+setupLabel.Render("[ SETUP ]")+"  /  Soloist")
	}
	if m.height >= 3 {
		rows = append(rows, indent+setupLabel.Render(playerFit(heading, width)))
	}
	return rows
}

// assistantView dibuja marca, tarea, estado, dispositivo, motivo, pasos,
// diagnóstico, campo y teclas en ese orden de lectura. El orden de reserva está
// en la prioridad de cada bloque, no en su posición.
func (m *setupModel) assistantView() string {
	if m.phase == setupQuit || m.width < 1 || m.height < 1 {
		return ""
	}
	width, indent := m.assistantInset()
	screen := m.screen()
	rows := m.assistantFrame(screen.heading, width, indent)
	blocks := m.assistantBlocks(screen, width, indent)
	chosen := assistantFit(blocks, m.height-len(rows))
	for i, block := range blocks {
		if chosen[i] >= 0 {
			rows = append(rows, block.variants[chosen[i]]...)
		}
	}
	rows = rows[:min(len(rows), m.height)]
	for len(rows) < m.height {
		rows = append(rows, "")
	}
	return strings.Join(rows, "\n")
}

// assistantBlocks compone los bloques de la etapa con su prioridad de reserva.
func (m *setupModel) assistantBlocks(screen setupScreen, width int, indent string) []assistantBlock {
	var blocks []assistantBlock
	addRows := func(rows []string, priority int) {
		if len(rows) > 0 {
			blocks = append(blocks, assistantBlock{variants: [][]string{rows}, priority: priority})
		}
	}
	addVariants := func(variants [][]string, priority, upgrade int) {
		if kept := assistantVariants(variants...); len(kept) > 0 {
			blocks = append(blocks, assistantBlock{variants: kept, priority: priority, upgrade: upgrade})
		}
	}
	wrap := func(text string) []string {
		return installIndent(installWrap(text, width), indent)
	}
	emphasized := func(text string) []string {
		rows := assistantLiteralRows(text, width, indent)
		for i := range rows {
			rows[i] = setupLabel.Render(rows[i])
		}
		return rows
	}
	hints := func(groups, compact []string) [][]string {
		pack := func(set []string) []string {
			return installIndent(installGroups(set, " | ", width), indent)
		}
		withPrefs := append(append([]string{}, groups...), m.preferenceHints(width)...)
		return assistantVariants(pack(compact), pack(groups), pack(withPrefs))
	}

	switch m.phase {
	case setupEnterKey, setupStartFailed:
		exit := screen.hints[len(screen.hints)-1]
		addRows(m.assistantStatusRows(screen.status, width, indent), 5)
		addRows(wrap(screen.action), 4)
		// El motivo queda pegado al campo: se lee antes de escribirlo (S2).
		addRows(wrap(screen.reason), 2)
		addRows(m.assistantKeyRows(width, indent), 1)
		addVariants(hints(screen.hints, []string{exit}), 0, 3)
	case setupPairingChecking:
		addRows(m.assistantStatusRows(screen.status, width, indent), 1)
		addRows(wrap(screen.action), 2)
		addVariants(hints(screen.hints, screen.hints), 0, 3)
	case setupPairing, setupPairingStopped:
		core, compact := m.pairingHints()
		addRows(m.assistantStatusRows(screen.status, width, indent), 2)
		addRows(emphasized(screen.device), 1)
		addRows(wrap(screen.reason), 4)
		addRows(wrap(screen.action), 5)
		addRows(m.assistantSummaryRows(screen.summary, width, indent), 6)
		addVariants(hints(core, compact), 0, 3)
	case setupPairingDetail:
		blocks = append(blocks, m.assistantDetailBlocks(screen, false, width, indent)...)
	}
	return blocks
}

// assistantStatusRows dibuja la línea de estado con su etiqueta.
func (m *setupModel) assistantStatusRows(status string, width int, indent string) []string {
	if status == "" {
		return nil
	}
	rows := installWrap(m.text("STATUS  ", "ESTADO  ")+status, width)
	for i := range rows {
		rows[i] = indent + setupLabel.Render(rows[i])
	}
	return rows
}

// assistantKeyRows mantiene la clave pegada persistente y enmascarada.
func (m *setupModel) assistantKeyRows(width int, indent string) []string {
	prompt := m.text("Key: ", "Clave: ")
	mask := strings.Repeat("*", min(len(m.key), 64, max(0, width-len(prompt))))
	return []string{indent + playerFit(prompt+mask, width)}
}

// assistantSummaryRows dibuja el resumen del diagnóstico en una sola fila
// compacta; los colores del nivel viajan dentro del texto.
func (m *setupModel) assistantSummaryRows(summary string, width int, indent string) []string {
	if summary == "" {
		return nil
	}
	return []string{indent + playerFit(summary, width)}
}

// assistantSection rotula un grupo del diagnóstico. Una sección vacía no se
// dibuja: no hay títulos sin contenido.
func assistantSection(title string, lines []string, width int, indent string) []string {
	if len(lines) == 0 {
		return nil
	}
	rows := []string{indent + setupLabel.Render(playerFit(title, width))}
	for _, line := range lines {
		rows = append(rows, installIndent(installWrap(line, width), indent)...)
	}
	return rows
}

// assistantLiteralRows envuelve el nombre del dispositivo sin plegar sus
// espacios: el servicio ya lo normaliza, así que la vista no los vuelve a
// tocar y solo elimina controles invisibles.
func assistantLiteralRows(text string, width int, indent string) []string {
	return installIndent(installPathRows("", text, width), indent)
}

// assistantDetailBlocks compone el diagnóstico. Con `probe` mide el aviso
// completo —causa, todos los argv y la consecuencia de confirmar— antes de
// ofrecer `a`; sin él dibuja ese mismo aviso o, si no cabe, la instrucción de
// ampliar sin ofrecer la tecla (S2).
func (m *setupModel) assistantDetailBlocks(screen setupScreen, probe bool, width int, indent string) []assistantBlock {
	cause := assistantSection(m.text("CAUSE", "CAUSA"), m.diagnosisCauseLines(), width, indent)
	commands := assistantSection(m.text("COMMANDS", "COMANDOS"), m.diagnosisCommandLines(), width, indent)
	var blocks []assistantBlock
	add := func(rows []string, priority int) {
		if len(rows) > 0 {
			blocks = append(blocks, assistantBlock{variants: [][]string{rows}, priority: priority})
		}
	}
	if probe {
		core, _ := m.detailHints(true, true)
		add(installIndent(installGroups(core, " | ", width), indent), 0)
		add(cause, 1)
		add(commands, 2)
		return blocks
	}
	apply := m.diagnosisApplicable() && !m.applying && m.applyPreviewVisible()
	if m.applying {
		add(m.assistantStatusRows(screen.status, width, indent), 0)
	} else if m.diagnosisApplicable() && !apply {
		add(installIndent(installWrap(m.text(
			"Enlarge the window to review and apply the rules.",
			"Amplía la ventana para revisar y aplicar las reglas."), width), indent), 0)
	}
	// La causa explica el alcance y los comandos son lo que se aprobaría.
	add(cause, 1)
	add(commands, 2)
	core, compact := m.detailHints(apply, m.confirm)
	pack := func(set []string) []string {
		return installIndent(installGroups(set, " | ", width), indent)
	}
	withPrefs := append(append([]string{}, core...), m.preferenceHints(width)...)
	variants := assistantVariants(pack(compact), pack(core), pack(withPrefs))
	blocks = append(blocks, assistantBlock{variants: variants, priority: 0, upgrade: 3})
	return blocks
}

// detailHints devuelve las teclas del diagnóstico y el subconjunto compacto.
// La consecuencia de confirmar solo aparece cuando el aviso completo cabe.
func (m *setupModel) detailHints(offerApply, confirming bool) (core, compact []string) {
	exit := m.text("Esc: quit", "Esc: salir")
	back := m.text("Enter: back", "Enter: volver")
	switch {
	case m.applying:
		return []string{exit}, []string{exit}
	case confirming && offerApply:
		return []string{m.text("a: confirm · any other key cancels",
			"a: confirmar · cualquier otra tecla cancela"), back, exit}, []string{exit}
	case offerApply:
		return []string{m.text("a: apply rules", "a: aplicar reglas"), back, exit}, []string{exit}
	default:
		return []string{back, exit}, []string{exit}
	}
}

// applyPreviewVisible informa si la causa, todos los comandos propuestos y la
// confirmación con su consecuencia caben enteros. Es la única fuente de verdad
// para mostrar `a` y para aceptarlo (S2).
func (m *setupModel) applyPreviewVisible() bool {
	if !m.diagnosisApplicable() || m.applying {
		return false
	}
	// El reparto guiado mide con el ancho y el alto reales de la tarea (S3).
	if m.setupLayout() != setupLayoutTiny {
		return m.guidedApplyPreviewVisible()
	}
	width, indent := m.assistantInset()
	screen := m.screen()
	rows := m.assistantFrame(screen.heading, width, indent)
	blocks := m.assistantDetailBlocks(screen, true, width, indent)
	if len(blocks) == 0 {
		return false
	}
	for _, chosen := range assistantFit(blocks, m.height-len(rows)) {
		if chosen < 0 {
			return false
		}
	}
	return true
}
