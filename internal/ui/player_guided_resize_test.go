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

// guidedResizeBanner dice si la vista usa la escena guiada: su barra superior
// termina en el contexto localizado, no en la palabra de estado clásica.
func guidedResizeBanner(rows []string, catalog bool) bool {
	if len(rows) == 0 {
		return false
	}
	line := strings.TrimRight(ansi.Strip(rows[0]), " ")
	hasSuffix := func(want ...string) bool {
		for _, suffix := range want {
			if strings.HasSuffix(line, suffix) {
				return true
			}
		}
		return false
	}
	catalogContexts := []string{"player · catalog", "reproductor · catálogo"}
	if catalog {
		return hasSuffix(catalogContexts...)
	}
	if !hasSuffix("player", "reproductor") || hasSuffix(catalogContexts...) {
		return false
	}
	context := strings.TrimSpace(ansi.Strip(rows[1]))
	return strings.HasPrefix(context, "Local playback") || strings.HasPrefix(context, "Reproducción local")
}

// TestPlayerGuidedResizeFollowsSharedFloor fija la regla compartida con
// Configuración (S1): por debajo del piso 60×22 se conserva el respaldo, entre
// 60 y 107 columnas el reproductor apila y desde 108 reparte en tres columnas.
// Cada caso redimensiona el mismo modelo para probar el encaminamiento real.
func TestPlayerGuidedResizeFollowsSharedFloor(t *testing.T) {
	m := guidedSplitModel(t, 64, 22, "es", true, "")
	for _, probe := range []struct {
		name           string
		width, height  int
		stacked, split bool
	}{
		{"below width floor", 59, 30, false, false},
		{"below height floor", 120, 21, false, false},
		{"shared floor", 60, 22, true, false},
		{"narrow preset", 64, 22, true, false},
		{"compact width", 80, 24, true, false},
		{"medium width", 100, 24, true, false},
		{"last stacked column", 107, 30, true, false},
		{"first split column", 108, 22, false, true},
		{"panoramic preset", 108, 23, false, true},
		{"wide request", 120, 30, false, true},
		{"extra wide", 140, 40, false, true},
	} {
		t.Run(probe.name, func(t *testing.T) {
			rows := playerViewRows(t, m, probe.width, probe.height)
			if len(rows) != probe.height {
				t.Fatalf("height = %d, want %d", len(rows), probe.height)
			}
			playerViewExactWidth(t, rows, probe.width)
			guided := guidedResizeBanner(rows, true)
			if guided != (probe.stacked || probe.split) {
				t.Fatalf("guided = %t at %dx%d:\n%s", guided, probe.width, probe.height, strings.Join(rows, "\n"))
			}
			if probe.stacked {
				if playerViewFindRow(rows, "BIBLIOTECA: ♪ Rock Chileno", "l biblioteca") < 0 {
					t.Fatalf("missing the stacked library switcher at %dx%d:\n%s", probe.width, probe.height, strings.Join(rows, "\n"))
				}
				if playerViewFindRow(rows, "BIBLIOTECA", "PISTAS ·", "COLA") >= 0 {
					t.Fatalf("stacked view drew the three-column headings at %dx%d:\n%s", probe.width, probe.height, strings.Join(rows, "\n"))
				}
			}
			if probe.split {
				if playerViewFindRow(rows, "BIBLIOTECA", "PISTAS ·", "COLA") < 0 {
					t.Fatalf("missing the three-column headings at %dx%d:\n%s", probe.width, probe.height, strings.Join(rows, "\n"))
				}
				if playerViewFindRow(rows, "BIBLIOTECA: ♪") >= 0 {
					t.Fatalf("split view drew the stacked switcher at %dx%d:\n%s", probe.width, probe.height, strings.Join(rows, "\n"))
				}
			}
			if !guided {
				if !strings.HasSuffix(strings.TrimRight(rows[0], " "), "playing") {
					t.Fatalf("legacy banner missing at %dx%d: %q", probe.width, probe.height, rows[0])
				}
				if playerViewFindRow(rows, "Buscar:") < 0 || playerViewFindRow(rows, "BIBLIOTECA:") < 0 {
					t.Fatalf("legacy fallback lost its chrome at %dx%d:\n%s", probe.width, probe.height, strings.Join(rows, "\n"))
				}
			}
		})
	}

	insufficient := playerViewRows(t, m, 39, 11)
	if len(insufficient) != 1 || !strings.Contains(ansi.Strip(insufficient[0]), "Mínimo 40×12 · ahora 39×11") {
		t.Fatalf("the insufficient fallback changed: %v", insufficient)
	}
}

