package ui

import (
	"strings"

	"github.com/dcaceresc/pulso/internal/spotify"
)

// El catálogo de la Web API es el cuarto paso requerido del asistente (S5):
// sin él no hay búsqueda, listas ni cola, así que el paso no se puede omitir.
// Esta vista lo dice en una sola columna con la misma prioridad de siempre.

// catalogPhase acota la columna única al paso del catálogo. Las etapas ya
// aprobadas conservan su propia vista.
func catalogPhase(phase setupPhase) bool {
	return phase == setupSpotify
}

// catalogHeading nombra la tarea del paso sin prometer nada sobre ella.
func (m *setupModel) catalogHeading() string {
	return m.text("Spotify catalog", "Catálogo de Spotify")
}

// catalogTag marca el paso como requerido, igual que el artboard (S5).
func (m *setupModel) catalogTag() string {
	return m.text("STEP 4 OF 4 · REQUIRED", "PASO 4 DE 4 · REQUERIDO")
}

// catalogRequiredSummary explica por qué el catálogo es obligatorio y dónde
// queda la autorización: es el motivo honesto del paso (S5).
func (m *setupModel) catalogRequiredSummary() string {
	return m.text("Without the catalog, Pulso cannot search, see your playlists or build the queue. The authorization is stored on this computer.",
		"Sin catálogo, Pulso no puede buscar, ver tus listas ni armar la cola. La autorización se guarda en este equipo.")
}

// catalogRequiredNote avisa de que el asistente no termina sin el catálogo.
func (m *setupModel) catalogRequiredNote() string {
	return m.text("Setup does not finish until the catalog is connected.",
		"La configuración no termina hasta conectar el catálogo.")
}

func (m *setupModel) catalogPrivacyNote() string {
	return m.text("Only the public Client ID is saved.", "Solo se guarda el Client ID público.")
}

// catalogScreen compone el contenido del paso. El estado decide qué se afirma:
// mientras no hay enlace solo se describe el intento de abrir el navegador. Con
// enlace, la guía y la URL viven en el mismo bloque de la vista, así el texto que
// pide usarla nunca aparece sin el enlace completo (S3).
func (m *setupModel) catalogScreen() setupScreen {
	screen := setupScreen{heading: m.catalogHeading()}
	switch m.spotify {
	case setupSpotifyClientID:
		screen.action = m.text("Connect Spotify to search tracks, see your playlists and add or remove tracks in them:\n"+
			"1. Create an app at https://developer.spotify.com/dashboard\n"+
			"2. Add "+spotify.RedirectHint()+" as a redirect URI; the port must match exactly.\n"+
			"3. Paste its Client ID below (32 hex characters; it is not the Soloist key). ",
			"Conecta Spotify para buscar canciones, ver tus listas y agregar o quitar canciones en ellas:\n"+
				"1. Crea una app en https://developer.spotify.com/dashboard\n"+
				"2. Añade "+spotify.RedirectHint()+" como URI de redirección; el puerto debe coincidir.\n"+
				"3. Pega abajo su Client ID (32 caracteres hexadecimales; no es la clave de Soloist). ") + m.catalogPrivacyNote()
		screen.status = m.text("Waiting for the Client ID", "Esperando el Client ID")
		if m.clientIssue {
			screen.reason = m.text("A Spotify Client ID has 32 hex characters (0-9, a-f); the Soloist key is different.",
				"El Client ID de Spotify tiene 32 caracteres hexadecimales (0-9, a-f); la clave de Soloist es distinta.")
		}
	case setupSpotifySavedID:
		screen.status = m.text("Ready to continue", "Listo para continuar")
	case setupSpotifyFailed:
		screen.action = m.text("Spotify authorization did not finish. Try again.",
			"La autorización de Spotify no se completó. Inténtalo de nuevo.")
		screen.status = m.text("Retry needed", "Reintento necesario")
	default: // setupSpotifyPending
		screen.status = m.text("Waiting for Spotify authorization", "Esperando autorización de Spotify")
		screen.link = m.spotifyURL
		if m.spotifyURL == "" {
			screen.action = m.text("Pulso is asking your system to open the approval page in your browser. The exact link appears here as soon as there is one.",
				"Pulso está pidiendo a tu sistema que abra la página de aprobación en tu navegador. El enlace exacto aparece aquí en cuanto haya uno.")
		}
	}
	if m.saveFailed {
		screen.reason = m.text("Could not save preferences.", "No se pudieron guardar las preferencias.")
	}
	return screen
}

