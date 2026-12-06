package ui

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	// installPulseCycle es la vuelta completa del pulso en fotogramas,
	// installPulseLength el ancho del segmento encendido y
	// installPulseMinWidth la pista mínima que tiene sentido dibujar. Por debajo
	// de ese ancho el indicador se omite (S7).
	installPulseCycle    = 24
	installPulseLength   = 4
	installPulseMinWidth = 4
	installPulseInterval = 120 * time.Millisecond
)

// installPulseTick hace avanzar el pulso de la instalación. El fotograma viaja
// en el mensaje para que las pruebas lo envíen directamente sin esperar el
// reloj y para que un latido vencido no rearme la cadena (S7).
type installPulseTick struct{ frame int }

// installPulseArm arma el latido siguiente del pulso. La cadena se rearma solo
// mientras la fase sigue instalando: Update la suelta en cuanto el fotograma
// llega vencido o la fase cambia (S7).
func (m *setupModel) installPulseArm() tea.Cmd {
	frame := m.installFrame
	return tea.Tick(installPulseInterval, func(time.Time) tea.Msg { return installPulseTick{frame: frame} })
}

// installPhase acota la disposición de una sola columna a las fases de
// instalación: el resto del asistente conserva su diseño (S1).
func installPhase(phase setupPhase) bool {
	return phase == setupConfirmInstall || phase == setupInstalling || phase == setupInstallFailed
}

// resolveInstallTarget guarda la ruta que usa el instalador para mostrarla en
// las fases de instalación. Si no se puede resolver, la pantalla omite la ruta:
// nunca se inventa un destino (S1).
func (m *setupModel) resolveInstallTarget() {
	m.installTarget = ""
	if m.service.InstallTarget == nil {
		return
	}
	if path, err := m.service.InstallTarget(); err == nil {
		m.installTarget = path
	}
}

// beginInstall ejecuta la descarga solo cuando el usuario la pide con Enter o
// Y. La descarga sigue siendo la única fuente del resultado; el lote lleva
// además el primer latido del pulso para que la barra se mueva mientras llega
// (S7).
func (m *setupModel) beginInstall() tea.Cmd {
	m.phase = setupInstalling
	m.installFrame = 0
	install, ctx := m.service.Install, m.ctx
	return tea.Batch(
		func() tea.Msg { return setupInstallResult(install(ctx)) },
		m.installPulseArm(),
	)
}

// installHeading nombra la fase sin repetir la acción de la pantalla.
func (m *setupModel) installHeading() string {
	switch m.phase {
	case setupInstalling:
		return m.text("Installing Soloist", "Instalando Soloist")
	case setupInstallFailed:
		return m.text("Installation failed", "La instalación falló")
	default:
		return m.text("Install Soloist", "Instalar Soloist")
	}
}

