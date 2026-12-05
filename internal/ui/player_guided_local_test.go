package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

// guidedLocalCoverTop devuelve la primera fila del bloque compacto de la
// carátula: la escena local lo dibuja en las cuatro filas que la ranura 7×4
// reserva, tanto dentro del panel como sin marco.
func guidedLocalCoverTop(t *testing.T, rows []string) int {
	t.Helper()
	for i, row := range rows {
		if strings.Contains(ansi.Strip(row), "┌─────┐") {
			return i
		}
	}
	t.Fatalf("the local scene has no compact cover:\n%s", strings.Join(rows, "\n"))
	return -1
}

func guidedLocalUpdate(t *testing.T, m *playerModel, msg tea.Msg) *playerModel {
	t.Helper()
	model, _ := m.Update(msg)
	player, ok := model.(*playerModel)
	if !ok {
		t.Fatalf("unexpected model %T", model)
	}
	return player
}

// TestGuidedLocalCompositionFollowsArtboard fija la composición local de la
// etapa 2 en los dos presets (S1, S2): contexto veraz y regla arriba, panel
// centrado de 96 columnas en panorámico, escena sin marco exterior en estrecho,
// y el orden del artboard —título, carátula y metadatos, estado aparte,
// progreso, cola numerada sencilla, nota y conexión— con la leyenda al pie.
func TestGuidedLocalCompositionFollowsArtboard(t *testing.T) {
	for _, size := range [][2]int{{108, 23}, {64, 22}} {
		w, h := size[0], size[1]
		for _, language := range []string{"es", "en"} {
			t.Run(fmt.Sprintf("%dx%d/%s", w, h, language), func(t *testing.T) {
				m := guidedSplitModel(t, w, h, language, false, "")
				rows := playerViewRows(t, m, w, h)
				view := strings.Join(rows, "\n")
				if len(rows) != h {
					t.Fatalf("height = %d, want %d", len(rows), h)
				}
				playerViewExactWidth(t, rows, w)
				want := map[string]struct {
					player, context, heading, note, connect, legend string
				}{
					"es": {"reproductor", "Reproducción local · catálogo opcional", "REPRODUCIENDO · SIN CATÁLOGO",
						"Sin catálogo: búsqueda, listas y edición no disponibles.", "Conectar catálogo",
						"? ayuda · q salir"},
					"en": {"player", "Local playback · catalog optional", "PLAYING · WITHOUT CATALOG",
						"Without catalog: search, playlists and editing unavailable.", "Connect catalog",
						"? help · q quit"},
				}[language]
				// La franja del asistente abre la escena; debajo van el contexto
				// veraz y su regla, sin anunciar una configuración que no ocurrió.
				if !strings.HasPrefix(rows[0], "Pulso") ||
					!strings.HasSuffix(strings.TrimRight(rows[0], " "), want.player) {
					t.Fatalf("banner = %q, want Pulso … %s", rows[0], want.player)
				}
				if strings.TrimSpace(rows[1]) != want.context {
					t.Fatalf("context row = %q, want %q", rows[1], want.context)
				}
				for _, fake := range []string{"Configuración completa", "se omite en próximos inicios", "Setup complete"} {
					if strings.Contains(view, fake) {
						t.Fatalf("the local scene invented setup completion %q:\n%s", fake, view)
					}
				}
				if strings.TrimSpace(rows[2]) != strings.Repeat("─", w) {
					t.Fatalf("the context is not separated by a full rule: %q", rows[2])
				}
				heading := playerViewFindRow(rows, want.heading)
				if heading < 0 {
					t.Fatalf("missing local heading %q:\n%s", want.heading, view)
				}
				cover := guidedLocalCoverTop(t, rows)
				if heading+2 != cover {
					t.Fatalf("heading %d and cover %d are not separated by one blank row", heading, cover)
				}
				// La cabecera del panel solo existe en panorámico; en estrecho no
				// hay marco exterior y el título se lee como una fila más.
				if w >= guidedLocalPanelWidth {
					indent := (w - guidedLocalPanelWidth) / 2
					if !strings.HasPrefix(rows[heading], strings.Repeat(" ", indent)+"┌─ ") {
						t.Fatalf("the panoramic panel is not centered at %d: %q", w, rows[heading])
					}
				} else {
					if strings.Contains(rows[heading], "┌") || strings.Contains(rows[heading], "│") {
						t.Fatalf("the narrow heading keeps an outer frame: %q", rows[heading])
					}
					for _, row := range rows {
						if strings.HasPrefix(ansi.Strip(row), "┌─") || strings.HasPrefix(ansi.Strip(row), "└") {
							t.Fatalf("the narrow local scene drew an enclosing box: %q", row)
						}
					}
				}
				// La carátula conserva la ranura compacta y los metadatos del
				// artboard; el estado va en su propia fila, debajo de la imagen.
				if !strings.Contains(rows[cover], "┌─────┐") || !strings.Contains(rows[cover+3], "└─────┘") {
					t.Fatalf("the compact cover is not four rows high:\n%s", view)
				}
				if !strings.Contains(rows[cover], "Estrechez de Corazón") ||
					!strings.Contains(rows[cover+1], "Los Prisioneros") ||
					!strings.Contains(rows[cover+2], "La Cultura de la Basura") {
					t.Fatalf("the cover metadata is not on its artboard rows:\n%s", view)
				}
				status := playerViewFindRow(rows, "● Reproduciendo")
				if language == "en" {
					status = playerViewFindRow(rows, "● Playing")
				}
				progress := playerViewFindRow(rows, "1:02 / 6:21 (-5:19)", "37%")
				queueLabel := map[string]string{"es": "COLA LOCAL", "en": "LOCAL QUEUE"}[language]
				queue := playerViewFindRow(rows, queueLabel)
				note := playerViewFindRow(rows, want.note)
				connect := playerViewFindRow(rows, want.connect)
				firstQueue := playerViewFindRow(rows, "Huelga de Dolores", "Los Miserables")
				secondQueue := playerViewFindRow(rows, "Mañana en el puerto", "Cuarteto Mistral")
				if status <= cover+3 {
					t.Fatalf("the playback state is not below the artwork: cover %d, status %d", cover, status)
				}
				if progress <= status || queue <= progress || firstQueue <= queue || secondQueue <= firstQueue ||
					note <= secondQueue || connect <= note {
					t.Fatalf("local section order is wrong: status %d, progress %d, queue %d, tracks %d/%d, note %d, connect %d",
						status, progress, queue, firstQueue, secondQueue, note, connect)
				}
				// Sin un hueco grande antes de la nota: entre la última pista y la
				// nota solo cabe el blanco natural.
				if note-secondQueue > 3 {
					t.Fatalf("the note is not tucked under the queue: %d -> %d", secondQueue, note)
				}
				if w >= guidedLocalPanelWidth {
					bottom := -1
					for i, row := range rows {
						if strings.Contains(row, "└") && strings.Contains(row, "┘") && !strings.Contains(row, "└─────┘") {
							bottom = i
						}
					}
					if bottom <= connect {
						t.Fatalf("the note and connect action must live inside the panel: connect %d, bottom %d", connect, bottom)
					}
				}
				// La cola es real y numerada; no se copian pistas de la maqueta.
				if !strings.Contains(rows[firstQueue], "1") || !strings.Contains(rows[secondQueue], "2") {
					t.Fatalf("the local queue lost its numbering:\n%s", view)
				}
				for _, absent := range []string{"Buscar:", "Search:", "BIBLIOTECA", "LIBRARY", "@usuario", "@user", "Pista de ejemplo"} {
					if strings.Contains(view, absent) {
						t.Fatalf("inactive catalog chrome %q in the local scene:\n%s", absent, view)
					}
				}
				// El pie conserva ayuda y salida reales; Esc no se anuncia como
				// salida porque dentro del espacio de trabajo no lo es.
				if !strings.Contains(rows[h-1], want.legend) || strings.Contains(rows[h-1], "Esc Salir") {
					t.Fatalf("the legend does not match the live bindings: %q", rows[h-1])
				}
			})
		}
	}
}

