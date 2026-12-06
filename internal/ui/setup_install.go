package ui

import (
	"strings"
	"unicode"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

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

// beginInstall ejecuta la descarga solo cuando el usuario la pide con Enter o Y.
func (m *setupModel) beginInstall() tea.Cmd {
	m.phase = setupInstalling
	install, ctx := m.service.Install, m.ctx
	return func() tea.Msg { return setupInstallResult(install(ctx)) }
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
		if row := m.installActivityRow(width); row != "" {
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

// installActivityRow dibuja el mismo indicador indeterminado en la columna
// única que usa la tarea guiada: una cabeza de acento sobre celdas vacías. El
// instalador solo devuelve un resultado final, así que no se muestra ninguna
// cifra ni un avance proporcional (S2). Devuelve vacío cuando el ancho no
// alcanza para leerlo entero.
func (m *setupModel) installActivityRow(width int) string {
	label := m.text("ACTIVITY  ", "ACTIVIDAD  ")
	track := width - lipgloss.Width(label) - 1
	if track < 4 {
		return ""
	}
	track = min(track, 24)
	palette := m.preferences.Palette()
	head := lipgloss.NewStyle().Bold(true).Foreground(palette.Accent).Render("▶")
	tail := lipgloss.NewStyle().Foreground(palette.Muted).Render(strings.Repeat("░", track-1))
	return setupLabel.Render(label) + head + tail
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
