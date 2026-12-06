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

// compactPlayerTop identifica el marco por su estado, no por las otras cajas.
func compactPlayerTop(row string) bool {
	plain := ansi.Strip(row)
	return strings.HasSuffix(plain, "┐") &&
		(strings.HasPrefix(plain, "┌─ ▶ ") || strings.HasPrefix(plain, "┌─ ❚❚ "))
}

func TestCompactPlayerGeometry(t *testing.T) {
	// La escena guiada no usa esta caja: el respaldo clásico solo alcanza la
	// banda compacta por debajo del piso de 22 filas y gasta su ranura de 7×4.
	for _, size := range []struct{ w, h, cols, rows, total, start int }{
		{120, 21, 7, 4, 7, 0}, {80, 20, 7, 4, 7, 0},
		{100, 21, 7, 4, 7, 0}, {180, 21, 7, 4, 7, 0},
	} {
		t.Run(fmt.Sprintf("%dx%d", size.w, size.h), func(t *testing.T) {
			m := coverSixelPlayer(t, size.w, size.h)
			m.state.PositionMS = 134000
			m.state.PlaylistContext = "Rock Chileno"
			rows := strings.Split(ansi.Strip(m.View()), "\n")
			if len(rows) != size.h {
				t.Fatalf("height %d, want %d", len(rows), size.h)
			}
			top := size.h - size.total
			if !compactPlayerTop(rows[top]) {
				t.Fatalf("expected standard player top at %d: %q", top, rows[top])
			}
			if !strings.HasPrefix(rows[size.h-1], "└") || !strings.HasSuffix(rows[size.h-1], "┘") {
				t.Fatal("missing bottom corners")
			}
			for i, text := range []string{m.state.Track.Title, m.state.Track.Artist, m.state.Track.Album} {
				if text != "" && !strings.Contains(rows[top+1+size.start+i], text) {
					t.Fatalf("metadata %q not centered at row %d", text, size.start+i)
				}
			}
			progress := rows[size.h-2]
			if !strings.HasPrefix(progress, "│  2:14 / 6:21 (-4:07)  ") || !strings.HasSuffix(progress, "─│") {
				t.Fatalf("lower full-width progress: %q", progress)
			}
			for _, row := range rows[top:] {
				if strings.Contains(row, "Playlist:") || strings.Contains(row, "Lista:") {
					t.Fatalf("redundant player playlist: %q", row)
				}
			}
			art, ok := m.coverSixelArt()
			if !ok || art.image.Bounds().Dx() != size.cols*10 || art.image.Bounds().Dy() != size.rows*20 {
				t.Fatalf("wrong pixel slot: %+v", art)
			}
		})
	}
}

// TestPlayerGuidedSplitAdjacentFramesAndContext fija que el reparto guiado
// conserva la cola y su contexto sobre la franja, sin el recuadro alto: la
// franja ocupa las cuatro filas anteriores a la regla del pie y su propia regla
// la separa del cuerpo.
func TestPlayerGuidedSplitAdjacentFramesAndContext(t *testing.T) {
	m := e6DeclaredWorkspace(t)
	rows := playerViewRows(t, m, 120, 30)
	strip := guidedCatalogStripTop(t, rows, "es")
	if strip+guidedPlaybackRows != len(rows)-2 || rows[len(rows)-2] != strings.Repeat("─", 120) {
		t.Fatalf("the strip does not end above the footer rule:\n%s", strings.Join(rows, "\n"))
	}
	if strings.TrimSpace(rows[strip-1]) != strings.Repeat("─", 120) {
		t.Fatalf("the body is not separated from the strip by a rule:\n%s", strings.Join(rows, "\n"))
	}
	if !strings.Contains(strings.Join(rows[:strip-1], "\n"), "CONTEXTO") {
		t.Fatal("queue context removed")
	}
	if strings.Contains(strings.Join(rows[strip:], "\n"), "┌─ AHORA") {
		t.Fatal("the guided strip kept the old box heading")
	}
	if rows[3] != strings.Repeat("─", 120) {
		t.Fatal("header separator removed")
	}
}