// TestGuidedLocalSixelAnchorMatchesCoverRows fija que la imagen gráfica se
// ancla a la primera celda que dibuja el respaldo, no a una fila fija heredada
// de la cabecera anterior, y que un cambio de progreso no la repinta.
func TestGuidedLocalSixelAnchorMatchesCoverRows(t *testing.T) {
	for _, size := range [][2]int{{108, 23}, {64, 22}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			fallback := strings.Split(ansi.Strip(guidedSplitModel(t, size[0], size[1], "en", false, "").View()), "\n")
			cover := guidedLocalCoverTop(t, fallback)
			column := 0
			for i, r := range []rune(fallback[cover]) {
				if r == '┌' {
					column = i + 1
					break
				}
			}
			if column == 0 {
				t.Fatalf("%dx%d has no fallback cell column:\n%s", size[0], size[1], strings.Join(fallback, "\n"))
			}
			m := coverSixelPlayer(t, size[0], size[1])
			view := m.View()
			rows := strings.Split(ansi.Strip(view), "\n")
			playerViewExactWidth(t, rows, size[0])
			last := coverSixelLastLine(view)
			if coverSixelImages(view) != 1 ||
				!strings.Contains(last, fmt.Sprintf("\x1b[%d;%dH", cover+1, column)) ||
				!strings.Contains(last, `"1;1;70;80`) {
				t.Fatalf("%dx%d anchored the image outside the fallback cell at %d/%d: %q",
					size[0], size[1], cover+1, column, last)
			}
			if !strings.Contains(m.sixel.damage, fmt.Sprintf("|%d;%d|", cover+1, column)) ||
				!strings.Contains(m.sixel.damage, "|70x80|") {
				t.Fatalf("%dx%d damage does not follow the same geometry: %q", size[0], size[1], m.sixel.damage)
			}
			if strings.Contains(view, coverInitialsTop(playerArtCompact)) {
				t.Fatalf("%dx%d drew the initials over the image", size[0], size[1])
			}
			before := m.sixel.damage
			m.state.PositionMS += 30000
			if updated := m.View(); updated == view || m.sixel.damage != before {
				t.Fatalf("%dx%d repainted the artwork for a progress-only change", size[0], size[1])
			}
		})
	}
}