// TestPlayerGuidedResizePaintsThemeSurface redimensiona el mismo modelo por
// 80×24, 100×24 y 120×30 en los tres temas y los dos modos (S2): la paleta
// guiada y su superficie cubren la escena, y la escena local no muestra
// búsqueda, cuenta ni biblioteca inactivas.
func TestPlayerGuidedResizePaintsThemeSurface(t *testing.T) {
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
	surfaces := map[string]string{
		"standard": ";48;2;17;23;32m",
		"dark":     ";48;2;17;23;32m",
		"light":    ";48;2;248;250;252m",
	}
	accents := map[string]string{
		"standard": ";48;2;97;214;238m",
		"dark":     ";48;2;96;165;250m",
		"light":    ";48;2;29;78;216m",
	}
	for _, catalog := range []bool{true, false} {
		for _, theme := range []string{"standard", "dark", "light"} {
			t.Run(fmt.Sprintf("catalog=%t/%s", catalog, theme), func(t *testing.T) {
				m := guidedSplitModel(t, 100, 24, "en", catalog, "")
				m.preferences.Theme = theme
				m.state.Notice = "Reintentando Soloist"
				for _, size := range [][2]int{{60, 22}, {80, 24}, {100, 24}, {120, 30}} {
					rows := playerViewRows(t, m, size[0], size[1])
					raw := strings.Split(m.View(), "\n")
					if len(raw) != size[1] {
						t.Fatalf("%dx%d rendered %d rows", size[0], size[1], len(raw))
					}
					playerViewExactWidth(t, rows, size[0])
					if !guidedResizeBanner(rows, catalog) {
						t.Fatalf("%dx%d is not the guided scene:\n%s", size[0], size[1], strings.Join(rows, "\n"))
					}
					if !strings.Contains(raw[0], accents[theme]) {
						t.Errorf("%dx%d banner does not use the %s accent: %q", size[0], size[1], theme, raw[0])
					}
					if !strings.Contains(raw[1], surfaces[theme]) {
						t.Errorf("%dx%d surface row does not use the %s theme background: %q",
							size[0], size[1], theme, raw[1])
					}
					view := strings.Join(rows, "\n")
					if !strings.Contains(view, "Reintentando Soloist") {
						t.Errorf("%dx%d lost the session notice", size[0], size[1])
					}
					if catalog {
						if !strings.Contains(view, "/ Search:") || !strings.Contains(view, "catalog active") {
							t.Errorf("%dx%d lost the catalog status or search row", size[0], size[1])
						}
						continue
					}
					for _, absent := range []string{"Search:", "@user", "LIBRARY"} {
						if strings.Contains(view, absent) {
							t.Errorf("%dx%d draws inactive local chrome %q:\n%s", size[0], size[1], absent, view)
						}
					}
					if !strings.Contains(view, "Without catalog") ||
						(!strings.Contains(view, "LOCAL QUEUE") && !strings.Contains(view, "COLA LOCAL")) {
						t.Errorf("%dx%d lost the local scene: \n%s", size[0], size[1], view)
					}
				}
			})
		}
	}
}

// TestPlayerGuidedResizeMatchesFreshPreset prueba que redimensionar no deja
// restos: llegar a un preset desde otro tamaño dibuja exactamente lo mismo que
// abrirlo directamente, sin tocar las capturas ya fijadas de 64×22 y 108×23.
func TestPlayerGuidedResizeMatchesFreshPreset(t *testing.T) {
	for _, catalog := range []bool{true, false} {
		for _, step := range []struct{ fromW, fromH, toW, toH int }{
			{64, 22, 108, 23},
			{108, 23, 64, 22},
			{100, 24, 120, 30},
			{120, 30, 80, 24},
		} {
			t.Run(fmt.Sprintf("catalog=%t/%dx%d->%dx%d", catalog,
				step.fromW, step.fromH, step.toW, step.toH), func(t *testing.T) {
				moved := guidedSplitModel(t, step.fromW, step.fromH, "es", catalog, "")
				movedRows := playerViewRows(t, moved, step.toW, step.toH)
				fresh := guidedSplitModel(t, step.toW, step.toH, "es", catalog, "")
				freshRows := playerViewRows(t, fresh, step.toW, step.toH)
				if strings.Join(movedRows, "\n") != strings.Join(freshRows, "\n") {
					t.Fatalf("resized %dx%d differs from a fresh %dx%d:\n--- resized\n%s\n--- fresh\n%s",
						step.toW, step.toH, step.toW, step.toH,
						strings.Join(movedRows, "\n"), strings.Join(freshRows, "\n"))
				}
			})
		}
	}
}