// catalogHints devuelve las teclas del paso y el subconjunto compacto. Ya no
// existe ninguna omisión: en la espera y en el fallo solo quedan `e` y la
// salida; dentro del campo las letras son texto (S5).
func (m *setupModel) catalogHints() (core, compact []string) {
	exit := m.text("Quit: Esc", "Salir: Esc")
	edit := m.text("e: edit Client ID", "e: cambiar Client ID")
	switch m.spotify {
	case setupSpotifyClientID:
		return []string{m.text("Enter: connect", "Enter: conectar"), exit}, []string{exit}
	case setupSpotifySavedID:
		actions := []string{m.text("Enter: Continue", "Enter: Continuar"), m.catalogEditIDHint(), exit}
		return actions, actions
	case setupSpotifyFailed:
		return []string{m.text("Enter: retry", "Enter: reintentar"), edit, exit}, []string{exit}
	default:
		return []string{edit, exit}, []string{exit}
	}
}

func (m *setupModel) catalogEditIDHint() string {
	return m.text("e: Edit ID", "e: Editar ID")
}

// catalogFieldRows dibuja el campo del Client ID, que siempre empieza vacío.
func (m *setupModel) catalogFieldRows(width int, indent string) []string {
	return []string{indent + playerFit("Client ID: "+string(m.clientID)+"_", width)}
}

// catalogSavedIDRows es la pista del ID guardado, nunca contenido editable. Se
// reserva después de la marca de requerido, el campo y las salidas: en un
// terminal bajo se omite antes que ellos (S2, S5).
func (m *setupModel) catalogSavedIDRows(width int, indent string) []string {
	stored := strings.TrimSpace(m.service.ClientID)
	if stored == "" || len(stored) <= 8 || len(m.clientID) != 0 {
		return nil
	}
	hint := m.text("Saved Client ID: ", "Client ID guardado: ") + stored[:4] + "…" + stored[len(stored)-4:]
	return installIndent(installWrap(hint, width), indent)
}

// catalogLinkRows dibuja la URL real del intento. En un ancho insuficiente se
// reparte en cortes legibles junto a sus separadores; nunca se inventa ni se
// recorta el enlace.
func (m *setupModel) catalogLinkRows(link string, width int, indent string) []string {
	if link == "" {
		return nil
	}
	return installIndent(installPathRows("", link, width), indent)
}

// catalogLinkNoticeRows es el aviso de un terminal demasiado bajo para dibujar
// el enlace completo. No promete un enlace que la pantalla no muestra (S3).
func (m *setupModel) catalogLinkNoticeRows(width int, indent string) []string {
	return installIndent(installWrap(m.text(
		"Enlarge the terminal to see the authorization link.",
		"Amplía la terminal para ver el enlace de autorización."), width), indent)
}

// catalogLinkVariants devuelve las variantes del respaldo del enlace: aviso de
// ampliar, enlace con su etiqueta y enlace con la guía completa. Todas dibujan el
// enlace entero o ninguna lo dibuja, así la pantalla nunca promete un enlace que
// no muestra (S3).
func (m *setupModel) catalogLinkVariants(link string, width int, indent string) [][]string {
	urlRows := m.catalogLinkRows(link, width, indent)
	label := m.text("Authorization link:", "Enlace de autorización:")
	guide := m.text("Approval happens in your browser. If the browser did not open, use this exact link:",
		"La aprobación ocurre en tu navegador. Si el navegador no se abrió, usa este enlace exacto:")
	if len(urlRows) > 1 {
		join := m.text("Join the rows without spaces or line breaks:", "Une las filas sin espacios ni saltos de línea:")
		label = strings.TrimSuffix(label, ":") + ". " + join
		guide = strings.TrimSuffix(guide, ":") + ". " + join
	}
	compact := append(installIndent(installWrap(label, width), indent), urlRows...)
	full := append(installIndent(installWrap(guide, width), indent), urlRows...)
	return [][]string{m.catalogLinkNoticeRows(width, indent), compact, full}
}