// TestGuidedLocalQueueKeepsSelectionAndPlayingIndependent fija que la cola
// numerada conserva el marcador de la fila elegida y la marca de la pista que
// suena por separado, también al salir de la tabla: el foco no borra la marca
// de reproducción ni la selección se confunde con ella.
func TestGuidedLocalQueueKeepsSelectionAndPlayingIndependent(t *testing.T) {
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
	m := guidedSplitModel(t, 64, 22, "es", false, "")
	m.state.Queue[0].URI = m.state.Track.URI
	rows := playerViewRows(t, m, 64, 22)
	first := playerViewFindRow(rows, "Huelga de Dolores", "▶")
	second := playerViewFindRow(rows, "Mañana en el puerto")
	if first < 0 || second < 0 || first == second {
		t.Fatalf("the live queue mark is missing:\n%s", strings.Join(rows, "\n"))
	}
	raw := strings.Split(m.View(), "\n")
	if !strings.Contains(raw[first], ";48;2;163;236;250m") {
		t.Fatalf("the selected row is not inverse while the table has focus: %q", raw[first])
	}
	m = guidedLocalUpdate(t, m, tea.KeyMsg{Type: tea.KeyDown})
	rows = playerViewRows(t, m, 64, 22)
	raw = strings.Split(m.View(), "\n")
	first = playerViewFindRow(rows, "Huelga de Dolores", "▶")
	second = playerViewFindRow(rows, "Mañana en el puerto")
	if first < 0 || second < 0 || !strings.Contains(raw[second], ";48;2;163;236;250m") ||
		strings.Contains(raw[first], ";48;2;163;236;250m") {
		t.Fatalf("the selection did not move to the second queue row:\n%s", strings.Join(rows, "\n"))
	}
	// Al salir de la tabla la selección deja de invertirse, pero la pista que
	// suena conserva su marca.
	m = guidedLocalUpdate(t, m, playerViewKey("l"))
	rows = playerViewRows(t, m, 64, 22)
	raw = strings.Split(m.View(), "\n")
	first = playerViewFindRow(rows, "Huelga de Dolores", "▶")
	second = playerViewFindRow(rows, "Mañana en el puerto")
	if first < 0 || second < 0 || strings.Contains(raw[first], ";48;2;163;236;250m") ||
		strings.Contains(raw[second], ";48;2;163;236;250m") {
		t.Fatalf("the queue kept the inverse selection outside the table:\n%s", strings.Join(rows, "\n"))
	}
	if !strings.Contains(rows[first], "▶") {
		t.Fatalf("the live mark disappeared with the focus: %q", rows[first])
	}
}

