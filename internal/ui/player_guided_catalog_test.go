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
	return top + 1
}

func TestPlayerGuidedCatalogStripKeepsArtist(t *testing.T) {
	m := guidedSplitModel(t, 60, 22, "en", true, "")
	m.state.Track.Title = "Long title " + strings.Repeat("x", 60)
	m.state.Track.Artist = "Ada"
	rows := playerViewRows(t, m, 60, 22)
	top := guidedCatalogStripTop(t, rows, "en")
	if !strings.Contains(rows[top], "Long title") || !strings.Contains(rows[top], "…") ||
		strings.Contains(rows[top], "Ada") || !strings.Contains(rows[top+1], "Ada") {
		t.Fatalf("expected title and artist on separate rows: %q, %q", rows[top], rows[top+1])
	}
}

func TestPlayerGuidedPlayingTrackKeepsSelectionStyle(t *testing.T) {
	m := guidedSplitModel(t, 108, 23, "es", true, "")
	m.focus = playerFocusTable
	m.state.Track.URI = "spotify:track:active"
	styles := guidedPlayerStyles(m.styles(), m.preferences.Theme)

	unfocused := m.guidedTrackRow(60, 0, false, m.state.Track, styles)
	if unfocused.painted || unfocused.style.Render("style") != styles.accent.Render("style") {
		t.Fatal("the playing row must use the theme accent outside focus")
	}
	playing := m.guidedTrackRow(60, 0, true, m.state.Track, styles)
	otherTrack := m.state.Track
	otherTrack.URI = "spotify:track:other"
	selected := m.guidedTrackRow(60, 0, true, otherTrack, styles)
	if playing.painted || playing.style.Render("style") != selected.style.Render("style") {
		t.Fatal("the playing row must use the normal selection style when focused")
	}
	if !strings.HasPrefix(playing.text, "▶") || !strings.HasPrefix(selected.text, "›") ||
		strings.TrimPrefix(playing.text, "▶") != strings.TrimPrefix(selected.text, "›") {
		t.Fatalf("the playing icon must be the only difference between focused rows: %q, %q", playing.text, selected.text)
	}
}

func TestPlayerGuidedPlaybackUsesThemeAccentForActiveModes(t *testing.T) {
	m := guidedSplitModel(t, 60, 22, "es", true, "")
	m.state.Device = "Living Room Speaker"
	m.state.Shuffle, m.state.Repeat = true, "track"
	styles := guidedPlayerStyles(m.styles(), "dark")
	border, reflow := m.guidedStripStatus(styles, 55)
	for _, label := range []string{"● Reproduciendo", m.shuffleLabel(), m.repeatLabel()} {
		if !strings.Contains(border+reflow, styles.accent.Render(label)) {
			t.Errorf("%q did not use the theme accent", label)
		}
	}
	if !strings.Contains(ansi.Strip(border), m.volumeLabel()) ||
		!strings.Contains(ansi.Strip(border), "● Conectado") {
		t.Fatalf("the compact border lost the volume or the connection: %q", ansi.Strip(border))
	}
	m.state.Shuffle, m.state.Repeat = false, "off"
	border, reflow = m.guidedStripStatus(styles, 55)
	for _, label := range []string{m.shuffleLabel(), m.repeatLabel()} {
		if !strings.Contains(border+reflow, styles.guided.dim.Render(label)) {
			t.Errorf("%q did not use the inactive color", label)
		}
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
	if row < 0 || !strings.HasSuffix(strings.TrimRight(strings.TrimSuffix(rows[row], "│"), " "), "_") {
		t.Fatalf("the focused search lost its cursor: %q\n%s", rows[max(0, row)], strings.Join(rows, "\n"))
	}
}

// TestPlayerGuidedCatalogSixelAnchorsOnStrip fija la geometría compartida: la
// imagen se coloca en la primera fila real de la franja, en coverGraphicColumn, y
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
		!strings.Contains(last, fmt.Sprintf(coverFramePrefix+"%d;%d;", top+1, coverGraphicColumn+1)) {
		t.Fatalf("the strip cover is not anchored at row %d column %d: %q",
			top+1, coverGraphicColumn+1, last)
	}
	parts := strings.Split(m.graphics.damage, "|")
	damaged := strings.Split(ansi.Strip(parts[len(parts)-1]), "\n")
	for i := 0; i < guidedPlaybackRows; i++ {
		if damaged[i] != rows[top+i] {
			t.Fatalf("damage row %d = %q, want %q", i, damaged[i], rows[top+i])
		}
	}
	if len(parts) != 6 || !strings.Contains(m.graphics.damage, "|70x80|") {
		t.Fatalf("damage does not cover exactly the strip rows: %q", m.graphics.damage)
	}
	if strings.Contains(view, coverInitialsTop(playerArtCompact)) {
		t.Fatal("the fallback initials were drawn over the Sixel image")
	}
	before := m.graphics.damage
	m.state.PositionMS += 30000
	if updated := m.View().Content; updated == view || m.graphics.damage == before {
		t.Fatal("the progress row under the strip must refresh its damage")
	}
	if !strings.Contains(ansi.Strip(m.graphics.damage), "0:30 / 6:21") {
		t.Fatalf("the damage does not carry the new progress row: %q", m.graphics.damage)
	}
	// La misma geometría se usa al cambiar de tamaño dentro de la franja.
	model, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m = model.(*playerModel)
	rows = strings.Split(ansi.Strip(m.View().Content), "\n")
	top = guidedCatalogStripTop(t, rows, "es")
	if last := coverSixelLastLine(m.View().Content); !strings.Contains(last, fmt.Sprintf(coverFramePrefix+"%d;%d;", top+1, coverGraphicColumn+1)) {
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
