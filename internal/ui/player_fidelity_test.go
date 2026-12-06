package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func TestPlayerFidelityPresets(t *testing.T) {
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
	// El piso de 60×22 entra en el recorrido: la única escena debe sostenerse
	// también en el tamaño admitido más pequeño (S6).
	for _, size := range [][2]int{{108, 23}, {64, 22}, {60, 22}} {
		w, h := size[0], size[1]
		for _, catalog := range []bool{true, false} {
			t.Run(fmt.Sprintf("%dx%d/catalog=%t", w, h, catalog), func(t *testing.T) {
				m := guidedSplitModel(t, w, h, "es", catalog, "")
				if catalog {
					// Dos títulos iguales no identifican la pista que suena.
					m.library.tracks[0].Name = m.library.tracks[1].Name
				}
				raw := strings.Split(m.View(), "\n")
				rows := strings.Split(ansi.Strip(m.View()), "\n")
				if len(rows) != h {
					t.Fatalf("height = %d, want %d", len(rows), h)
				}
				playerViewExactWidth(t, rows, w)
				// Las dos variantes comparten la única escena: el mismo banner con
				// la zona enfocada y la paleta del asistente (S5, S6). Con lista
				// abierta la tabla muestra pistas; sin fuente, la cola real.
				bannerZone := "reproductor | Cola"
				if catalog {
					bannerZone = "reproductor | Pistas"
				}
				if !strings.HasPrefix(rows[0], "Pulso") || !strings.HasSuffix(strings.TrimRight(rows[0], " "), bannerZone) ||
					!strings.Contains(raw[0], ";48;2;97;214;238m") || !strings.Contains(raw[1], ";48;2;17;23;32m") {
					t.Errorf("guided header/palette: %q / %q", raw[0], raw[1])
				}
				// Lipgloss/termenv redondea algunos canales al emitir TrueColor.
				for _, tone := range []string{"38;2;231;238;248;", "38;2;152;165;184;", "38;2;123;138;159;", "38;2;52;64;81;"} {
					if !strings.Contains(strings.Join(raw[1:], "\n"), tone) {
						t.Errorf("missing Standard ANSI role %s", tone)
					}
				}
				view := strings.Join(rows, "\n")
				t.Logf("\n%s", view)
				for _, want := range []string{"Reproduciendo", "1:02 / 6:21 (-5:19)", "37%", "Huelga de Dolores", coverInitialsTop(playerArtCompact)} {
					if !strings.Contains(view, want) {
						t.Errorf("missing %q", want)
					}
				}
				if footer := rows[h-1]; !strings.Contains(footer, "Pausa: Espacio") || !strings.Contains(footer, "10 s: ← →") || !strings.Contains(footer, "Salir: q") {
					t.Errorf("untruthful legend: %q", footer)
				}
				if catalog {
					playing := playerViewFindRow(rows, "▶", "sonando", m.library.tracks[1].Name)
					focused := playerViewFindRow(rows, "›", "en foco", m.library.tracks[0].Name)
					if playing < 0 || focused < 0 || playing == focused || strings.Count(view, "sonando") != 1 {
						t.Fatalf("playing (%d) and focus (%d) must be independent", playing, focused)
					}
					if !strings.Contains(raw[playing], "\x1b[38;2;126;217;160;") || !strings.Contains(raw[focused], ";48;2;163;236;250m") {
						t.Errorf("playing and focus colors missing: %q / %q", raw[playing], raw[focused])
					}
					m.Update(tea.KeyMsg{Type: tea.KeyDown})
					if playerViewFindRow(strings.Split(ansi.Strip(m.View()), "\n"), "▶", "sonando", "en foco") < 0 {
						t.Error("the same row can be playing and focused")
					}
					for _, key := range []tea.KeyMsg{playerViewKey("/"), playerViewKey("q")} {
						m.Update(key)
					}
					if view := ansi.Strip(m.View()); !strings.Contains(view, "Buscar: q_") || !strings.Contains(view, "Salir: Ctrl+C") || strings.Contains(view, "Salir: q") {
						t.Fatal("search did not consume q as text and update the legend")
					}
					m.Update(tea.KeyMsg{Type: tea.KeyEsc})
					if view := ansi.Strip(m.View()); !strings.Contains(view, "sonando · en foco") || !strings.Contains(view, "Salir: q") {
						t.Fatal("Esc did not restore table focus and the ordinary legend")
					}
				} else {
					// Sin fuente la única escena es honesta: el estado nombra el
					// catálogo por conectar, la biblioteca ofrece la conexión y no
					// hay pista, cuenta, lista ni copia de la escena retirada.
					// Sin fuente la única escena es honesta: el indicador sigue la
					// conexión real de la reproducción y la biblioteca ofrece conectar.
					for _, want := range []string{"● Conectado", "Sin Spotify. Enter: conectar"} {
						if !strings.Contains(view, want) {
							t.Errorf("missing the honest catalog state %q", want)
						}
					}
					for _, absent := range []string{"@usuario", "catálogo activo", "PISTAS ·", "Jazz",
						"COLA LOCAL", "SIN CATÁLOGO", "Reproducción local"} {
						if strings.Contains(view, absent) {
							t.Errorf("invented or removed copy: %q", absent)
						}
					}
					// Sin lista abierta la tabla muestra la cola real, que también
					// se resume en su zona: basta con que se liste.
					if strings.Count(view, "Huelga de Dolores") < 1 {
						t.Error("the real queue is not listed")
					}
				}
			})
		}
	}
}