// installView dibuja la instalación en una sola columna con prioridad explícita:
// primero la marca, la fase, el motivo y las teclas de recuperación; después la
// acción, el consejo y, por último, la ruta y el enlace manuales. Cada bloque
// opcional se muestra entero o no se muestra, nunca recortado (S1).
func (m *setupModel) installView() string {
	if m.phase == setupQuit || m.width < 1 || m.height < 1 {
		return ""
	}
	inset := 0
	if m.width >= 20 {
		inset = 1
	}
	width := max(1, m.width-2*inset)
	indent := strings.Repeat(" ", inset)
	screen := m.screen()

	title := m.text("Welcome to Pulso", "Bienvenido a Pulso")
	rows := []string{m.setupBannerRow(indent+title, m.width)}
	if m.height >= 12 && width >= 25 {
		rows = append(rows, indent+setupLabel.Render("[ SETUP ]")+"  /  Soloist")
	}
	if m.height >= 3 {
		rows = append(rows, indent+setupLabel.Render(playerFit(m.installHeading(), width)))
	}
	remaining := m.height - len(rows)
	appendBlock := func(block []string) bool {
		if len(block) == 0 || len(block) > remaining {
			return false
		}
		rows = append(rows, block...)
		remaining -= len(block)
		return true
	}

	hints := installIndent(installGroups(m.hintsWithPreferences(screen.hints, width), " | ", width), indent)
	var status []string
	if screen.status != "" {
		label := m.text("STATUS  ", "ESTADO  ")
		for _, row := range installWrap(label+screen.status, width) {
			status = append(status, indent+setupLabel.Render(row))
		}
	}
	reason := installIndent(installWrap(screen.reason, width), indent)
	action := installIndent(installWrap(screen.action, width), indent)
	advice := installIndent(installWrap(screen.advice, width), indent)
	var target []string
	if m.installTarget != "" {
		target = installIndent(installPathRows(m.text("Target: ", "Destino: "), m.installTarget, width), indent)
	}
	var link []string
	if screen.link != "" {
		link = installIndent(installWrap(screen.link, width), indent)
	}

	switch m.phase {
	case setupInstallFailed:
		// El motivo y las teclas de recuperación mandan: nunca se recortan.
		reasonShown := appendBlock(reason)
		appendBlock(hints)
		appendBlock(status)
		if reasonShown {
			appendBlock(action)
			appendBlock(advice)
			appendBlock(target)
			appendBlock(link)
		}
	case setupInstalling:
		appendBlock(status)
		if row := m.installPulseRow(width); row != "" {
			appendBlock([]string{indent + row})
		}
		// Reserva la salida segura antes de rellenar la acción, pero muéstrala
		// después para que la pantalla se lea de arriba abajo.
		rows = append(rows, action[:min(len(action), max(0, remaining-len(hints)))]...)
		remaining = m.height - len(rows)
		appendBlock(hints)
		remaining = m.height - len(rows)
		appendBlock(target)
	default: // setupConfirmInstall
		// El atajo y la salida se reservan antes de la explicación, aunque se
		// dibujen después de ella. La explicación se muestra entera en la
		// variante más completa que quepa; si no cabe ninguna, se invita a
		// ampliar la ventana en lugar de cortar una frase (S1).
		room := max(0, remaining-len(hints))
		var offer []string
		for _, variant := range m.installOfferBlocks(screen, width, indent) {
			if len(variant) <= room && len(variant) > len(offer) {
				offer = variant
			}
		}
		rows = append(rows, offer...)
		remaining = m.height - len(rows)
		appendBlock(hints)
		remaining = m.height - len(rows)
		appendBlock(target)
	}
	for len(rows) < m.height {
		rows = append(rows, "")
	}
	return strings.Join(rows, "\n")
}

// installPulseRow dibuja el mismo pulso en la columna única: la barra cuelga
// bajo la línea de estado, sin etiqueta, con el acento del tema sobre la pista
// tenue. Comparte la geometría y el contador con la tarea guiada, así que ambas
// muestran la misma fase con el mismo índice de fotograma; no existe medida
// real que mostrar, así que ninguna cifra ni un porcentaje (S7). Devuelve
// vacío cuando el ancho no alcanza para leerlo entero.
func (m *setupModel) installPulseRow(width int) string {
	if width < installPulseMinWidth {
		return ""
	}
	palette := m.preferences.Palette()
	accent := func(cells string) string {
		return lipgloss.NewStyle().Bold(true).Foreground(palette.Accent).Render(cells)
	}
	dim := func(cells string) string {
		return lipgloss.NewStyle().Foreground(palette.Muted).Render(cells)
	}
	return installPulseBar(m.installFrame, width, accent, dim)
}

// installPulseLit marca las celdas encendidas de la pista en un fotograma. La
// fase es proporcional al ancho: con el mismo índice, la tarea guiada y la
// columna única muestran el pulso en el mismo punto de su vuelta (S7).
func installPulseLit(frame, width int) []bool {
	lit := make([]bool, width)
	start := ((frame % installPulseCycle) + installPulseCycle) % installPulseCycle * width / installPulseCycle
	for i := start; i < min(width, start+installPulseLength); i++ {
		lit[i] = true
	}
	return lit
}

// installPulseBar compone la pista tenue con el segmento de acento del
// fotograma dado. La geometría vive en installPulseLit para que la columna
// guiada y la única compartan la misma fase (S7).
func installPulseBar(frame, width int, accent, dim func(string) string) string {
	lit := installPulseLit(frame, width)
	var row strings.Builder
	for i := 0; i < width; {
		j := i
		for j < width && lit[j] == lit[i] {
			j++
		}
		if lit[i] {
			row.WriteString(accent(strings.Repeat("█", j-i)))
		} else {
			row.WriteString(dim(strings.Repeat("░", j-i)))
		}
		i = j
	}
	return row.String()
}

