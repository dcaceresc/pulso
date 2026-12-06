package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// guidedCatalogStripTop localiza la primera fila de la franja por su indicador
// de conexión real: el estado conectado cierra esa fila en los dos idiomas.
func guidedCatalogStripTop(t *testing.T, rows []string, language string) int {
	t.Helper()
	label := map[string]string{"es": "● Conectado", "en": "● Connected"}[language]
	top := playerViewFindRow(rows, label)
	if top < 0 {
		t.Fatalf("missing the %q strip:\n%s", label, strings.Join(rows, "\n"))
	}
	return top
}

// TestPlayerGuidedCatalogStripComposition fija las dos escenas públicas del
// artboard (S1–S3): tres columnas en panorámico, biblioteca antes de la
// búsqueda en estrecho, y una franja de reproducción sin marco exterior con la
// carátula real de 7×4, metadatos, estado, modos y progreso. La cola resumida
// queda debajo de la franja y la biblioteca conserva datos reales, sin
// categorías inventadas.
func TestPlayerGuidedCatalogStripComposition(t *testing.T) {
	if guidedPlaybackRows != playerArtCompactRows {
		t.Fatalf("the strip is %d rows, want the %d rows of the compact slot", guidedPlaybackRows, playerArtCompactRows)
	}
	for _, size := range [][2]int{{108, 23}, {64, 22}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			m := guidedSplitModel(t, size[0], size[1], "es", true, "")
			rows := playerViewRows(t, m, size[0], size[1])
			view := strings.Join(rows, "\n")
			top := guidedCatalogStripTop(t, rows, "es")
			if top < 2 || top+guidedPlaybackRows > len(rows)-2 {
				t.Fatalf("the strip starts at %d and does not fit above the footer:\n%s", top, view)
			}
			// La franja no conserva el recuadro alto ni la etiqueta retirada:
			// la regla la separa del cuerpo y la primera celda de la carátula
			// sigue en coverSixelColumn.
			if strings.Contains(view, "AHORA") || strings.Contains(view, "NOW PLAYING") {
				t.Fatalf("the strip kept the retired label:\n%s", view)
			}
			if !strings.HasPrefix(rows[top], strings.Repeat(" ", coverSixelColumn-1)+coverInitialsTop(playerArtCompact)) {
				t.Fatalf("the cover is not anchored on the first strip row at column %d: %q", coverSixelColumn, rows[top])
			}
			if !strings.HasPrefix(rows[top+3], strings.Repeat(" ", coverSixelColumn-1)+"└─────┘") {
				t.Fatalf("the cover does not use the four strip rows: %q", rows[top+3])
			}
			if !strings.HasPrefix(rows[top], strings.Repeat(" ", coverSixelColumn-1)+coverInitialsTop(playerArtCompact)) {
				t.Fatalf("the metadata moved the first art cell: %q", rows[top])
			}
			// El estado abre la franja y el indicador de conexión la cierra en
			// el extremo derecho (S3, S5). A 108 columnas el volumen comparte la
			// fila con los modos; en la franja estrecha los modos ceden su hueco
			// a la fila del álbum y el volumen sigue en la primera.
			for _, want := range []string{"Reproduciendo", "Volumen 37%", "● Conectado"} {
				if !strings.Contains(rows[top], want) {
					t.Errorf("status row lost %q: %q", want, rows[top])
				}
			}
			if !strings.HasSuffix(strings.TrimRight(ansi.Strip(rows[top]), " "), "● Conectado") {
				t.Errorf("the connection indicator is not right-aligned: %q", rows[top])
			}
			if size[0] >= playerSplitWideWidth {
				for _, want := range []string{"⇄ activado", "↻ todo"} {
					if !strings.Contains(rows[top], want) {
						t.Errorf("status row lost %q: %q", want, rows[top])
					}
				}
			} else {
				for _, want := range []string{"⇄ activado", "↻ todo"} {
					if !strings.Contains(rows[top+2], want) {
						t.Errorf("the album row lost the reflowed %q: %q", want, rows[top+2])
					}
				}
			}
			if !strings.Contains(rows[top+1], "Estrechez de Corazón") || !strings.Contains(rows[top+1], "Los Prisioneros") {
				t.Errorf("title and artist are not beside the cover: %q", rows[top+1])
			}
			if !strings.Contains(rows[top+2], "La Cultura de la Basura") {
				t.Errorf("album row lost the real album: %q", rows[top+2])
			}
			for _, want := range []string{"1:02 / 6:21 (-5:19)", "━"} {
				if !strings.Contains(rows[top+3], want) {
					t.Errorf("progress row lost %q: %q", want, rows[top+3])
				}
			}
			if strings.Contains(rows[top+3], "Volumen") || strings.Contains(rows[top+3], "Volume") {
				t.Errorf("the volume stayed on the progress row: %q", rows[top+3])
			}
			rule := strings.Repeat("─", size[0])
			if strings.TrimSpace(rows[top-1]) != rule {
				t.Fatalf("the strip is not separated by a rule: %q", rows[top-1])
			}
			// Solo el cuerpo conserva los datos reales del catálogo.
			if !strings.Contains(view, "Rock Chileno") {
				t.Fatalf("the library lost its real playlist:\n%s", view)
			}
			if size[0] >= playerSplitWideWidth && !strings.Contains(view, "Jazz") {
				t.Fatalf("the library column lost its second playlist:\n%s", view)
			}
			for _, fake := range []string{"Canciones", "Álbumes", "Artistas"} {
				if strings.Contains(view, fake) {
					t.Fatalf("the library invented the category %q:\n%s", fake, view)
				}
			}
			if size[0] >= playerSplitWideWidth {
				header := playerViewFindRow(rows, "BIBLIOTECA", "PISTAS ·", "COLA")
				if header < 0 || header >= top {
					t.Fatalf("the three columns are not above the strip:\n%s", view)
				}
				cells := []rune(rows[header])
				secondDivider := playerSplitLibraryZone + guidedDividerWidth + m.guidedTableWidth() + 1
				if len(cells) <= secondDivider || cells[playerSplitLibraryZone+1] != '│' || cells[secondDivider] != '│' {
					t.Fatalf("the columns are not 22/55/25 with spaced dividers: %q", rows[header])
				}
				if playerViewFindRow(rows, "CONTEXTO") < 0 || playerViewFindRow(rows, "2 en cola") < 0 {
					t.Fatalf("the queue column lost its real context:\n%s", view)
				}
				return
			}
			library := playerViewFindRow(rows, "BIBLIOTECA: ♪ Rock Chileno")
			search := playerViewFindRow(rows, "/ Buscar:")
			tracks := playerViewFindRow(rows, "PISTAS · Rock Chileno · 42 canciones")
			if library < 0 || search < 0 || tracks < 0 || !(library < search && search < tracks && tracks < top) {
				t.Fatalf("narrow order is not library, search, tracks, strip: %d %d %d %d\n%s",
					library, search, tracks, top, view)
			}
			summary := playerViewFindRow(rows, "COLA", "Huelga de Dolores", "Mañana en el puerto")
			if summary != top+guidedPlaybackRows {
				t.Fatalf("the queue summary is not directly below the strip: %d, want %d\n%s",
					summary, top+guidedPlaybackRows, view)
			}
		})
	}
}