// TestPlayerGuidedLegendIsOneLeftList fija la leyenda del pie (T5, S6): una
// sola lista alineada a la izquierda con la acción primero y la tecla después,
// cada elemento entero o ausente y ningún grupo en la mitad derecha.
func TestPlayerGuidedLegendIsOneLeftList(t *testing.T) {
	for _, probe := range []struct {
		name          string
		width, height int
		language      string
		want          string
	}{
		{"108x23-es", 108, 23, "es", "Pausa: Espacio | 10 s: ← → | Biblioteca: l | Buscar: / | Cola: c | Ayuda: ? | Salir: q"},
		{"108x23-en", 108, 23, "en", "Pause: Space | 10 s: ← → | Library: l | Search: / | Queue: c | Help: ? | Quit: q"},
		// La secuencia manda: Buscar no cabe y la lista se detiene ahí, sin
		// traer un elemento posterior como Cola.
		{"64x22-es", 64, 22, "es", "Pausa: Espacio | 10 s: ← → | Biblioteca: l | Salir: q"},
		{"64x22-en", 64, 22, "en", "Pause: Space | 10 s: ← → | Library: l | Search: / | Quit: q"},
		{"60x22-es", 60, 22, "es", "Pausa: Espacio | 10 s: ← → | Biblioteca: l | Salir: q"},
	} {
		t.Run(probe.name, func(t *testing.T) {
			m := guidedSplitModel(t, probe.width, probe.height, probe.language, true, "")
			legend := strings.TrimRight(strings.Split(ansi.Strip(m.View()), "\n")[probe.height-1], " ")
			if legend != probe.want {
				t.Fatalf("legend %q, want %q", legend, probe.want)
			}
			if strings.Contains(legend, "  ") {
				t.Fatalf("the legend left a spread gap: %q", legend)
			}
			// En pausa la primera acción vuelve a Reproducir con la misma tecla.
			m.state.Status = "paused"
			paused := strings.TrimRight(strings.Split(ansi.Strip(m.View()), "\n")[probe.height-1], " ")
			if !strings.HasPrefix(paused, m.text("Play", "Reproducir")+": "+m.text("Space", "Espacio")) {
				t.Fatalf("paused legend %q does not start with the play item", paused)
			}
		})
	}
}

// TestPlayerGuidedSearchFocusLegendListsFieldKeys fija la variante con el
// campo de búsqueda enfocado (T5, S6): la leyenda nombra solo las teclas que
// de verdad funcionan ahí, con la acción primero.
func TestPlayerGuidedSearchFocusLegendListsFieldKeys(t *testing.T) {
	for _, probe := range []struct {
		name, language, want string
	}{
		{"es", "es", "Buscar: Enter | Volver: Esc | Salir: Ctrl+C"},
		{"en", "en", "Search: Enter | Back: Esc | Quit: Ctrl+C"},
	} {
		t.Run(probe.name, func(t *testing.T) {
			m := guidedSplitModel(t, 108, 23, probe.language, true, "")
			m.Update(playerViewKey("/"))
			legend := strings.TrimRight(strings.Split(ansi.Strip(m.View()), "\n")[22], " ")
			if legend != probe.want {
				t.Fatalf("search-focus legend %q, want %q", legend, probe.want)
			}
			for _, gone := range []string{"Pausa", "Biblioteca", "Espacio", "Salir: q", "q quit"} {
				if strings.Contains(legend, gone) {
					t.Fatalf("search-focus legend still carries %q: %q", gone, legend)
				}
			}
		})
	}
}

