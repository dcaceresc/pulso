package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type guidedTask struct {
	width  int
	blocks []assistantBlock
}

func (t *guidedTask) add(priority int, rows ...string) {
	if len(rows) != 0 {
		t.blocks = append(t.blocks, assistantBlock{variants: [][]string{rows}, priority: priority})
	}
}

func (t *guidedTask) wrap(priority int, style guidedStyle, text string) {
	t.add(priority, guidedTint(installWrap(text, t.width), style)...)
}

func (t *guidedTask) variants(priority, upgrade int, style guidedStyle, sets ...[]string) {
	for i, rows := range sets {
		sets[i] = guidedTint(rows, style)
	}
	t.blocks = append(t.blocks, assistantBlock{variants: assistantVariants(sets...), priority: priority, upgrade: upgrade})
}

func guidedTint(rows []string, style guidedStyle) []string {
	out := make([]string, len(rows))
	for i, row := range rows {
		out[i] = style.Render(row)
	}
	return out
}

func (t guidedTask) fit(body int) ([]string, bool) {
	chosen := assistantFit(t.blocks, body)
	var rows []string
	complete := true
	for i, block := range t.blocks {
		if chosen[i] >= 0 {
			rows = append(rows, block.variants[chosen[i]]...)
		} else if block.priority == 0 {
			complete = false
		}
	}
	return rows, complete
}

func (m *setupModel) guidedAction(width int, label, key string) string {
	return m.guidedColors().inverse.Bold(true).Render(guidedSpread("  ▶  "+label, key+" ", width))
}

func (m *setupModel) guidedSecondary(hint string) string {
	key, label, found := strings.Cut(hint, ": ")
	if !found {
		return m.guidedColors().muted.Render(hint)
	}
	p := m.guidedColors()
	return p.key.Render(key) + p.muted.Render(": "+label)
}

func (m *setupModel) guidedField(row, label string) string {
	p := m.guidedColors()
	return p.muted.Render(label) + p.dim.Render("[") + p.text.Render(strings.TrimPrefix(row, label)) + p.dim.Render("]")
}

func (m *setupModel) guidedFact(width int, label, value string) []string {
	p := m.guidedColors()
	rows := installPathRows(label+": ", value, width)
	if len(rows) == 0 {
		return nil
	}
	first := p.dim.Render(label+": ") + p.text.Render(strings.TrimPrefix(rows[0], label+": "))
	return append([]string{first}, guidedTint(rows[1:], p.text)...)
}

func (m *setupModel) guidedDevice(width int) []string {
	p := m.guidedColors()
	label := m.text("DEVICE", "DISPOSITIVO")
	name := m.deviceName
	if name == "" {
		name = m.text("Device name: unknown.", "Nombre del dispositivo: desconocido.")
	}
	box := min(width, max(36, lipgloss.Width(name)+4))
	rows := []string{p.dim.Render("┌─ ") + p.dim.Render(label) + p.dim.Render(" "+strings.Repeat("─", box-lipgloss.Width(label)-5)+"┐")}
	for _, line := range assistantLiteralRows(name, box-4, "") {
		rows = append(rows, p.dim.Render("│ ")+m.guidedFill(p.focus.Render(line), box-4)+p.dim.Render(" │"))
	}
	return append(rows, p.dim.Render("└"+strings.Repeat("─", box-2)+"┘"))
}

// guidedPulse dibuja el pulso indeterminado de la descarga en curso siguiendo
// el artboard: la barra cuelga bajo la línea de estado, alineada con el resto
// de la tarea, con el acento del tema sobre la pista tenue y sin etiqueta. El
// instalador solo devuelve un resultado final, así que no existe medida real
// que mostrar: ninguna cifra ni un porcentaje (S7).
func (m *setupModel) guidedPulse(width int) []string {
	if width < installPulseMinWidth {
		return nil
	}
	p := m.guidedColors()
	return []string{installPulseBar(m.installFrame, width, p.focus.Render, p.dim.Render)}
}