// TestGuidedLocalNoticeAndResize conserva el aviso real y el orden al cambiar
// de tamaño: el panel y la escena sin marco se dibujan igual que abiertos
// directamente, sin perder la cola ni la acción de conexión (S1, S2).
func TestGuidedLocalNoticeAndResize(t *testing.T) {
	m := guidedSplitModel(t, 64, 22, "es", false, "Reintentando Soloist")
	rows := playerViewRows(t, m, 64, 22)
	view := strings.Join(rows, "\n")
	for _, want := range []string{"Reintentando Soloist", "Huelga de Dolores", "Mañana en el puerto",
		"Sin catálogo: búsqueda, listas y edición no disponibles.", "Conectar catálogo"} {
		if !strings.Contains(view, want) {
			t.Fatalf("the narrow local scene lost %q with a notice:\n%s", want, view)
		}
	}
	if playerViewFindRow(rows, "Reintentando Soloist") > playerViewFindRow(rows, "Conectar catálogo") {
		t.Fatalf("the notice moved below the connection action:\n%s", view)
	}
	moved := playerViewRows(t, m, 108, 23)
	fresh := playerViewRows(t, guidedSplitModel(t, 108, 23, "es", false, "Reintentando Soloist"), 108, 23)
	if strings.Join(moved, "\n") != strings.Join(fresh, "\n") {
		t.Fatalf("resizing to the panoramic panel differs from a fresh view:\n--- moved\n%s\n--- fresh\n%s",
			strings.Join(moved, "\n"), strings.Join(fresh, "\n"))
	}
	back := playerViewRows(t, m, 64, 22)
	for _, row := range back {
		if strings.HasPrefix(ansi.Strip(row), "┌─") || strings.HasPrefix(ansi.Strip(row), "└") {
			t.Fatalf("resizing back kept an enclosing box: %q", row)
		}
	}
	if strings.Join(back, "\n") != strings.Join(playerViewRows(t, guidedSplitModel(t, 64, 22, "es", false, "Reintentando Soloist"), 64, 22), "\n") {
		t.Fatal("resizing back to the narrow preset is not the fresh borderless scene")
	}
}

// TestGuidedLocalPausedAndDisconnected mantiene los estados reales: la
// cabecera y el estado cambian con Soloist, la desconexión retira los datos
// viejos de reproducción y la cola no disponible, y la conexión sigue ahí.
func TestGuidedLocalPausedAndDisconnected(t *testing.T) {
	m := guidedSplitModel(t, 64, 22, "en", false, "")
	paused := guidedSplitState("")
	paused.Status = "paused"
	m.pending = true
	m.Update(playerViewState{state: paused, ok: true})
	rows := playerViewRows(t, m, 64, 22)
	view := strings.Join(rows, "\n")
	if !strings.Contains(view, "PAUSED · WITHOUT CATALOG") || !strings.Contains(view, "● Paused") ||
		!strings.Contains(view, "1:02 / 6:21 (-5:19)") || !strings.Contains(view, "Connect catalog") {
		t.Fatalf("the paused local scene lost real state:\n%s", view)
	}

	offline := guidedSplitState("")
	offline.Status, offline.Connected = "playing", false
	m.pending = true
	m.Update(playerViewState{state: offline, ok: true})
	rows = playerViewRows(t, m, 64, 22)
	view = strings.Join(rows, "\n")
	if !strings.Contains(view, "DISCONNECTED · WITHOUT CATALOG") || !strings.Contains(view, "● Disconnected") ||
		!strings.Contains(view, "Queue unavailable") || !strings.Contains(view, "Connect catalog") {
		t.Fatalf("the disconnected local scene lost its state:\n%s", view)
	}
	if strings.Contains(view, "Volume") || strings.Contains(view, coverInitialsTop(playerArtCompact)) ||
		strings.Contains(view, "Huelga de Dolores") {
		t.Fatalf("the disconnected local scene kept stale playback details:\n%s", view)
	}
}