// installOfferBlocks devuelve las variantes de la explicación de la oferta de
// la más completa a la más breve: la copia completa, un resumen que conserva el
// motivo, la descarga desde Spotify y el destino de usuario, y la invitación a
// ampliar la ventana. La vista dibuja siempre una variante entera: una frase
// cortada deja de explicar el motivo o el alcance (S1).
func (m *setupModel) installOfferBlocks(screen setupScreen, width int, indent string) [][]string {
	wrap := func(text string) []string {
		return installIndent(installWrap(text, width), indent)
	}
	return assistantVariants(
		wrap(screen.action),
		wrap(m.text("Pulso needs Soloist to play audio.\n"+
			"Enter downloads Soloist from Spotify into your user folder.",
			"Pulso necesita Soloist para reproducir audio.\n"+
				"Enter lo descarga de Spotify en tu carpeta de usuario.")),
		wrap(m.text("Enlarge the window to read the install offer.",
			"Amplía la ventana para leer la oferta de instalación.")),
	)
}

// installGroups coloca los grupos completos en una fila y solo los reparte por
// palabras cuando uno no cabe entero, para no separar un atajo de su texto.
func installGroups(groups []string, separator string, width int) []string {
	if width < 1 {
		return nil
	}
	var rows []string
	line := ""
	for _, group := range groups {
		for i, part := range installWrap(group, width) {
			if i == 0 {
				if line != "" && lipgloss.Width(line)+lipgloss.Width(separator)+lipgloss.Width(part) > width {
					rows = append(rows, line)
					line = ""
				}
				if line != "" {
					line += separator
				}
				line += part
				continue
			}
			if line != "" {
				rows = append(rows, line)
			}
			line = part
		}
	}
	if line != "" {
		rows = append(rows, line)
	}
	return rows
}

// installPathRows dibuja la ruta sin colapsar sus espacios: dos espacios en un
// nombre de carpeta son parte del nombre. Se apoya en ansi.Strip, el saneado
// de terminal que usa playerText, pero conserva los espacios literales.
func installPathRows(label, path string, width int) []string {
	line := setupPathText(label + path)
	var rows []string
	for lipgloss.Width(line) > width {
		chunk, rest := installPathCut(line, width)
		rows = append(rows, chunk)
		line = rest
	}
	if line != "" {
		rows = append(rows, line)
	}
	return rows
}

// installPathCut prefiere cortar una ruta en un separador para que el pliegue
// sea legible, y solo parte una palabra cuando no hay otro límite.
func installPathCut(text string, width int) (string, string) {
	prefix, rest := installCut(text, width)
	if cut := strings.LastIndexAny(prefix, "/ "); cut > 0 {
		return text[:cut+1], text[cut+1:]
	}
	return prefix, rest
}

// setupPathText elimina secuencias de terminal y caracteres de control o
// formato invisibles, incluidos los controles bidireccionales.
func setupPathText(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, ansi.Strip(text))
}

// installWrap reparte un texto en filas de como mucho `width` caracteres sin
// partir caracteres multibyte. Respeta los saltos de línea y corta las palabras
// demasiado largas, como una ruta o una URL.
func installWrap(text string, width int) []string {
	if width < 1 {
		return nil
	}
	var rows []string
	for _, paragraph := range strings.Split(text, "\n") {
		line := ""
		for _, word := range strings.Fields(paragraph) {
			switch {
			case line == "":
				line = word
			case lipgloss.Width(line)+1+lipgloss.Width(word) <= width:
				line += " " + word
			default:
				rows = append(rows, line)
				line = word
			}
			for lipgloss.Width(line) > width {
				chunk, rest := installCut(line, width)
				rows = append(rows, chunk)
				line = rest
			}
		}
		if line != "" {
			rows = append(rows, line)
		}
	}
	return rows
}

// installCut separa el prefijo que cabe en `width` celdas del resto. Siempre
// avanza al menos un carácter, aunque no quepa entero.
func installCut(text string, width int) (string, string) {
	if text == "" {
		return "", ""
	}
	prefix := ""
	for i, r := range text {
		if lipgloss.Width(prefix+string(r)) > width {
			if prefix == "" {
				_, size := utf8.DecodeRuneInString(text)
				return text[:size], text[size:]
			}
			return prefix, text[i:]
		}
		prefix += string(r)
	}
	return text, ""
}

// installIndent sangra las filas ya envueltas.
func installIndent(rows []string, indent string) []string {
	for i := range rows {
		rows[i] = indent + rows[i]
	}
	return rows
}
