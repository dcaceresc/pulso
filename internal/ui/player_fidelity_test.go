package ui

import (
	"context"
	"errors"
	"fmt"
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
	for _, size := range [][2]int{{108, 23}, {64, 22}} {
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
				context := "reproductor"
				if catalog {
					context += " · catálogo"
				}
				if !strings.HasPrefix(rows[0], "Pulso") || !strings.HasSuffix(strings.TrimRight(rows[0], " "), context) ||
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
				if footer := rows[h-1]; !strings.Contains(footer, "Espacio Pausa") || !strings.Contains(footer, "← → 10 s") || !strings.Contains(footer, "q salir") || strings.Contains(footer, "Esc Salir") {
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
					if view := ansi.Strip(m.View()); !strings.Contains(view, "Buscar: q_") || !strings.Contains(view, "Ctrl+C salir") || strings.Contains(view, "q salir") {
						t.Fatal("search did not consume q as text and update the legend")
					}
					m.Update(tea.KeyMsg{Type: tea.KeyEsc})
					if view := ansi.Strip(m.View()); !strings.Contains(view, "sonando · en foco") || !strings.Contains(view, "q salir") {
						t.Fatal("Esc did not restore table focus and the ordinary legend")
					}
				} else {
					for _, absent := range []string{"Buscar:", "BIBLIOTECA", "@usuario"} {
						if strings.Contains(view, absent) {
							t.Errorf("inactive chrome: %q", absent)
						}
					}
					if strings.Count(view, "Huelga de Dolores") != 1 || !strings.Contains(view, "COLA LOCAL") || !strings.Contains(view, "l luego Enter") {
						t.Error("local queue or explicit connect path missing")
					}
				}
			})
		}
	}
}