// TestPlayerGuidedResizeKeepsCoverSlotSixel mantiene una sola geometría de
// carátula en las escenas guiadas nuevas: la ranura compacta 7×4, su dibujo por
// medios bloques y la imagen Sixel codificada, colocada y dañada con la misma
// medida. Un cambio de tiempo por debajo de la ranura no repinta la imagen.
func TestPlayerGuidedResizeKeepsCoverSlotSixel(t *testing.T) {
	for _, catalog := range []bool{true, false} {
		for _, size := range [][2]int{{60, 22}, {80, 24}, {100, 24}, {120, 30}} {
			t.Run(fmt.Sprintf("%dx%d/catalog=%t", size[0], size[1], catalog), func(t *testing.T) {
				m := coverSixelPlayer(t, size[0], size[1])
				label, row, column := "PLAYING · WITHOUT CATALOG", 3, guidedLocalMargin+1
				if catalog {
					m.library.source = &libraryFake{playlists: libraryPlaylistsFixture()}
					label, row, column = "NOW PLAYING", 1, coverSixelColumn
				} else if size[0] >= guidedLocalPanelWidth {
					column = coverSixelColumn + (size[0]-guidedLocalPanelWidth)/2
				}
				view := m.View()
				rows := strings.Split(ansi.Strip(view), "\n")
				playerViewExactWidth(t, rows, size[0])
				top := playerViewFindRow(rows, label)
				if top < 0 {
					t.Fatalf("%dx%d has no playback box:\n%s", size[0], size[1], strings.Join(rows, "\n"))
				}
				last := coverSixelLastLine(view)
				if coverSixelImages(view) != 1 ||
					!strings.Contains(last, fmt.Sprintf("\x1b[%d;%dH", top+row, column)) ||
					!strings.Contains(last, `"1;1;70;80`) {
					t.Fatalf("%dx%d placed an inconsistent cover image at top %d column %d: %q",
						size[0], size[1], top, column, last)
				}
				if strings.Contains(view, coverInitialsTop(playerArtCompact)) {
					t.Fatalf("%dx%d drew the initials over the Sixel image", size[0], size[1])
				}
				if !strings.Contains(m.sixel.damage, "|70x80|") ||
					!strings.Contains(m.sixel.damage, fmt.Sprintf("|%d;%d|", top+row, column)) {
					t.Fatalf("%dx%d damage does not match the compact slot: %q", size[0], size[1], m.sixel.damage)
				}
				before := m.sixel.damage
				m.state.PositionMS += 30000
				updated := m.View()
				if updated == view {
					t.Fatalf("%dx%d did not refresh the progress", size[0], size[1])
				}
				if catalog && (m.sixel.damage == before || !strings.Contains(ansi.Strip(m.sixel.damage), "0:30 / 6:21")) {
					t.Fatalf("%dx%d did not refresh the strip row under the image", size[0], size[1])
				}
				if !catalog && m.sixel.damage != before {
					t.Fatalf("%dx%d repainted the local artwork for a progress-only change", size[0], size[1])
				}
			})
		}
	}
}