// TestPlayerGuidedCatalogBoundaries recorre los bordes de las dos escenas y las
// ventanas cortas y altas: la franja nunca desaparece ni empuja la biblioteca o
// la cola, el apilado conserva su orden y el reparto sus tres columnas.
func TestPlayerGuidedCatalogBoundaries(t *testing.T) {
	for _, size := range [][2]int{{60, 22}, {107, 22}, {108, 22}, {60, 40}, {107, 40}, {108, 40}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			m := guidedSplitModel(t, size[0], size[1], "es", true, "")
			rows := playerViewRows(t, m, size[0], size[1])
			view := strings.Join(rows, "\n")
			top := guidedCatalogStripTop(t, rows, "es")
			if top < 1 || top+guidedPlaybackRows > len(rows)-2 {
				t.Fatalf("the strip does not fit at %dx%d:\n%s", size[0], size[1], view)
			}
			rule := strings.Repeat("─", size[0])
			if strings.TrimSpace(rows[top-1]) != rule {
				t.Fatalf("the strip has no separating rule at %dx%d: %q", size[0], size[1], rows[top-1])
			}
			if !strings.Contains(rows[top], "● Reproduciendo") {
				t.Fatalf("the strip lost the live status at %dx%d: %q", size[0], size[1], rows[top])
			}
			if size[0] < playerSplitWideWidth {
				library := playerViewFindRow(rows, "BIBLIOTECA: ♪ Rock Chileno")
				search := playerViewFindRow(rows, "/ Buscar:")
				heading := playerViewFindRow(rows, "PISTAS · Rock Chileno · 42 canciones")
				if library < 0 || search < 0 || heading < 0 || !(library < search && search < heading && heading < top) {
					t.Fatalf("stacked order broke at %dx%d: %d %d %d %d\n%s",
						size[0], size[1], library, search, heading, top, view)
				}
				summary := playerViewFindRow(rows, "COLA", "Huelga de Dolores")
				if summary != top+guidedPlaybackRows {
					t.Fatalf("stacked summary broke at %dx%d: %d, want %d\n%s",
						size[0], size[1], summary, top+guidedPlaybackRows, view)
				}
				return
			}
			header := playerViewFindRow(rows, "BIBLIOTECA", "PISTAS ·", "COLA")
			if header < 0 || header >= top || strings.Contains(view, "BIBLIOTECA: ♪") {
				t.Fatalf("panoramic columns broke at %dx%d:\n%s", size[0], size[1], view)
			}
		})
	}
}