// catalogView dibuja marca, tarea, estado, motivo de requerido, ayuda, motivo,
// campo o enlace y teclas en ese orden de lectura. El orden de reserva está en
// la prioridad de cada bloque, así el campo, el motivo, el enlace y las salidas
// sobreviven a un terminal bajo (S2, S5).
func (m *setupModel) catalogView() string {
	if m.phase == setupQuit || m.width < 1 || m.height < 1 {
		return ""
	}
	width, indent := m.assistantInset()
	screen := m.catalogScreen()
	rows := m.assistantFrame(screen.heading, width, indent)
	blocks := m.catalogBlocks(screen, width, indent)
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

// catalogBlocks compone los bloques del paso con su prioridad de reserva.
func (m *setupModel) catalogBlocks(screen setupScreen, width int, indent string) []assistantBlock {
	var blocks []assistantBlock
	add := func(rows []string, priority int) {
		if len(rows) > 0 {
			blocks = append(blocks, assistantBlock{variants: [][]string{rows}, priority: priority})
		}
	}
	wrap := func(text string) []string {
		return installIndent(installWrap(text, width), indent)
	}
	switch m.spotify {
	case setupSpotifyClientID:
		add(m.assistantStatusRows(screen.status, width, indent), 4)
		add(wrap(m.catalogTag()), 3)
		add(wrap(m.catalogRequiredSummary()), 3)
		add(wrap(screen.action), 6)
		add(wrap(screen.reason), 2)
		add(wrap(m.catalogRequiredNote()), 3)
		add(m.catalogSavedIDRows(width, indent), 5)
		add(m.catalogFieldRows(width, indent), 1)
	case setupSpotifySavedID:
		add(m.assistantStatusRows(screen.status, width, indent), 4)
		add(wrap(m.catalogTag()), 1)
		add(m.catalogSavedIDRows(width, indent), 4)
		add(wrap(screen.reason), 2)
		add(wrap(m.catalogRequiredSummary()), 5)
		add(wrap(m.catalogRequiredNote()), 3)
	case setupSpotifyFailed:
		add(m.assistantStatusRows(screen.status, width, indent), 1)
		add(wrap(screen.reason), 2)
		add(wrap(m.catalogTag()), 3)
		add(wrap(m.catalogRequiredSummary()), 3)
		add(wrap(screen.action), 4)
		add(wrap(m.catalogRequiredNote()), 3)
	default: // setupSpotifyPending
		add(m.assistantStatusRows(screen.status, width, indent), 4)
		if screen.link != "" {
			// El aviso de ampliar, el enlace etiquetado y la guía completa son
			// variantes del mismo bloque: la pantalla pide usar el enlace solo
			// cuando lo dibuja entero, y un enlace que no cabe no deja filas
			// sueltas (S3).
			blocks = append(blocks, assistantBlock{
				variants: assistantVariants(m.catalogLinkVariants(screen.link, width, indent)...),
				priority: 1,
				upgrade:  3,
			})
		} else {
			add(wrap(screen.action), 3)
		}
		add(wrap(screen.reason), 2)
	}
	core, compact := m.catalogHints()
	pack := func(set []string) []string {
		return installIndent(installGroups(set, " | ", width), indent)
	}
	withPrefs := append(append([]string{}, core...), m.preferenceHints(width)...)
	blocks = append(blocks, assistantBlock{
		variants: assistantVariants(pack(compact), pack(core), pack(withPrefs)),
		priority: 0,
		upgrade:  3,
	})
	return blocks
}