func TestPlayerFidelityLocalTransportAndConnect(t *testing.T) {
	for _, size := range [][2]int{{108, 23}, {64, 22}} {
		w, h := size[0], size[1]
		t.Run(fmt.Sprintf("%dx%d", w, h), func(t *testing.T) {
			calls := 0
			fake := func(context.Context, string, func(string)) (CatalogAPI, error) {
				calls++
				return nil, errors.New("fixture refused the connection")
			}
			m, commands, _ := libraryNewPlayer(t, w, h, preferences{Language: "en"}, guidedSplitState(""), nil, fake, "fixture-client")
			if view := ansi.Strip(m.View()); !strings.Contains(view, "Connect catalog · l then Enter") {
				t.Fatal("no way to discover catalog connection")
			}
			m, cmd := m.Update(playerViewKey("l"))
			if cmd != nil || !strings.Contains(ansi.Strip(m.View()), "› Connect catalog · Enter") {
				t.Fatal("l does not focus the connect action")
			}
			m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			m = librarySettle(t, m, cmd)
			if calls != 1 || !strings.Contains(ansi.Strip(m.View()), "Spotify unavailable; playback works. Enter: retry.") {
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
				if !strings.Contains(raw[0], want) || !strings.HasSuffix(rows[0], "player · catalog") {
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
				if !strings.Contains(foot, "Space Play") || !strings.Contains(ansi.Strip(view), "1:02 / 6:21 (-5:19)") {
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
		for _, catalog := range []bool{true, false} {
			t.Run(fmt.Sprintf("%dx%d/catalog=%t", size[0], size[1], catalog), func(t *testing.T) {
				m := coverSixelPlayer(t, size[0], size[1])
				label := " · WITHOUT CATALOG"
				// El panel centrado de la escena sin catálogo desplaza la columna
				// de la ranura: la sangría se suma al anclaje fijo del borde.
				column := 4
				if catalog {
					m.library.source = &libraryFake{playlists: libraryPlaylistsFixture()}
					label = "┌─ NOW PLAYING"
				} else if size[0] >= 96 {
					column = 4 + (size[0]-96)/2
				}
				view := m.View()
				rows := strings.Split(ansi.Strip(view), "\n")
				playerViewExactWidth(t, rows, size[0])
				top := playerViewFindRow(rows, label)
				last := coverSixelLastLine(view)
				if top < 0 || coverSixelImages(view) != 1 || !strings.Contains(last, fmt.Sprintf("\x1b[%d;%dH", top+2, column)) ||
					!strings.Contains(last, `"1;1;70;80`) || strings.Contains(view, coverInitialsTop(playerArtCompact)) {
					t.Fatalf("incorrect guided cover placement/raster at top %d: %q", top, last)
				}
				before := m.sixel.damage
				m.state.PositionMS += 30000
				if updated := m.View(); updated == view || m.sixel.damage != before {
					t.Fatal("progress must update outside the Sixel damage rows")
				}
			})
		}
	}
}

// TestPlayerGuidedLocalPanelScene fija la composición propia de la escena sin
// catálogo (S3): el panel del artboard centrado en 96 columnas cuando la
// ventana alcanza ese ancho y a todo el ancho por debajo, con su propia fila
// de estado y sin el segmento de dispositivo ni modos; la cola local y la
// conexión siguen presentes dentro del panel y la escena con catálogo
// conserva su banner, su leyenda y sus columnas.
func TestPlayerGuidedLocalPanelScene(t *testing.T) {
	for _, size := range [][2]int{{108, 23}, {64, 22}} {
		w, h := size[0], size[1]
		for _, language := range []string{"es", "en"} {
			t.Run(fmt.Sprintf("%dx%d/%s", w, h, language), func(t *testing.T) {
				local, catalog := guidedSplitModel(t, w, h, language, false, ""), guidedSplitModel(t, w, h, language, true, "")
				localRows := strings.Split(ansi.Strip(local.View()), "\n")
				catalogRows := strings.Split(ansi.Strip(catalog.View()), "\n")
				if len(localRows) != h || len(catalogRows) != h {
					t.Fatalf("height %d/%d, want %d", len(localRows), len(catalogRows), h)
				}
				playerViewExactWidth(t, localRows, w)
				playerViewExactWidth(t, catalogRows, w)
				localView, catalogView := strings.Join(localRows, "\n"), strings.Join(catalogRows, "\n")
				want := map[string]struct{ status, heading, queue, connect, player, suffix, nav string }{
					"es": {"sin catálogo · reproducción local", "┌─ REPRODUCIENDO · SIN CATÁLOGO", "COLA LOCAL",
						"Conectar catálogo", "reproductor", " · catálogo", "l biblioteca · / buscar · c cola"},
					"en": {"without catalog · local playback", "┌─ PLAYING · WITHOUT CATALOG", "LOCAL QUEUE",
						"Connect catalog", "player", " · catalog", "l library · / search · c queue"},
				}[language]
				// Contexto de cabecera propio: sin el sufijo del catálogo.
				if got := strings.TrimRight(localRows[0], " "); !strings.HasPrefix(got, "Pulso") || !strings.HasSuffix(got, want.player) {
					t.Fatalf("local banner context %q", localRows[0])
				}
				if !strings.Contains(localView, want.status) {
					t.Fatalf("missing the local playback status:\n%s", localView)
				}
				// El contexto local remata la fila de estado al borde derecho del panel.
				statusRow := playerViewFindRow(localRows, "● ")
				if statusRow < 0 || !strings.HasSuffix(strings.TrimRight(localRows[statusRow], " "), want.status+"│") {
					t.Fatalf("the local status is not the right edge of the panel: %q", localRows[max(0, statusRow)])
				}
				// Sin segmento de dispositivo ni modos de reproducción.
				for _, absent := range []string{"⇄", "↻"} {
					if strings.Contains(localView, absent) {
						t.Fatalf("device or repeat segment in the local scene: %q", absent)
					}
				}
				// Panel centrado en 96 columnas cuando la ventana alcanza ese ancho;
				// por debajo, todo el ancho.
				top := playerViewFindRow(localRows, want.heading)
				if top < 0 {
					t.Fatalf("missing the local panel heading:\n%s", localView)
				}
				if w >= 96 {
					if !strings.HasPrefix(localRows[top], strings.Repeat(" ", (w-96)/2)+"┌─") {
						t.Fatalf("the panel is not centered at %d: %q", w, localRows[top])
					}
				} else if !strings.HasPrefix(localRows[top], "┌─") {
					t.Fatalf("the narrow scene must use the full width: %q", localRows[top])
				}
				// La cola local real y la conexión viven dentro del panel, y la
				// leyenda ya no lleva la navegación del catálogo.
				queueRow := playerViewFindRow(localRows, want.queue)
				connectRow := playerViewFindRow(localRows, want.connect)
				// El borde inferior del panel es el último └…┘: el bloque de
				// iniciales de la carátula dibuja uno más pequeño dentro.
				bottomRow := -1
				for i, row := range localRows {
					if strings.Contains(row, "└") && strings.Contains(row, "┘") {
						bottomRow = i
					}
				}
				if queueRow <= top || connectRow <= top || bottomRow <= top ||
					queueRow > bottomRow || connectRow > bottomRow {
					t.Fatalf("queue and connect must live inside the panel: top %d, queue %d, connect %d, bottom %d", top, queueRow, connectRow, bottomRow)
				}
				if !strings.Contains(localView, "Huelga de Dolores") {
					t.Fatal("the local queue lost the real session queue")
				}
				legend := map[string]string{"es": "c cola", "en": "c queue"}[language]
				if strings.Contains(localRows[h-1], legend) || strings.Contains(localRows[h-1], want.nav) {
					t.Fatalf("the local legend carries catalog navigation: %q", localRows[h-1])
				}
				// La escena con catálogo conserva banner, leyenda y columnas.
				if got := strings.TrimRight(catalogRows[0], " "); !strings.HasSuffix(got, want.player+want.suffix) {
					t.Fatalf("catalog banner context %q", catalogRows[0])
				}
				nav := want.nav
				if w == 64 {
					nav = legend
				}
				if !strings.Contains(catalogRows[h-1], nav) {
					t.Fatalf("catalog legend lost the navigation: %q", catalogRows[h-1])
				}
				if w >= 96 && !strings.Contains(catalogView, " │ ") {
					t.Fatal("the catalog scene lost its columns")
				}
				// Las dos escenas no comparten marco: difieren en más que el título.
				differ := 0
				for i := 1; i < h-1; i++ {
					if localRows[i] != catalogRows[i] {
						differ++
					}
				}
				if differ < 3 {
					t.Fatalf("the scenes share the same frame beyond the heading: %d differing rows", differ)
				}
			})
		}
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
				{"success", onSurface(p.ok.fg, "● Playback connected")},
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

// TestGuidedLocalPanelPaintsWholeSurface fija que la escena local cubra todo el
// ancho con la superficie del tema. Si los márgenes del panel centrado quedaran
// sin pintar, la tarjeta flotaría sobre el fondo del terminal en claro y oscuro
// (S2) y la escena local dejaría de compartir la superficie con la configuración.
func TestGuidedLocalPanelPaintsWholeSurface(t *testing.T) {
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
	for _, theme := range []string{"standard", "dark", "light"} {
		for _, width := range []int{108, 116, 64} {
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

// TestGuidedLocalStatusLabelNeverTruncated fija que el ancho estrecho del panel
// local use la variante breve del modo en lugar de cortar el texto a mitad de
// palabra: la escena sigue nombrando la reproducción local (S3).
func TestGuidedLocalStatusLabelNeverTruncated(t *testing.T) {
	for width := 60; width <= 79; width++ {
		for _, height := range []int{22, 25} {
			m := guidedSplitModel(t, width, height, "es", false, "")
			for _, row := range strings.Split(ansi.Strip(m.View()), "\n") {
				if !strings.Contains(row, "● ") {
					continue
				}
				named := strings.Contains(row, "sin catálogo · reproducción local") || strings.Contains(row, "sin catálogo · local")
				if !named || strings.Contains(row, "…") {
					t.Errorf("%dx%d recorta o corta el modo local: %q", width, height, row)
				}
				break
			}
		}
	}
}