// TestPlayerGuidedCatalogStripKeepsArtist comprueba que un título largo no
// desplaza al artista de la fila de identidad en el ancho mínimo.
func TestPlayerGuidedCatalogStripKeepsArtist(t *testing.T) {
	m := guidedSplitModel(t, 60, 22, "en", true, "")
	m.state.Track.Title = "Long title " + strings.Repeat("x", 37)
	m.state.Track.Artist = "Ada"
	rows := playerViewRows(t, m, 60, 22)
	identity := rows[guidedCatalogStripTop(t, rows, "en")+1]
	if !strings.Contains(identity, "Long title") || !strings.Contains(identity, "… · Ada") {
		t.Fatalf("strip must keep the shortened title and the artist: %q", identity)
	}
}

// TestPlayerGuidedCatalogNoticeKeepsStrip fija que un aviso real de sesión no
// desplaza la franja ni sus controles en el piso 60×22.
func TestPlayerGuidedCatalogNoticeKeepsStrip(t *testing.T) {
	m := guidedSplitModel(t, 60, 22, "es", true, "Reintentando Soloist")
	rows := playerViewRows(t, m, 60, 22)
	view := strings.Join(rows, "\n")
	top := guidedCatalogStripTop(t, rows, "es")
	for _, want := range []string{"Reintentando Soloist", "37%", "Reproduciendo", "1:02 / 6:21 (-5:19)"} {
		if !strings.Contains(view, want) {
			t.Fatalf("missing %q with a session notice:\n%s", want, view)
		}
	}
	if top+guidedPlaybackRows > len(rows)-2 {
		t.Fatalf("the notice pushed the strip off the window:\n%s", view)
	}
}

// TestPlayerGuidedCatalogSearchKeepsCursorAtMinimumWidth fija que la consulta
// larga se recorta antes que perder el cursor en la ventana mínima.
func TestPlayerGuidedCatalogSearchKeepsCursorAtMinimumWidth(t *testing.T) {
	m := guidedSplitModel(t, 60, 22, "es", true, "")
	m.focus = playerFocusSearch
	m.search.active = true
	m.profileKnown, m.profileName = true, ""
	m.query = strings.Repeat("búsqueda larga ", 12)
	rows := playerViewRows(t, m, 60, 22)
	row := playerViewFindRow(rows, "/ Buscar: ")
	if row < 0 || !strings.HasSuffix(strings.TrimRight(rows[row], " "), "_") {
		t.Fatalf("the focused search lost its cursor: %q\n%s", rows[max(0, row)], strings.Join(rows, "\n"))
	}
}