// TestPlayerGuidedSaveLegendListsPanelKeys fija la variante del selector de
// guardado (T5, S6): `Esc` cierra el panel, `?` abre la ayuda y `q` sigue
// saliendo, siempre con la acción primero.
func TestPlayerGuidedSaveLegendListsPanelKeys(t *testing.T) {
	for _, probe := range []struct {
		name, language, want string
	}{
		{"es", "es", "Cerrar: Esc | Ayuda: ? | Salir: q"},
		{"en", "en", "Close: Esc | Help: ? | Quit: q"},
	} {
		t.Run(probe.name, func(t *testing.T) {
			m, _, _ := libraryNewPlayer(t, 108, 23, preferences{Language: probe.language}, guidedSplitState(""),
				newSaveFake(libraryPlaylistsFixture()), nil, "")
			opened, cmd := libraryOpenFirst(t, m)
			m = librarySettle(t, opened, cmd)
			player := m.(*playerModel)
			player.Update(playerViewKey("a"))
			if player.saveTo.phase == saveIdle {
				t.Fatal("the save chooser did not open")
			}
			m = player
			legend := strings.TrimRight(strings.Split(ansi.Strip(m.View()), "\n")[22], " ")
			if legend != probe.want {
				t.Fatalf("save legend %q, want %q", legend, probe.want)
			}
		})
	}
}

// TestPlayerFidelityCatalogLayoutWithoutASource fija la única escena (S6): un
// reproductor construido sin catálogo dibuja la composición del catálogo con la
// llamada de conexión en la biblioteca y una franja de transporte operativa, en
// los dos presets y en el piso de 60×22, sin copia de la escena retirada.
func TestPlayerFidelityCatalogLayoutWithoutASource(t *testing.T) {
	for _, size := range [][2]int{{108, 23}, {64, 22}, {60, 22}} {
		w, h := size[0], size[1]
		t.Run(fmt.Sprintf("%dx%d", w, h), func(t *testing.T) {
			calls := 0
			fake := func(context.Context, string, func(string)) (CatalogAPI, error) {
				calls++
				return nil, errors.New("fixture refused the connection")
			}
			m, commands, _ := libraryNewPlayer(t, w, h, preferences{Language: "en"}, guidedSplitState(""), nil, fake, "fixture-client")
			view := ansi.Strip(m.View())
			rows := strings.Split(view, "\n")
			// La única escena: banner con la zona enfocada y franja real de
			// transporte. Sin lista abierta la tabla muestra la cola.
			if !strings.HasPrefix(rows[0], "Pulso") || !strings.HasSuffix(strings.TrimRight(rows[0], " "), "player | Queue") {
				t.Fatalf("the guided layout lost its banner: %q", rows[0])
			}
			if playerViewFindRow(rows, "● Playing") < 0 || playerViewFindRow(rows, "● Connected") < 0 ||
				playerViewFindRow(rows, "1:02 / 6:21 (-5:19)") < 0 || playerViewFindRow(rows, "Volume 37%") < 0 {
				t.Fatalf("the transport strip is missing or mute:\n%s", view)
			}
			for _, gone := range []string{"ithout catalog", "in catálogo", "Local playback", "Reproducción local",
				"LOCAL QUEUE", "COLA LOCAL", "Connect catalog · l then Enter", "Conectar catálogo · l"} {
				if strings.Contains(view, gone) {
					t.Fatalf("removed scene copy survived: %q:\n%s", gone, view)
				}
			}
			// El indicador sigue la conexión real de la reproducción aunque no
			// haya fuente del catálogo; la llamada de conexión dice lo del catálogo.
			if !strings.Contains(view, "● Connected") || strings.Contains(view, "● Disconnected") ||
				!strings.Contains(view, "No Spotify. Enter: connect") {
				t.Fatalf("the honest connection state is missing:\n%s", view)
			}
			m, _ = m.Update(playerViewKey("l"))
			m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			m = librarySettle(t, m, cmd)
			// La columna panorámica envuelve la frase completa con su garantía; el
			// selector estrecho usa la variante breve que cabe sin cortar palabras.
			retry := "Spotify unavailable; playback works."
			if w < playerSplitWideWidth {
				retry = "Spotify unavailable. Enter: retry."
			}
			if calls != 1 || !strings.Contains(ansi.Strip(m.View()), retry) {
				t.Fatalf("connect action did not preserve the retry (%d calls):\n%s", calls, ansi.Strip(m.View()))
			}
			for _, step := range []struct {
				key  tea.KeyMsg
				want string
			}{
				{playerViewKey(" "), "pause"},
				{tea.KeyMsg{Type: tea.KeyRight}, "seek"},
				{playerViewKey("+"), "set_volume"},
				{playerViewKey("n"), "skip_next"},
				{playerViewKey("b"), "skip_prev"},
			} {
				m, _ = m.Update(step.key)
				select {
				case command := <-commands:
					if command.Name != step.want || (step.want == "seek" && command.PositionMS != 72000) ||
						(step.want == "set_volume" && command.Volume != 42) {
						t.Fatalf("%v sent %+v, want %s", step.key, command, step.want)
					}
				default:
					t.Fatalf("%v sent no transport command", step.key)
				}
			}
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
			if view := ansi.Strip(m.View()); !strings.Contains(view, "Volume 42%") || !strings.Contains(view, "1:12") {
				t.Fatal("Esc exited playback or seek/volume feedback is missing")
			}
			m, cmd = m.Update(playerViewKey("q"))
			if cmd == nil || m.View() != "" {
				t.Fatal("q advertised in the legend did not quit")
			}
		})
	}
}