// TestPlayerGuidedResizeKeepsLocalPanelWidth conserva la composición local:
// panel de 96 columnas centrado cuando la ventana alcanza ese ancho y escena
// sin marco por debajo, también en las filas que el tema pinta como margen.
func TestPlayerGuidedResizeKeepsLocalPanelWidth(t *testing.T) {
	m := guidedSplitModel(t, 100, 24, "es", false, "")
	for _, probe := range []struct {
		width, height, panel, indent int
		framed                       bool
	}{
		{80, 24, 0, 0, false},
		{100, 24, 96, 2, true},
		{120, 30, 96, 12, true},
	} {
		t.Run(fmt.Sprintf("%dx%d", probe.width, probe.height), func(t *testing.T) {
			rows := playerViewRows(t, m, probe.width, probe.height)
			view := strings.Join(rows, "\n")
			if !probe.framed {
				for _, row := range rows {
					if strings.HasPrefix(row, "┌─") || strings.HasPrefix(row, "└") {
						t.Fatalf("%dx%d drew an enclosing box: %q", probe.width, probe.height, row)
					}
				}
				if !strings.Contains(view, "COLA LOCAL") {
					t.Fatalf("%dx%d is not the local scene:\n%s", probe.width, probe.height, view)
				}
				return
			}
			top := playerViewFindRow(rows, strings.Repeat(" ", probe.indent)+"┌─ ")
			if top < 0 {
				t.Fatalf("%dx%d has no panel border at column %d:\n%s",
					probe.width, probe.height, probe.indent+1, view)
			}
			line := []rune(rows[top])
			if probe.indent+probe.panel > len(line) || line[probe.indent] != '┌' || line[probe.indent+probe.panel-1] != '┐' {
				t.Fatalf("%dx%d panel is not %d columns wide: %q", probe.width, probe.height, probe.panel, rows[top])
			}
			if lipgloss.Width(rows[top]) != probe.width {
				t.Fatalf("%dx%d row measures %d cells", probe.width, probe.height, lipgloss.Width(rows[top]))
			}
			if strings.Contains(view, "Buscar:") || !strings.Contains(view, "COLA LOCAL") {
				t.Fatalf("%dx%d is not the local guided scene:\n%s", probe.width, probe.height, view)
			}
		})
	}
}

// TestPlayerGuidedResizeKeepsNavigationAndDialogs comprueba que las escenas
// guiadas nuevas no pierden lo que hacía la vista anterior: la biblioteca se
// recorre y abre, `c` devuelve la cola, `/` se queda con `q` y el selector de
// guardado se dibuja y se cancela.
func TestPlayerGuidedResizeKeepsNavigationAndDialogs(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {100, 24}, {120, 30}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			source := newSaveFake(libraryPlaylistsFixture())
			m, _, _ := libraryNewPlayer(t, size[0], size[1],
				preferences{Language: "es"}, guidedSplitState(""), source, nil, "")
			opened, cmd := libraryOpenFirst(t, m)
			m = librarySettle(t, opened, cmd)
			m, _ = m.Update(playerViewKey("l"))
			m, _ = m.Update(playerViewKey("j"))
			m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			m = librarySettle(t, m, cmd)
			_, _, uris := source.requests()
			if len(uris) != 2 || uris[1] != "spotify:playlist:jazz" {
				t.Fatalf("%dx%d opened %v, want the selected Jazz playlist", size[0], size[1], uris)
			}
			if view := ansi.Strip(m.View()); !strings.Contains(view, "Jazz") || !strings.Contains(view, "reproductor · catálogo") {
				t.Fatalf("%dx%d lost the opened playlist or the guided banner:\n%s", size[0], size[1], view)
			}

			m, _ = m.Update(playerViewKey("c"))
			rows := playerViewRows(t, m, size[0], size[1])
			if playerViewFindRow(rows, "Reproducción · 2 canciones") < 0 ||
				playerViewFindRow(rows, "Huelga de Dolores", "en foco") < 0 {
				t.Fatalf("%dx%d does not show the focused queue:\n%s", size[0], size[1], strings.Join(rows, "\n"))
			}

			m, _ = m.Update(playerViewKey("/"))
			m, _ = m.Update(playerViewKey("q"))
			if m.View() == "" {
				t.Fatalf("%dx%d quit while typing in the search field", size[0], size[1])
			}
			if view := ansi.Strip(m.View()); !strings.Contains(view, "Buscar: q_") || !strings.Contains(view, "Ctrl+C salir") {
				t.Fatalf("%dx%d search field did not consume q:\n%s", size[0], size[1], view)
			}
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

			m, _ = m.Update(playerViewKey("a"))
			if view := ansi.Strip(m.View()); !strings.Contains(view, "Guardar en lista") || !strings.Contains(view, "Rock Chileno") {
				t.Fatalf("%dx%d does not draw the save chooser:\n%s", size[0], size[1], view)
			}
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
			if view := ansi.Strip(m.View()); strings.Contains(view, "Guardar en lista") || !strings.Contains(view, "reproductor · catálogo") {
				t.Fatalf("%dx%d did not cancel the save chooser:\n%s", size[0], size[1], view)
			}
		})
	}
}