// TestPlayerGuidedCatalogSixelAnchorsOnStrip fija la geometría compartida: la
// imagen se coloca en la primera fila real de la franja, en coverSixelColumn, y
// el daño cubre exactamente sus cuatro filas.
func TestPlayerGuidedCatalogSixelAnchorsOnStrip(t *testing.T) {
	m := coverSixelPlayer(t, 108, 23)
	m.library.source = &libraryFake{playlists: libraryPlaylistsFixture()}
	m.preferences.Language = "es"
	view := m.View().Content
	rows := strings.Split(ansi.Strip(view), "\n")
	top := guidedCatalogStripTop(t, rows, "es")
	last := coverSixelLastLine(view)
	if coverSixelImages(view) != 1 ||
		!strings.Contains(last, fmt.Sprintf(coverFramePrefix+"%d;%d;", top+1, coverSixelColumn)) {
		t.Fatalf("the strip cover is not anchored at row %d column %d: %q",
			top+1, coverSixelColumn, last)
	}
	parts := strings.Split(m.sixel.damage, "|")
	damaged := strings.Split(ansi.Strip(parts[len(parts)-1]), "\n")
	for i := 0; i < guidedPlaybackRows; i++ {
		if damaged[i] != rows[top+i] {
			t.Fatalf("damage row %d = %q, want %q", i, damaged[i], rows[top+i])
		}
	}
	if len(parts) != 6 || !strings.Contains(m.sixel.damage, "|70x80|") {
		t.Fatalf("damage does not cover exactly the strip rows: %q", m.sixel.damage)
	}
	if strings.Contains(view, coverInitialsTop(playerArtCompact)) {
		t.Fatal("the fallback initials were drawn over the Sixel image")
	}
	before := m.sixel.damage
	m.state.PositionMS += 30000
	if updated := m.View().Content; updated == view || m.sixel.damage == before {
		t.Fatal("the progress row under the strip must refresh its damage")
	}
	if !strings.Contains(ansi.Strip(m.sixel.damage), "0:30 / 6:21") {
		t.Fatalf("the damage does not carry the new progress row: %q", m.sixel.damage)
	}
	// La misma geometría se usa al cambiar de tamaño dentro de la franja.
	model, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m = model.(*playerModel)
	rows = strings.Split(ansi.Strip(m.View().Content), "\n")
	top = guidedCatalogStripTop(t, rows, "es")
	if last := coverSixelLastLine(m.View().Content); !strings.Contains(last, fmt.Sprintf(coverFramePrefix+"%d;%d;", top+1, coverSixelColumn)) {
		t.Fatalf("the resized strip anchor moved: %q", last)
	}
}

// TestPlayerGuidedCatalogRemovePromptNeverOverflows recorre el borde real de la
// confirmación destructiva en las dos escenas: siempre que el diálogo se abre,
// el texto completo cabe y la vista conserva el alto; cuando no cabe, el
// respaldo seguro la rechaza.
func TestPlayerGuidedCatalogRemovePromptNeverOverflows(t *testing.T) {
	for _, size := range [][2]int{{60, 22}, {108, 22}, {108, 23}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			for words := 5; words <= 60; words += 5 {
				track := strings.Repeat("Track ", words)
				playlist := strings.Repeat("Lista ", words)
				m, source := guidedOpenRemoval(t, size[0], size[1], track, playlist)
				if got := guidedSavePhase(m); got != saveConfirming {
					continue
				}
				rows := playerViewRows(t, m, size[0], size[1])
				want := "Remove " + strings.TrimSpace(track) + " from " + strings.TrimSpace(playlist) + "?"
				if got := guidedConfirmationText(t, rows); got != want {
					t.Fatalf("%d words: confirmation = %q, want %q:\n%s", words, got, want, strings.Join(rows, "\n"))
				}
				m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
				if len(source.removed()) != 0 {
					t.Fatal("Esc removed the track")
				}
			}
		})
	}
}