// TestPlayerFidelityEmptySessionWithoutSource fija que una sesión sin catálogo
// ni cola no deja huecos ni pánico en la única escena, tampoco en el tamaño
// admitido más pequeño (S6): la franja, el estado honesto y la llamada de
// conexión siguen ahí y no se inventa ninguna pista.
func TestPlayerFidelityEmptySessionWithoutSource(t *testing.T) {
	for _, size := range [][2]int{{108, 23}, {64, 22}, {60, 22}} {
		w, h := size[0], size[1]
		t.Run(fmt.Sprintf("%dx%d", w, h), func(t *testing.T) {
			state := guidedSplitState("")
			state.Queue = nil
			state.PlaylistContext = ""
			// La entrega del asistente conserva la autorización pendiente: la
			// llamada de conexión vive en la biblioteca aunque no haya catálogo.
			authorize := func(context.Context, string, func(string)) (CatalogAPI, error) {
				return nil, errors.New("offline fixture")
			}
			m, _, _ := libraryNewPlayer(t, w, h, preferences{Language: "en"}, state, nil, authorize, "fixture-client")
			rows := playerViewRows(t, m, w, h)
			view := strings.Join(rows, "\n")
			if playerViewFindRow(rows, "● Playing") < 0 || playerViewFindRow(rows, "● Connected") < 0 ||
				playerViewFindRow(rows, "1:02 / 6:21 (-5:19)") < 0 {
				t.Fatalf("the transport strip disappeared without a queue:\n%s", view)
			}
			for _, want := range []string{"● Connected", "No Spotify. Enter: connect"} {
				if !strings.Contains(view, want) {
					t.Errorf("missing %q in the empty session:\n%s", want, view)
				}
			}
			if strings.Contains(view, "● Disconnected") {
				t.Errorf("the empty session denied the live connection:\n%s", view)
			}
			for _, gone := range []string{"ithout catalog", "LOCAL QUEUE", "Connect catalog · l then Enter"} {
				if strings.Contains(view, gone) {
					t.Errorf("removed scene copy survived: %q:\n%s", gone, view)
				}
			}
		})
	}
}