// TestGuidedLocalKeepsQueueAndNoticeAtFloorHeight fija que la reserva de la
// cola no se paga con el aviso real ni con la conexión en el piso de 22 filas:
// las dos pistas y las tres filas del aviso caben sin recortes.
func TestGuidedLocalKeepsQueueAndNoticeAtFloorHeight(t *testing.T) {
	notice := strings.Repeat("Retrying Soloist. ", 12)
	for _, size := range [][2]int{{96, 22}, {108, 22}, {64, 22}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			m := guidedSplitModel(t, size[0], size[1], "en", false, notice)
			rows := playerViewRows(t, m, size[0], size[1])
			view := strings.Join(rows, "\n")
			for _, want := range []string{"Huelga de Dolores", "Mañana en el puerto",
				"Without catalog: search, playlists and editing unavailable.", "Connect catalog"} {
				if !strings.Contains(view, want) {
					t.Fatalf("%dx%d lost %q with a long notice:\n%s", size[0], size[1], want, view)
				}
			}
			noticeRows := 0
			for _, row := range rows {
				if strings.Contains(row, "Retrying Soloist") {
					noticeRows++
				}
			}
			if noticeRows != 3 {
				t.Fatalf("%dx%d kept %d notice rows, want the 3-row cap:\n%s", size[0], size[1], noticeRows, view)
			}
			if playerViewFindRow(rows, "Retrying Soloist") > playerViewFindRow(rows, "Connect catalog") {
				t.Fatalf("%dx%d moved the notice below the connection action:\n%s", size[0], size[1], view)
			}
		})
	}
}

// TestGuidedLocalBannerRestoresSetupBranding fija la cabecera del artboard:
// una franja de ancho completo con Pulso y el contexto localizado del
// reproductor, encima de la línea de contexto veraz y su regla, en los dos
// presets y con el acento del tema compartido con Configuración.
func TestGuidedLocalBannerRestoresSetupBranding(t *testing.T) {
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
	accents := map[string]string{
		"standard": ";48;2;97;214;238m",
		"dark":     ";48;2;96;165;250m",
		"light":    ";48;2;29;78;216m",
	}
	for _, theme := range []string{"standard", "dark", "light"} {
		for _, size := range [][2]int{{108, 23}, {64, 22}} {
			for _, language := range []string{"es", "en"} {
				t.Run(fmt.Sprintf("%s/%dx%d/%s", theme, size[0], size[1], language), func(t *testing.T) {
					m := guidedSplitModel(t, size[0], size[1], language, false, "")
					m.preferences.Theme = theme
					raw := strings.Split(m.View(), "\n")
					rows := strings.Split(ansi.Strip(m.View()), "\n")
					player := map[string]string{"es": "reproductor", "en": "player"}[language]
					context := map[string]string{
						"es": "Reproducción local · catálogo opcional",
						"en": "Local playback · catalog optional",
					}[language]
					heading := map[string]string{
						"es": "REPRODUCIENDO · SIN CATÁLOGO",
						"en": "PLAYING · WITHOUT CATALOG",
					}[language]
					if !strings.HasPrefix(rows[0], "Pulso") ||
						!strings.HasSuffix(strings.TrimRight(rows[0], " "), player) {
						t.Fatalf("local banner = %q, want Pulso … %s", rows[0], player)
					}
					if !strings.Contains(raw[0], accents[theme]) {
						t.Fatalf("local banner does not use the %s accent: %q", theme, raw[0])
					}
					for _, absent := range []string{" · catálogo", " · catalog"} {
						if strings.Contains(rows[0], absent) {
							t.Fatalf("local banner invented a catalog suffix: %q", rows[0])
						}
					}
					if strings.TrimSpace(rows[1]) != context {
						t.Fatalf("context row = %q, want %q", rows[1], context)
					}
					if strings.TrimSpace(rows[2]) != strings.Repeat("─", size[0]) {
						t.Fatalf("context rule = %q", rows[2])
					}
					if at := playerViewFindRow(rows, heading); at <= 2 {
						t.Fatalf("the local scene starts at row %d, want it below the header:\n%s", at, strings.Join(rows, "\n"))
					}
					playerViewExactWidth(t, rows, size[0])
				})
			}
		}
	}
}

