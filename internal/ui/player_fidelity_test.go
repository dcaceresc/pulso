package ui

import (
	"fmt"
	"os"
	"path/filepath"

	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// TestPlayerGuidedSearchFocusLegendListsFieldKeys fija la variante con el
// campo de búsqueda enfocado (T5, S6): la leyenda nombra solo las teclas que
// de verdad funcionan ahí, con la acción primero.
func TestPlayerGuidedSearchFocusLegendListsFieldKeys(t *testing.T) {
	for _, probe := range []struct {
		name, language, want string
	}{
		{"es", "es", "Buscar: <Enter> | Volver: <Esc> | Salir: <Ctrl+C>"},
		{"en", "en", "Search: <Enter> | Back: <Esc> | Quit: <Ctrl+C>"},
	} {
		t.Run(probe.name, func(t *testing.T) {
			m := guidedSplitModel(t, 108, 23, probe.language, true, "")
			m.Update(playerViewKey("/"))
			legend := strings.Split(ansi.Strip(m.View().Content), "\n")[22]
			if want := playerSpread(probe.want, "v"+pulsoVersion, m.width); legend != want {
				t.Fatalf("search-focus legend %q, want %q", legend, want)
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
		{"es", "es", "Cerrar: <Esc> | Ayuda: ? | Salir: q"},
		{"en", "en", "Close: <Esc> | Help: ? | Quit: q"},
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
			legend := strings.Split(ansi.Strip(m.View().Content), "\n")[22]
			if want := playerSpread(probe.want, "v"+pulsoVersion, player.width); legend != want {
				t.Fatalf("save legend %q, want %q", legend, want)
			}
		})
	}
}

func TestPlayerFidelityPauseAndDisconnect(t *testing.T) {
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
			view := m.View().Content
			rows := strings.Split(view, "\n")
			row := playerViewFindRow(rows, "● "+step.label)
			color := rgbForeground(step.color)
			if row < 0 || !strings.Contains(rows[row], color+";") || strings.Contains(ansi.Strip(view), " playing") {
				t.Fatalf("%dx%d rendered a false status or tone: %s", size[0], size[1], view)
			}
			foot := ansi.Strip(rows[size[1]-1])
			if step.connected {
				if !strings.Contains(foot, "Play: <Space>") || !strings.Contains(ansi.Strip(view), "1:02 / 6:21 (-5:19)") {
					t.Fatal("pause lost resume or the last known playhead")
				}
			} else if plain := ansi.Strip(view); strings.Contains(foot, "Space") || strings.Contains(plain, "Volume: 37%") ||
				strings.Contains(plain, coverInitialsTop(playerArtCompact)) {
				t.Fatalf("disconnected view retained stale playback details:\n%s", plain)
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
			label, row, column := "● Playing", 2, coverGraphicColumn+1
			view := m.View().Content
			rows := strings.Split(ansi.Strip(view), "\n")
			playerViewExactWidth(t, rows, size[0])
			top := playerViewFindRow(rows, label)
			last := coverSixelLastLine(view)
			if top < 0 || coverSixelImages(view) != 1 || !strings.Contains(last, fmt.Sprintf(coverFramePrefix+"%d;%d;", top+row, column)) ||
				!strings.Contains(last, `"1;1;70;80`) || strings.Contains(view, coverInitialsTop(playerArtCompact)) {
				t.Fatalf("incorrect guided cover placement/raster at top %d: %q", top, last)
			}
			before := m.graphics.damage
			m.state.PositionMS += 30000
			updated := m.View().Content
			if updated == view {
				t.Fatal("the progress did not change the view")
			}
			// La franja comparte la última fila de la carátula con el progreso: el
			// texto de esa fila también debe repintarse.
			if m.graphics.damage == before || !strings.Contains(ansi.Strip(m.graphics.damage), "0:30 / 6:21") {
				t.Fatal("the strip damage did not follow its progress row")
			}
		})
	}
}

// TestGuidedCatalogLayoutPaintsWholeSurface fija que la única escena cubra
// todo el ancho con la superficie del tema, también sin catálogo: ninguna fila
// puede flotar sobre el fondo del terminal en claro y oscuro (S2, S6).
func TestGuidedCatalogLayoutPaintsWholeSurface(t *testing.T) {
	for _, theme := range []string{"standard", "dark", "light"} {
		for _, width := range []int{108, 116, 64, 60} {
			m := guidedSplitModel(t, width, 23, "es", false, "")
			m.preferences.Theme = theme
			for i, row := range strings.Split(m.View().Content, "\n") {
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

func rgbForeground(hex string) string {
	r, g, b, _ := lipgloss.Color(hex).RGBA()
	return fmt.Sprintf("38;2;%d;%d;%d", r>>8, g>>8, b>>8)
}