func TestPlayerFidelityThemesAndNarrowQueue(t *testing.T) {
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
	for _, size := range [][2]int{{108, 23}, {64, 22}} {
		for _, theme := range []string{"standard", "dark", "light"} {
			t.Run(fmt.Sprintf("%dx%d/%s", size[0], size[1], theme), func(t *testing.T) {
				m := guidedSplitModel(t, size[0], size[1], "en", true, "")
				m.preferences.Theme = theme
				m.state.Queue = append(m.state.Queue, playerTrack{Title: "Third queued track", DurationMS: 310000}, playerTrack{Title: "Fourth queued track"})
				raw := strings.Split(m.View(), "\n")
				rows := strings.Split(ansi.Strip(m.View()), "\n")
				playerViewExactWidth(t, rows, size[0])
				want := map[string]string{"standard": ";48;2;97;214;238m", "dark": ";48;2;96;165;250m", "light": ";48;2;29;78;216m"}[theme]
				if !strings.Contains(raw[0], want) || !strings.HasSuffix(rows[0], "player | Tracks") {
					t.Errorf("%s header does not use expected %s: %q", theme, want, raw[0])
				}
				if size[0] == 64 {
					first := playerViewFindRow(rows, "QUEUE", "Huelga de Dolores", "Mañana en el puerto")
					second := playerViewFindRow(rows, "Third queued track", "5:10", "+1 more")
					if first < 0 || second != first+1 || playerViewFindRow(rows, "Fourth queued track") >= 0 {
						t.Fatal("expected a two-stage summary with two titles, a dated third and the remaining count")
					}
				}
			})
		}
	}
}

func TestPlayerFidelityPauseAndDisconnect(t *testing.T) {
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
	for _, size := range [][2]int{{108, 23}, {64, 22}} {
		m := guidedSplitModel(t, size[0], size[1], "en", true, "")
		for _, step := range []struct {
			status, label, color string
			connected            bool
		}{
			{"paused", "Paused", "#e8c56f", true},
			{"playing", "Disconnected", "#ef8f8f", false},
		} {
			// La última muestra puede traer datos de una pista aunque Soloist ya
			// no esté conectado: un cuadro sin sesión no debe anunciarlos.
			state := guidedSplitState("")
			state.Status, state.Connected = step.status, step.connected
			m.pending = true
			m.Update(playerViewState{state: state, ok: true})
			view := m.View()
			rows := strings.Split(view, "\n")
			row := playerViewFindRow(rows, "● "+step.label)
			color := termenv.TrueColor.Color(step.color).Sequence(false)
			if row < 0 || !strings.Contains(rows[row], color+";") || strings.Contains(ansi.Strip(view), " playing") {
				t.Fatalf("%dx%d rendered a false status or tone: %s", size[0], size[1], view)
			}
			foot := ansi.Strip(rows[size[1]-1])
			if step.connected {
				if !strings.Contains(foot, "Play: Space") || !strings.Contains(ansi.Strip(view), "1:02 / 6:21 (-5:19)") {
					t.Fatal("pause lost resume or the last known playhead")
				}
			} else if plain := ansi.Strip(view); strings.Contains(foot, "Space") || strings.Contains(plain, "Volume 37%") ||
				strings.Contains(plain, coverInitialsTop(playerArtCompact)) || !strings.Contains(plain, "Queue unavailable") {
				t.Fatal("disconnected view retained stale playback details")
			}
		}
	}
}

func TestPlayerFidelitySixelPlacement(t *testing.T) {
	for _, size := range [][2]int{{108, 23}, {64, 22}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			// Sin catálogo la franja conserva la misma geometría: la imagen se
			// ancla en la primera fila real de la franja (S6).
			m := coverSixelPlayer(t, size[0], size[1])
			label, row, column := "● Playing", 1, coverSixelColumn
			view := m.View()
			rows := strings.Split(ansi.Strip(view), "\n")
			playerViewExactWidth(t, rows, size[0])
			top := playerViewFindRow(rows, label)
			last := coverSixelLastLine(view)
			if top < 0 || coverSixelImages(view) != 1 || !strings.Contains(last, fmt.Sprintf("\x1b[%d;%dH", top+row, column)) ||
				!strings.Contains(last, `"1;1;70;80`) || strings.Contains(view, coverInitialsTop(playerArtCompact)) {
				t.Fatalf("incorrect guided cover placement/raster at top %d: %q", top, last)
			}
			before := m.sixel.damage
			m.state.PositionMS += 30000
			updated := m.View()
			if updated == view {
				t.Fatal("the progress did not change the view")
			}
			// La franja comparte la última fila de la carátula con el progreso: el
			// texto de esa fila también debe repintarse.
			if m.sixel.damage == before || !strings.Contains(ansi.Strip(m.sixel.damage), "0:30 / 6:21") {
				t.Fatal("the strip damage did not follow its progress row")
			}
		})
	}
}