func (m *setupModel) guidedTask(screen setupScreen, width int) guidedTask {
	p := m.guidedColors()
	t := guidedTask{width: width}
	wrap := func(priority int, text string) { t.wrap(priority, p.text, text) }
	heading := func(text string, style guidedStyle) { t.wrap(1, style.Bold(true), text) }
	status := func(text string, style guidedStyle) {
		if text != "" {
			t.wrap(2, style, "●  "+text)
		}
	}
	step := func(n int) {
		t.wrap(2, p.dim, fmt.Sprintf(m.text("Step %d of 4 · required", "Paso %d de 4 · requerido"), n))
	}
	gap := func() { t.add(6, "") }
	action := func(label, keys string) { t.add(1, m.guidedAction(width, label, keys)) }
	secondary := func(hint string) { t.add(1, m.guidedSecondary(hint)) }
	target := func() {
		if m.installTarget != "" {
			t.add(3, m.guidedFact(width, m.text("Target", "Destino"), m.installTarget)...)
		}
	}
	switch m.phase {
	case setupConfirmInstall:
		heading(m.installHeading(), p.focus)
		step(1)
		gap()
		wrap(3, m.text("Pulso needs Soloist to play audio through the official Spotify client.", "Pulso necesita Soloist para reproducir audio con el cliente oficial de Spotify."))
		status(m.text("Ready to start", "Listo para empezar"), p.ok)
		gap()
		t.add(3, m.guidedFact(width, m.text("Source", "Origen"), m.text("official Spotify build", "compilación oficial de Spotify"))...)
		target()
		t.add(3, m.guidedFact(width, m.text("Permissions", "Permisos"), m.text("user folder only", "solo tu carpeta de usuario"))...)
		t.wrap(4, p.muted, m.text("No administrator rights are needed and PATH is not modified.", "No necesita permisos de administrador y no modifica el PATH."))
		gap()
		action(m.installHeading(), "Enter / Y")
		if screen.reason != "" {
			t.wrap(2, p.warn, screen.reason)
		}
	case setupInstalling, setupInstallFailed:
		title, tone := m.installHeading(), p.focus
		if m.phase == setupInstallFailed {
			tone = p.bad
		}
		heading(title, tone)
		step(1)
		gap()
		status(screen.status, tone)
		if m.phase == setupInstalling {
			// La actividad real de instalación se integra aquí, dentro de la tarea (T2).
			t.add(2, m.guidedPulse(width)...)
			wrap(2, screen.action)
			target()
			break
		}
		t.wrap(1, p.bad, screen.reason)
		t.wrap(3, p.muted, screen.advice)
		target()
		gap()
		action(m.text("Retry installation", "Reintentar instalación"), "r")
		secondary(m.text("c: recheck", "c: volver a comprobar"))
		gap()
		wrap(3, screen.action)
		t.wrap(3, p.key, screen.link)
	case setupEnterKey, setupStartFailed:
		heading(screen.heading, p.focus)
		step(2)
		gap()
		tone := p.focus
		if m.phase == setupStartFailed || m.keyIssue {
			tone = p.bad
		}
		status(screen.status, tone)
		wrap(3, screen.action)
		gap()
		t.wrap(1, p.bad, screen.reason)
		t.add(1, m.guidedField(m.assistantKeyRows(width-2, "")[0], m.text("Key: ", "Clave: ")))
		t.wrap(3, p.muted, m.text("The key is hidden on screen. Do not share it.", "La clave queda oculta en pantalla. No la compartas."))
		gap()
		action(m.text("Continue", "Continuar"), "Enter")
	case setupPairing, setupPairingStopped:
		heading(screen.heading, p.focus)
		step(3)
		gap()
		tone := p.focus
		if m.phase == setupPairingStopped || m.pairingState == setupPairingReconnecting {
			tone = p.warn
		}
		status(screen.status, tone)
		if m.phase == setupPairing {
			t.add(1, m.guidedDevice(width)...)
			if m.deviceName == "" {
				wrap(2, m.text("On the same network, play a song in Spotify and open Connect to a device. Select the Soloist entry Spotify lists; if you started Soloist yourself, use the name you gave it.", "En la misma red, abre Spotify. En reproducción, toca Conectar a un dispositivo. Selecciona la entrada de Soloist que muestra Spotify; si lo iniciaste tú, usa el nombre que le diste."))
			} else {
				wrap(2, m.text("Open Spotify on your phone on the same network and choose the device above under Connect to a device.", "Abre Spotify en el teléfono desde la misma red y elige el dispositivo de arriba en Conectar a un dispositivo."))
			}
		} else {
			wrap(2, screen.action)
		}
		t.wrap(2, p.warn, screen.reason)
		gap()
		action(m.text("Check again", "Volver a comprobar"), "Enter")
		for _, hint := range screen.hints[1 : len(screen.hints)-1] {
			secondary(hint)
		}
		if m.phase == setupPairing {
			t.wrap(5, p.muted, m.text("Device missing? Check Wi-Fi, guest network isolation, and VPN settings.", "¿No aparece el dispositivo? Revisa el Wi-Fi, el aislamiento de invitados y la VPN."))
		}
		if screen.summary != "" {
			gap()
			tone := p.ok
			switch pairingLevelOf(m.diagnosis, m.diagnosisErr) {
			case pairingBlocked:
				tone = p.bad
			case pairingReview:
				tone = p.warn
			}
			t.wrap(4, tone, ansi.Strip(screen.summary))
		}
	case setupSpotify:
		// El catálogo es el paso 4 requerido: sin omisión, con el motivo a la
		// vista y `e` como única salida fuera del campo (S5).
		if m.spotify == setupSpotifyPending {
			screen.heading = m.text("Browser approval", "Aprobación en el navegador")
		}
		heading(screen.heading, p.focus)
		t.wrap(2, p.dim, m.catalogTag())
		gap()
		tone := p.focus
		if m.spotify == setupSpotifyFailed {
			tone = p.bad
		}
		status(screen.status, tone)
		t.wrap(1, p.warn, screen.reason)
		if m.spotify == setupSpotifyClientID {
			wrap(2, m.catalogRequiredSummary())
			note := m.catalogPrivacyNote()
			wrap(4, strings.TrimSuffix(screen.action, " "+note))
			t.add(4, guidedTint(m.catalogSavedIDRows(width, ""), p.muted)...)
			t.add(1, m.guidedField(m.catalogFieldRows(width-2, "")[0], "Client ID: "))
			t.wrap(4, p.muted, note)
			gap()
			action(m.text("Connect catalog", "Conectar catálogo"), "Enter")
			t.wrap(2, p.muted, m.catalogRequiredNote())
		}
		if m.spotify == setupSpotifySavedID {
			t.add(4, guidedTint(m.catalogSavedIDRows(width, ""), p.muted)...)
			gap()
			action(m.text("Continue", "Continuar"), "Enter")
			secondary(m.catalogEditIDHint())
			t.wrap(2, p.muted, m.catalogRequiredNote())
		}
		if m.spotify == setupSpotifyFailed {
			wrap(2, m.catalogRequiredSummary())
			wrap(3, screen.action)
			t.wrap(2, p.muted, m.catalogRequiredNote())
			gap()
			action(m.text("Retry authorization", "Reintentar autorización"), "Enter")
		}
		if m.spotify == setupSpotifyPending {
			if screen.link == "" {
				wrap(2, screen.action)
			} else {
				t.variants(1, 3, p.text, m.catalogLinkVariants(screen.link, width, "")...)
			}
		}
		if m.spotify == setupSpotifyPending || m.spotify == setupSpotifyFailed {
			secondary(m.text("e: edit Client ID", "e: cambiar Client ID"))
		}
	default:
		title := screen.heading
		switch m.phase {
		case setupCheckFailed:
			title = m.text("Soloist check", "Comprobación de Soloist")
		case setupStarting:
			title = m.text("Starting Soloist", "Iniciando Soloist")
		case setupRestoringSpotify:
			title = m.text("Spotify session", "Sesión de Spotify")
		case setupDone:
			title = m.text("All set", "Todo listo")
		case setupChecking:
			title = m.text("Checking Soloist", "Comprobando Soloist")
		}
		heading(title, p.focus)
		status(screen.status, p.focus)
		wrap(2, screen.reason)
		wrap(3, screen.action)
		if m.phase == setupCheckFailed {
			action(m.text("Check again", "Volver a comprobar"), "Enter")
		}
	}
	return t
}