// TestGuidedLocalTallPanelShowsQueue verifica que la cola puede ocupar las
// filas extra de una ventana alta sin necesidad de mover el cursor.
func TestGuidedLocalTallPanelShowsQueue(t *testing.T) {
	m := guidedSplitModel(t, 120, 40, "en", false, "")
	track := m.state.Queue[0]
	m.state.Queue = nil
	for i := 1; i <= 12; i++ {
		track.Title = fmt.Sprintf("Queue fixture %02d", i)
		m.state.Queue = append(m.state.Queue, track)
	}
	rows := playerViewRows(t, m, 120, 40)
	for i := 1; i <= 12; i++ {
		if playerViewFindRow(rows, fmt.Sprintf("Queue fixture %02d", i)) < 0 {
			t.Errorf("queue track %d is hidden in the tall panel", i)
		}
	}
	if playerViewFindRow(rows, "Connect catalog") < 0 {
		t.Fatal("growing the queue hid the catalog connection action")
	}
}

// TestGuidedLocalPanelHeightPolicy fija el alto del panel para una cola corta:
// 17 en el piso de 22 filas y 18 a 108×23 o más alto.
func TestGuidedLocalPanelHeightPolicy(t *testing.T) {
	for _, probe := range []struct{ width, height, want int }{
		{96, 22, 17},
		{108, 22, 17},
		{108, 23, 18},
		{120, 30, 18},
	} {
		t.Run(fmt.Sprintf("%dx%d", probe.width, probe.height), func(t *testing.T) {
			rows := playerViewRows(t, guidedSplitModel(t, probe.width, probe.height, "es", false, ""), probe.width, probe.height)
			indent := strings.Repeat(" ", (probe.width-guidedLocalPanelWidth)/2)
			top := playerViewFindRow(rows, indent+"┌─ ")
			bottom := -1
			for i, row := range rows {
				if strings.HasPrefix(row, indent+"└") {
					bottom = i
				}
			}
			if top < 0 || bottom < top {
				t.Fatalf("%dx%d has no %d-row local panel: top %d, bottom %d\n%s",
					probe.width, probe.height, probe.want, top, bottom, strings.Join(rows, "\n"))
			}
			if got := bottom - top + 1; got != probe.want {
				t.Fatalf("%dx%d panel height = %d, want %d\n%s", probe.width, probe.height, got, probe.want, strings.Join(rows, "\n"))
			}
		})
	}
}

// TestGuidedLocalSearchKeepsFloorData fija que la búsqueda enfocada no quita
// las dos pistas, el aviso real ni la conexión en el piso de 22 filas: el
// blanco opcional bajo el borde o la cabecera se difiere primero.
func TestGuidedLocalSearchKeepsFloorData(t *testing.T) {
	notice := strings.Repeat("Retrying Soloist. ", 12)
	for _, size := range [][2]int{{96, 22}, {108, 22}, {64, 22}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			m := guidedSplitModel(t, size[0], size[1], "en", false, notice)
			m = guidedLocalUpdate(t, m, playerViewKey("/"))
			rows := playerViewRows(t, m, size[0], size[1])
			view := strings.Join(rows, "\n")
			for _, want := range []string{"Huelga de Dolores", "Mañana en el puerto",
				"Without catalog: search, playlists and editing unavailable.", "Connect catalog", "Search: "} {
				if !strings.Contains(view, want) {
					t.Fatalf("%dx%d lost %q with focused search:\n%s", size[0], size[1], want, view)
				}
			}
			noticeRows := 0
			for _, row := range rows {
				if strings.Contains(row, "Retrying Soloist") {
					noticeRows++
				}
			}
			if noticeRows != 3 {
				t.Fatalf("%dx%d kept %d notice rows, want 3:\n%s", size[0], size[1], noticeRows, view)
			}
		})
	}
}