// TestPlayerGuidedPaletteMatchesSetup exige que la escena guiada del
// reproductor pinte cada rol con la paleta por tema del asistente (S2):
// superficie, regla, éxito, aviso y leyenda deben coincidir en los tres temas,
// y los valores exclusivos de la paleta de preferencias no pueden volver.
func TestPlayerGuidedPaletteMatchesSetup(t *testing.T) {
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
	for _, theme := range []string{"standard", "dark", "light"} {
		t.Run(theme, func(t *testing.T) {
			setup := setupModel{preferences: preferences{Language: "en", Theme: theme}}
			p := setup.guidedColors()
			triple := func(hex string) string {
				painted := lipgloss.NewStyle().Foreground(lipgloss.Color(hex)).Render("x")
				return strings.TrimSuffix(strings.TrimPrefix(painted, "\x1b[38;2;"), "mx\x1b[0m")
			}
			onSurface := func(fg, text string) string {
				return lipgloss.NewStyle().Foreground(lipgloss.Color(fg)).
					Background(lipgloss.Color(p.text.bg)).Render(text)
			}
			m := guidedSplitModel(t, 108, 23, "en", true, "")
			m.preferences.Theme = theme
			paused := guidedSplitState("")
			paused.Status = "paused"
			m.pending = true
			m.Update(playerViewState{state: paused, ok: true})
			raw := strings.Split(m.View(), "\n")
			// La regla completa pinta la línea y la superficie del tema.
			dashes := strings.Repeat("─", 108)
			if ruleRow := playerViewFindRow(raw, dashes); ruleRow < 0 {
				t.Errorf("%s view has no full rule row", theme)
			} else if want := onSurface(p.line.fg, dashes); raw[ruleRow] != want {
				t.Errorf("%s rule row does not match the shared line role: %q", theme, raw[ruleRow])
			}
			// El cuerpo hereda la superficie del tema en todas las filas.
			if !strings.Contains(raw[1], ";48;2;"+triple(p.text.bg)+"m") {
				t.Errorf("%s body does not paint the shared surface: %q", theme, raw[1])
			}
			// Éxito y aviso salen de los roles ok y warn sobre la superficie.
			view := strings.Join(raw, "\n")
			for _, want := range []struct{ label, span string }{
				{"success", onSurface(p.ok.fg, "● Connected")},
				{"warning", onSurface(p.warn.fg, "● Paused")},
			} {
				if !strings.Contains(view, want.span) {
					t.Errorf("%s %s tone does not match the shared palette", theme, want.label)
				}
			}
			// La leyenda usa el rol muted compartido sobre la misma superficie.
			last := len(raw) - 1
			if want := onSurface(p.muted.fg, ansi.Strip(raw[last])); raw[last] != want {
				t.Errorf("%s legend does not match the shared muted role: %q", theme, raw[last])
			}
			// Los valores exclusivos de la paleta de preferencias ya no pintan
			// la escena guiada: el muted oscuro sin superficie y el claro sin
			// fondo ya no pueden volver.
			for _, absent := range []string{"38;2;156;163;175", "\x1b[38;2;75;85;99m"} {
				if strings.Contains(view, absent) {
					t.Errorf("%s kept the preferences-only value %s", theme, absent)
				}
			}
		})
	}
}

// TestGuidedCatalogLayoutPaintsWholeSurface fija que la única escena cubra
// todo el ancho con la superficie del tema, también sin catálogo: ninguna fila
// puede flotar sobre el fondo del terminal en claro y oscuro (S2, S6).
func TestGuidedCatalogLayoutPaintsWholeSurface(t *testing.T) {
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
	for _, theme := range []string{"standard", "dark", "light"} {
		for _, width := range []int{108, 116, 64, 60} {
			m := guidedSplitModel(t, width, 23, "es", false, "")
			m.preferences.Theme = theme
			for i, row := range strings.Split(m.View(), "\n") {
				if row == "" || strings.HasPrefix(row, "\x1b[") {
					continue
				}
				t.Errorf("%s %d: la fila %d empieza fuera de la superficie del tema: %q", theme, width, i, row)
			}
		}
	}
}