// guidedDetailPlan usa el mismo ajuste final para dibujar el consentimiento y
// permitir que Update lo acepte. El aviso armado reserva espacio incluso cuando
// todavía no se pulsó a; la vista nunca promete aplicar un comando oculto.
func (m *setupModel) guidedDetailPlan(screen setupScreen, width, body int) ([]string, bool) {
	p := m.guidedColors()
	build := func(offer bool) guidedTask {
		t := guidedTask{width: width}
		t.wrap(0, p.focus, screen.heading)
		t.wrap(0, p.warn, m.text("Not a step · diagnosis", "No es un paso · diagnóstico"))
		if m.applying {
			t.wrap(0, p.focus, screen.status)
		} else if m.diagnosisApplicable() && !offer {
			t.wrap(0, p.warn, m.text("Enlarge the window to review and apply the rules.", "Amplía la ventana para revisar y aplicar las reglas."))
		}
		previewPriority := 0
		if !offer {
			previewPriority = 1
		}
		cause := m.diagnosisCauseLines()
		local := m.text("Local network: ", "Red local: ")
		network := m.diagnosis.Network
		lan, iface := m.text("unknown", "desconocida"), m.text("unknown", "desconocida")
		if network.LAN.IsValid() {
			lan = network.LAN.String()
			for _, candidate := range network.Candidates {
				if candidate.Address == network.LAN {
					iface = candidate.Name
					break
				}
			}
		}
		changes := m.text("none proposed", "ninguno propuesto")
		if n := len(m.diagnosis.Firewall.Commands); n > 0 {
			changes = fmt.Sprintf(m.text("%d proposed", "%d propuestos"), n)
		} else if m.diagnosisErr != nil {
			changes = m.text("unknown", "desconocidos")
		}
		t.wrap(previewPriority, p.muted.Bold(true), m.text("CAUSE", "CAUSA"))
		t.add(previewPriority, m.guidedFact(width, strings.TrimSuffix(local, ": "), lan)...)
		t.add(3, m.guidedFact(width, m.text("Interface", "Interfaz"), iface)...)
		t.add(3, m.guidedFact(width, m.text("Changes", "Cambios"), changes)...)
		for _, line := range cause {
			if !strings.HasPrefix(line, m.text("Network: ", "Red: ")) {
				t.wrap(previewPriority, p.text, line)
			}
		}
		if lines := m.diagnosisCommandLines(); len(lines) > 0 {
			section := []string{p.muted.Bold(true).Render(m.text("COMMANDS", "COMANDOS"))}
			for _, line := range lines {
				for line = setupPathText(line); line != ""; {
					var chunk string
					chunk, line = installCut(line, width)
					section = append(section, p.text.Render(chunk))
				}
			}
			t.add(previewPriority, section...)
		}
		if !m.applying {
			t.add(6, "")
			if offer {
				current, _ := m.detailHints(true, m.confirm)
				confirm, _ := m.detailHints(true, true)
				rows := guidedTint(installWrap(current[0], width), p.warn.Bold(true))
				for len(rows) < len(installWrap(confirm[0], width)) {
					rows = append(rows, "")
				}
				t.add(0, rows...)
			}
			t.add(0, m.guidedAction(width, m.text("Back to pairing", "Volver al emparejamiento"), "Enter"))
		}
		return t
	}
	if m.diagnosisApplicable() && !m.applying {
		if rows, complete := build(true).fit(body); complete {
			return rows, true
		}
	}
	rows, _ := build(false).fit(body)
	return rows, false
}

func (m *setupModel) guidedApplyPreviewVisible() bool {
	width, body := m.guidedGeometry(m.setupLayout())
	_, visible := m.guidedDetailPlan(m.screen(), width, body)
	return visible
}