// TestPlayerGuidedResizeKeepsSectionOrder fija el orden que la auditoría pide
// comprobar en los presets existentes y en los tamaños nuevos (S1, S3):
// contexto, regla, cabecera, estado, contenido, caja y leyenda, con la cola
// dentro de la caja en el catálogo y dentro de la escena local.
func TestPlayerGuidedResizeKeepsSectionOrder(t *testing.T) {
	for _, catalog := range []bool{true, false} {
		m := guidedSplitModel(t, 64, 22, "es", catalog, "")
		for _, size := range [][2]int{{64, 22}, {80, 24}, {100, 24}, {108, 23}, {120, 30}} {
			t.Run(fmt.Sprintf("catalog=%t/%dx%d", catalog, size[0], size[1]), func(t *testing.T) {
				rows := playerViewRows(t, m, size[0], size[1])
				if len(rows) != size[1] {
					t.Fatalf("height = %d, want %d", len(rows), size[1])
				}
				if !guidedResizeBanner(rows, catalog) {
					t.Fatalf("row 0 is not the guided context: %q", rows[0])
				}
				if !strings.Contains(rows[size[1]-1], "? ayuda · q salir") {
					t.Fatalf("the legend is not the last row: %q", rows[size[1]-1])
				}
				if strings.TrimSpace(rows[size[1]-2]) != strings.Repeat("─", size[0]) {
					t.Fatalf("the rule is not directly above the legend: %q", rows[size[1]-2])
				}
				if catalog {
					strip := guidedCatalogStripTop(t, rows, "es")
					if strip < 3 || strings.TrimSpace(rows[strip-1]) != strings.Repeat("─", size[0]) {
						t.Fatalf("the strip starts at row %d without its rule:\n%s", strip, strings.Join(rows, "\n"))
					}
					if !strings.Contains(rows[1], "catálogo activo") {
						t.Fatalf("catalog status row changed:\n%s", strings.Join(rows, "\n"))
					}
					if size[0] < playerSplitWideWidth {
						if !strings.Contains(rows[2], "BIBLIOTECA: ♪ Rock Chileno") ||
							!strings.HasPrefix(rows[3], "/ Buscar:") ||
							strings.TrimSpace(rows[4]) != strings.Repeat("─", size[0]) {
							t.Fatalf("the stacked order is not library, search, rule:\n%s", strings.Join(rows, "\n"))
						}
					} else if !strings.HasPrefix(rows[2], "/ Buscar:") ||
						strings.TrimSpace(rows[3]) != strings.Repeat("─", size[0]) {
						t.Fatalf("the split header order changed:\n%s", strings.Join(rows, "\n"))
					}
					heading := playerViewFindRow(rows, "PISTAS ·")
					if heading <= 3 || heading >= strip {
						t.Fatalf("the track heading is outside the body: %d", heading)
					}
					if size[0] < playerSplitWideWidth {
						summary := playerViewFindRow(rows, "COLA", "Huelga de Dolores")
						if summary != strip+guidedPlaybackRows {
							t.Fatalf("the stacked queue summary is not below the strip:\n%s", strings.Join(rows, "\n"))
						}
					} else {
						if playerViewFindRow(rows, "BIBLIOTECA", "PISTAS ·", "COLA") < 0 ||
							playerViewFindRow(rows, "CONTEXTO") <= heading {
							t.Fatalf("the split headings or context are out of order:\n%s", strings.Join(rows, "\n"))
						}
					}
					return
				}
				// Local: banner, contexto, regla y cabecera abren el cuerpo.
				if !strings.HasPrefix(rows[0], "Pulso") {
					t.Fatalf("the local banner is missing: %q", rows[0])
				}
				if !strings.HasPrefix(strings.TrimSpace(rows[1]), "Reproducción local") {
					t.Fatalf("the local context is not below the banner: %q", rows[1])
				}
				if strings.TrimSpace(rows[2]) != strings.Repeat("─", size[0]) {
					t.Fatalf("the local rule is not directly below the context: %q", rows[2])
				}
				top := playerViewFindRow(rows, "REPRODUCIENDO · SIN CATÁLOGO")
				if top != 3 {
					t.Fatalf("the local heading starts at row %d, want 3:\n%s", top, strings.Join(rows, "\n"))
				}
				status := playerViewFindRow(rows, "● Reproduciendo")
				queue := playerViewFindRow(rows, "COLA LOCAL")
				note := playerViewFindRow(rows, "Sin catálogo: búsqueda, listas y edición no disponibles.")
				connect := playerViewFindRow(rows, "Conectar catálogo")
				if status <= top || queue <= status || note <= queue || connect <= note || connect >= size[1]-2 {
					t.Fatalf("the local section order changed: heading %d, status %d, queue %d, note %d, connect %d",
						top, status, queue, note, connect)
				}
			})
		}
	}
}