// TestPlayerViewKeepsNoLocalSceneCopy fija que la copia de la escena sin
// catálogo no sobreviva en ningún archivo que dibuja el reproductor (S5): los
// textos retirados ya no existen en el código de la única escena.
func TestPlayerViewKeepsNoLocalSceneCopy(t *testing.T) {
	files := []string{
		"player.go", "player_guided.go", "player_guided_catalog.go",
		"player_guided_playback.go", "help.go", "library.go",
	}
	for _, gone := range []string{
		"Local playback · catalog optional", "Reproducción local · catálogo opcional",
		"without catalog · local playback", "sin catálogo · reproducción local",
		"without catalog · local", "sin catálogo · local",
		"WITHOUT CATALOG", "SIN CATÁLOGO", "LOCAL QUEUE", "COLA LOCAL",
		"Without catalog: search", "Sin catálogo: búsqueda",
		"Connect catalog · l then Enter", "Conectar catálogo · l luego Enter",
		"guidedLocalPanel", "guidedLocalPlayerView",
		// La revisión retira la etiqueta de la franja, la fila de estado
		// dedicada y la cuenta de la búsqueda guiada (S3, S4).
		"NOW PLAYING", "AHORA", "catalog active", "catálogo activo",
		"guidedCatalogStatus",
	} {
		for _, file := range files {
			data, err := os.ReadFile(filepath.Join(".", file))
			if err != nil {
				t.Fatalf("reading %s: %v", file, err)
			}
			if strings.Contains(string(data), gone) {
				t.Errorf("%s still carries the removed copy %q", file, gone)
			}
		}
	}
}