// Los textos largos y las dos lenguas conservan tiempo completo y controles.
func TestCompactPlayerPreservesLongValues(t *testing.T) {
	for _, language := range []string{"en", "es"} {
		for _, size := range [][2]int{{120, 34}, {80, 24}, {40, 12}} {
			m, _ := playerViewModel(t, size[0], size[1], playerState{
				Connected: true, Status: "playing", Volume: 37, PositionMS: 3723000,
				Device: strings.Repeat("Remote", 40),
				Track:  playerTrack{Title: strings.Repeat("界", 100), Artist: "Artist", Album: "Album", DurationMS: 7200000},
			})
			m.(*playerModel).preferences.Language = language
			rows := playerViewRows(t, m, size[0], size[1])
			view := strings.Join(rows, "\n")
			for _, want := range []string{"1:02:03 / 2:00:00 (-57:57)", "37%", "…"} {
				if !strings.Contains(view, want) {
					t.Fatalf("%s %dx%d lost %q:\n%s", language, size[0], size[1], want, view)
				}
			}
			if size[0] == 40 && strings.Contains(view, "Remote") {
				t.Fatal("remote device displaced essential minimum controls")
			}
		}
	}
}

func TestCompactPlayerShowsRemoteDeviceAt60Columns(t *testing.T) {
	m, _ := playerViewModel(t, 60, 20, playerState{
		Connected: true, Status: "playing", Volume: 37, Device: "Kitchen", OptionsKnown: true,
		Track: playerTrack{Title: "Track", DurationMS: 180000},
	})
	m.(*playerModel).preferences.Language = "en"
	for _, row := range playerViewRows(t, m, 60, 20) {
		if !compactPlayerTop(row) {
			continue
		}
		for _, want := range []string{"Playing", "⇄ off", "↻ off", "Volume 37%", "Device Kitchen"} {
			if !strings.Contains(row, want) {
				t.Errorf("player header lost %q: %q", want, row)
			}
		}
		return
	}
	t.Fatal("missing player header")
}

// TestPlayerGuidedSplitFocusAccentsItsHeadings sustituye el foco de marcos
// completos del respaldo clásico —inalcanzable sobre el piso guiado— por el de
// la composición que sí se dibuja: cada encabezado de columna toma el acento
// cuando su zona tiene el foco, la cola solo cuando la tabla la muestra, y la
// caja del reproductor sigue apagada.
func TestPlayerGuidedSplitFocusAccentsItsHeadings(t *testing.T) {
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
	m := e6DeclaredWorkspace(t).(*playerModel)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	for _, step := range []struct {
		key   tea.KeyMsg
		focus playerPanel
		queue bool
	}{
		{tea.KeyMsg{Type: tea.KeyEsc}, playerFocusTable, false},
		{playerViewKey("l"), playerFocusSidebar, false},
		{tea.KeyMsg{Type: tea.KeyTab}, playerFocusSidebar, false},
		{playerViewKey("c"), playerFocusTable, true},
		{playerViewKey("/"), playerFocusSearch, false},
		{tea.KeyMsg{Type: tea.KeyEsc}, playerFocusTable, true},
	} {
		m.Update(step.key)
		if m.focus != step.focus {
			t.Fatalf("key %v focus %v, want %v", step.key, m.focus, step.focus)
		}
		rows := strings.Split(m.View(), "\n")
		styles := guidedPlayerStyles(m.styles(), m.preferences.Theme)
		heading := m.mainTitle()
		if m.saveTo.phase == saveIdle && !m.search.active && m.library.open() {
			heading = m.text("TRACKS · ", "PISTAS · ") + heading
		}
		header := playerViewFindRow(rows, m.text("LIBRARY", "BIBLIOTECA"), heading, m.text("QUEUE", "COLA"))
		if header < 0 {
			t.Fatalf("missing the three guided headings:\n%s", strings.Join(rows, "\n"))
		}
		check := func(label string, width int, active bool) {
			style := styles.muted
			if active {
				style = styles.accent
			}
			if !strings.Contains(rows[header], style.Render(playerPad(label, width))) {
				t.Fatalf("heading %q does not use the expected focus: %q", label, rows[header])
			}
		}
		check(m.text("LIBRARY", "BIBLIOTECA"), playerSplitLibraryZone, m.focus == playerFocusSidebar)
		check(heading, m.guidedTableWidth(), m.focus == playerFocusTable)
		check(m.text("QUEUE", "COLA"), playerSplitQueueZone, step.queue)
		strip := guidedCatalogStripTop(t, rows, "es")
		label := m.text("NOW PLAYING", "AHORA")
		if !strings.Contains(rows[strip], styles.guided.dim.Render(label)) {
			t.Fatalf("the strip label is not neutral: %q", rows[strip])
		}
		if !strings.HasPrefix(rows[strip], styles.guided.surface.Render(strings.Repeat(" ", coverSixelColumn-1))) {
			t.Fatalf("the strip does not paint the scene surface: %q", rows[strip])
		}
	}
}