// TestPlayerGuidedStripRevision fija la revisión de la franja (S3, S4, S5):
// sin etiqueta de ahora, sin cuenta y sin la fila de estado dedicada; el
// indicador de conexión cierra la primera fila en verde con el dispositivo
// cuando Soloist lo nombra, el volumen vive junto a los modos y la barra del
// progreso llega a la última celda útil en los tres tamaños de prueba.
func TestPlayerGuidedStripRevision(t *testing.T) {
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
	for _, size := range [][2]int{{108, 23}, {64, 22}, {60, 22}} {
		w, h := size[0], size[1]
		t.Run(fmt.Sprintf("%dx%d", w, h), func(t *testing.T) {
			m := guidedSplitModel(t, w, h, "es", true, "")
			m.profileKnown, m.profileName = true, "usuario"
			rows := playerViewRows(t, m, w, h)
			view := strings.Join(rows, "\n")
			for _, gone := range []string{"AHORA", "NOW PLAYING", "@usuario", "@user",
				"catálogo activo", "catalog active", "catálogo no conectado", "catalog not connected"} {
				if strings.Contains(view, gone) {
					t.Errorf("la copia retirada %q volvió:\n%s", gone, view)
				}
			}
			strip := guidedCatalogStripTop(t, rows, "es")
			status := ansi.Strip(rows[strip])
			// El indicador cierra la fila alineado a la derecha y no inventa un
			// dispositivo cuando Soloist no nombra ninguno.
			if !strings.HasSuffix(strings.TrimRight(status, " "), "● Conectado") {
				t.Fatalf("el indicador de conexión no cierra la primera fila: %q", status)
			}
			if strings.Contains(status, "Conectado |") {
				t.Fatalf("el indicador inventó un dispositivo: %q", status)
			}
			if raw := strings.Split(m.View(), "\n"); !strings.Contains(raw[strip], "\x1b[38;2;126;217;160;") {
				t.Fatalf("el indicador conectado no usa el verde de éxito: %q", raw[strip])
			}
			// El volumen no vuelve a la fila del progreso: la barra la ocupa
			// entera hasta la última celda útil.
			progress := ansi.Strip(rows[strip+3])
			if strings.Contains(progress, "Volumen") {
				t.Fatalf("el volumen sigue en la fila del progreso: %q", progress)
			}
			timesWidth := lipgloss.Width("0:00 / 6:21 (-6:21)")
			cells := []rune(progress)
			bar := string(cells[coverSixelColumn-1+7+2+timesWidth+2:])
			want := w - (coverSixelColumn - 1 + 7 + 2 + timesWidth + 2)
			if ok, _ := regexp.MatchString(`^━+╸─+$`, bar); !ok || lipgloss.Width(bar) != want {
				t.Fatalf("la barra mide %d celdas (%q), se esperaban %d hasta el borde", lipgloss.Width(bar), bar, want)
			}
			// A 108 columnas el volumen comparte la fila con el repetir; en las
			// franjas estrechas los modos ceden primero su hueco.
			if w >= playerSplitWideWidth {
				if !strings.Contains(status, "⇄ activado") || !strings.Contains(status, "↻ todo") ||
					!strings.Contains(status, "Volumen 37%") {
					t.Fatalf("la primera fila perdió modos o volumen: %q", status)
				}
			} else if !strings.Contains(status, "Volumen 37%") {
				t.Fatalf("la franja estrecha perdió el volumen en la primera fila: %q", status)
			}
		})
	}

	t.Run("device named", func(t *testing.T) {
		state := guidedSplitState("")
		state.Device = "Kitchen"
		source := &libraryFake{playlists: libraryPlaylistsFixture(), items: libraryTracksFixture(42)}
		m, _, _ := libraryNewPlayer(t, 108, 23, preferences{Language: "es"}, state, source, nil, "")
		rows := playerViewRows(t, m, 108, 23)
		strip := guidedCatalogStripTop(t, rows, "es")
		status := strings.TrimRight(ansi.Strip(rows[strip]), " ")
		if !strings.HasSuffix(status, "● Conectado | Kitchen") {
			t.Fatalf("el dispositivo nombrado no cierra la fila: %q", status)
		}
	})

	t.Run("disconnected", func(t *testing.T) {
		m := guidedSplitModel(t, 108, 23, "es", true, "")
		state := guidedSplitState("")
		state.Connected = false
		m.pending = true
		m.Update(playerViewState{state: state, ok: true})
		rows := playerViewRows(t, m, 108, 23)
		view := strings.Join(rows, "\n")
		if strings.Contains(view, "● Conectado") {
			t.Fatalf("la sesión caída anunció conexión verde:\n%s", view)
		}
		row := playerViewFindRow(rows, "● Sin conexión")
		warn := termenv.TrueColor.Color("#e8c56f").Sequence(false)
		raw := strings.Split(m.View(), "\n")
		if row < 0 || !strings.Contains(raw[row], warn+";") {
			t.Fatalf("el estado negativo no es explícito ni está en el rol de aviso:\n%s", view)
		}
	})

	t.Run("without catalog", func(t *testing.T) {
		m := guidedSplitModel(t, 108, 23, "es", false, "")
		rows := playerViewRows(t, m, 108, 23)
		view := strings.Join(rows, "\n")
		if !strings.Contains(view, "● Reproduciendo") {
			t.Fatalf("la franja dejó de decir la verdad de la reproducción:\n%s", view)
		}
		// El indicador sigue a la reproducción: sin fuente del catálogo la
		// sesión viva sigue en verde y solo el aviso de la biblioteca cambia.
		if !strings.Contains(view, "● Conectado") || strings.Contains(view, "● Sin conexión") {
			t.Fatalf("sin catálogo el indicador mintió sobre la conexión:\n%s", view)
		}
		// Con dispositivo nombrado el indicador lo muestra; con el aparato del
		// fixture sin nombre, solo el estado conectado.
		if strings.Contains(view, "Conectado |") {
			t.Fatalf("el indicador inventó un dispositivo:\n%s", view)
		}
		state := guidedSplitState("")
		state.Device = "Kitchen"
		named, _, _ := libraryNewPlayer(t, 108, 23, preferences{Language: "es"}, state, nil, nil, "")
		namedRows := playerViewRows(t, named, 108, 23)
		namedRow := playerViewFindRow(namedRows, "● Conectado | Kitchen")
		if namedRow < 0 {
			t.Fatalf("sin catálogo el indicador perdió el dispositivo nombrado:\n%s", strings.Join(namedRows, "\n"))
		}
		if !strings.HasSuffix(strings.TrimRight(ansi.Strip(namedRows[namedRow]), " "), "● Conectado | Kitchen") {
			t.Fatalf("el dispositivo nombrado no cierra la fila sin catálogo: %q", namedRows[namedRow])
		}
		if !strings.Contains(view, "Sin Spotify. Enter: conectar") {
			t.Fatalf("la llamada de conexión de la biblioteca desapareció:\n%s", view)
		}
		for _, gone := range []string{"catálogo activo", "catalog active", "@usuario", "@user",
			"catálogo no conectado", "catalog not connected"} {
			if strings.Contains(view, gone) {
				t.Errorf("la copia retirada %q volvió:\n%s", gone, view)
			}
		}
	})
}
