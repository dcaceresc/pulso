package ui

import (
	"context"
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// helpOpened asserts the full-screen help view replaced the workspace.
func helpOpened(t *testing.T, m tea.Model) string {
	t.Helper()
	view := playerViewText(t, m, "Global", "Zones", "Library", "Table", "Search")
	for _, gone := range []string{"LIBRARY:", "Search: ", "┌─"} {
		if strings.Contains(view, gone) {
			t.Fatalf("help left the workspace %q visible:\n%s", gone, view)
		}
	}
	return view
}

// helpZones son las zonas alcanzables, con la tecla que lleva a cada una.
func helpZones() []struct{ name, zone string } {
	return []struct{ name, zone string }{
		{"table", ""},
		{"queue", "c"},
		{"sidebar", "l"},
	}
}

func TestHelpOpensFromEveryZone(t *testing.T) {
	for _, tt := range helpZones() {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := playerViewModel(t, 120, 40, playerState{Connected: true, SessionID: 4})
			if tt.zone != "" {
				m, _ = m.Update(playerViewKey(tt.zone))
			}
			focus := m.(*playerModel).focus
			m, cmd := m.Update(playerViewKey("?"))
			if cmd != nil {
				t.Fatal("? scheduled work")
			}
			helpOpened(t, m)
			if got := m.(*playerModel).focus; got != focus {
				t.Fatalf("? moved the focus from %v to %v", focus, got)
			}
		})
	}
}

// TestHelpIsTheOnlyKeyReference prueba que `?` es la única ayuda: `F1` ya no
// abre nada y dentro del campo de texto `?` es texto.
func TestHelpIsTheOnlyKeyReference(t *testing.T) {
	m, _ := playerViewModel(t, 120, 40, playerState{Connected: true})
	m, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyF1})
	if cmd != nil {
		t.Fatal("F1 scheduled work")
	}
	if view := ansi.Strip(m.View().Content); strings.Contains(view, "Pulso · Help") {
		t.Fatalf("F1 opened the help view:\n%s", view)
	}
	m, _ = m.Update(playerViewKey("/"))
	m, _ = m.Update(playerViewKey("?"))
	playerViewText(t, m, "Search: ?_")
	if strings.Contains(ansi.Strip(m.View().Content), "Pulso · Help") {
		t.Fatal("? inside the search field opened the help view")
	}
}

func TestHelpClosesToPreviousZoneAndCursor(t *testing.T) {
	for _, tt := range []struct {
		name string
		key  tea.KeyPressMsg
	}{
		{"question mark", playerViewKey("?")},
		{"escape", tea.KeyPressMsg{Code: tea.KeyEsc}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m, out := playerViewModel(t, 120, 40, playerState{
				Connected: true,
				Queue:     []playerTrack{{Title: "A"}, {Title: "B"}, {Title: "C"}},
			})
			m, _ = m.Update(playerViewKey("j"))
			playerViewText(t, m, "›  2  B")
			before := ansi.Strip(m.View().Content)
			m, _ = m.Update(playerViewKey("?"))
			helpOpened(t, m)
			m, cmd := m.Update(tt.key)
			if cmd != nil {
				t.Fatalf("%q while help is open scheduled work", tt.key.String())
			}
			if after := ansi.Strip(m.View().Content); after != before {
				t.Fatalf("closing help with %q changed the workspace:\n%s", tt.name, after)
			}
			if got := m.(*playerModel).focus; got != playerFocusTable {
				t.Fatalf("closing help left the focus on %v", got)
			}
			playerViewText(t, m, "›  2  B")
			playerViewNoFooter(t, m)
			if len(out) != 0 {
				t.Fatal("closing help sent a command")
			}
		})
	}
	t.Run("sidebar", func(t *testing.T) {
		m, _ := playerViewModel(t, 120, 40, playerState{Connected: true})
		m, _ = m.Update(playerViewKey("l"))
		before := ansi.Strip(m.View().Content)
		m, _ = m.Update(playerViewKey("?"))
		helpOpened(t, m)
		m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
		if after := ansi.Strip(m.View().Content); after != before {
			t.Fatalf("closing help changed the sidebar workspace:\n%s", after)
		}
		if got := m.(*playerModel).focus; got != playerFocusSidebar {
			t.Fatalf("closing help left the focus on %v", got)
		}
	})
}

// TestHelpQuitsOnExitKeys prueba que las teclas globales de salida siguen
// valiendo sobre la ayuda: `q` y `Ctrl+C` cierran la aplicación.
func TestHelpQuitsOnExitKeys(t *testing.T) {
	for _, tt := range []struct {
		name string
		key  tea.KeyPressMsg
	}{
		{"q", playerViewKey("q")},
		{"ctrl+c", tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m, out := playerViewModel(t, 120, 40, playerState{Connected: true, SessionID: 3, Volume: 40})
			m, _ = m.Update(playerViewKey("?"))
			helpOpened(t, m)
			m, quit := m.Update(tt.key)
			if _, ok := playerViewRun(t, quit).(tea.QuitMsg); !ok || m.View().Content != "" {
				t.Fatalf("%q did not quit from the help view", tt.key.String())
			}
			if len(out) != 0 {
				t.Fatal("quitting from help sent a playback command")
			}
		})
	}
}

func TestHelpIgnoresOtherKeys(t *testing.T) {
	m, out := playerViewModel(t, 120, 40, playerState{Connected: true, SessionID: 3, Volume: 40})
	m, _ = m.Update(playerViewKey("?"))
	before := ansi.Strip(m.View().Content)
	focus := m.(*playerModel).focus
	keys := []tea.KeyPressMsg{
		{Code: tea.KeyTab}, {Code: tea.KeyTab, Mod: tea.ModShift}, playerViewKey("j"), playerViewKey("k"),
		{Code: tea.KeyDown}, {Code: tea.KeyUp}, {Code: tea.KeySpace}, {Code: tea.KeyEnter},
		{Code: tea.KeyLeft}, {Code: tea.KeyRight}, {Code: tea.KeyF1}, {Code: tea.KeyF2}, {Code: tea.KeyF3},
		playerViewKey("s"), playerViewKey("r"), playerViewKey("+"), playerViewKey("-"),
		playerViewKey("n"), playerViewKey("b"), playerViewKey("/"), playerViewKey("l"),
		playerViewKey("c"), playerViewKey("a"), playerViewKey("x"), playerViewKey("d"),
	}
	for _, key := range keys {
		var cmd tea.Cmd
		m, cmd = m.Update(key)
		if cmd != nil {
			t.Fatalf("%q while help is open scheduled work", key.String())
		}
	}
	if got := m.(*playerModel).focus; got != focus {
		t.Fatalf("a key moved the focus to %v behind help", got)
	}
	if after := ansi.Strip(m.View().Content); after != before {
		t.Fatalf("a key changed the help view:\n%s", after)
	}
	if len(out) != 0 {
		t.Fatal("help forwarded a playback command")
	}
	if got := m.(*playerModel).preferences.Language; got != "en" {
		t.Fatalf("F2 changed the language while help is open: %q", got)
	}
}

// TestHelpListsEveryBinding fija que la ayuda, ahora la única referencia de
// teclas, nombre cada enlace del modelo y ninguna tecla retirada.
func TestHelpListsEveryBinding(t *testing.T) {
	m, _ := playerViewModel(t, 120, 40, playerState{Connected: true})
	m, _ = m.Update(playerViewKey("?"))
	view := helpOpened(t, m)
	for _, want := range []string{
		"q / <Ctrl+C>", "<Space>", "<←→>", "n / b", "+/-", "s", "r", "d", "<F2> / <F3>", "?", "<Esc>",
		"1 / /", "2", "3", "4", "c", "<↑↓> / jk", "<Enter>", "a", "x", "<Backspace>",
		"Quit", "Play or pause", "10 s", "next or previous track", "volume",
		"shuffle playback", "repeat off, all, or track", "discover songs similar to the playing track", "Language or theme", "Help",
		"back to the table or cancel", "Library", "Search", "Playlists", "Content", "Queue",
		"move the cursor", "open the section or playlist", "shuffle the selected playlist",
		"play the row", "save the playing track to a playlist",
		"remove the highlighted track from the open playlist", "search", "delete", "leave the field",
	} {
		if !strings.Contains(view, want) {
			t.Fatalf("the help screen misses %q:\n%s", want, view)
		}
	}
	for _, gone := range []string{"Tab focus", "Tab:", "Shift+Tab", "F1", "next panel", "previous panel"} {
		if strings.Contains(view, gone) {
			t.Fatalf("the help screen still lists the retired %q:\n%s", gone, view)
		}
	}
}

func TestHelpLocalized(t *testing.T) {
	m := NewPlayerModelWithPreferences(context.Background(), nil, nil, 120, 40, preferences{Language: "es", Theme: "standard"}, nil, "", nil)
	m, _ = m.Update(playerViewKey("?"))
	view := playerViewText(t, m, "Pulso · Ayuda", "Global", "Zonas", "Biblioteca", "Tabla", "Búsqueda",
		"Salir", "Reproducir o pausar", "volumen", "Ayuda", "cerrar", "Cola", "mover el cursor",
		"reproducir la fila", "guardar la pista en una lista", "quitar la pista marcada de la lista abierta")
	for _, gone := range []string{"Zones", "Library", "Table", "Search", "play or pause", "next or previous track"} {
		if strings.Contains(view, gone) {
			t.Fatalf("Spanish help kept %q:\n%s", gone, view)
		}
	}
}

// TestHelpLabelsMatchTheLegend fija que la tabla de teclas usa las mismas
// palabras que la leyenda del pie en las dos lenguas (T5, S6).
func TestHelpLabelsMatchTheLegend(t *testing.T) {
	for _, probe := range []struct {
		name, language string
		want           []string
	}{
		{"english", "en", []string{"Quit", "Play or pause", "10 s", "Library", "Queue", "Help", "Language or theme"}},
		{"spanish", "es", []string{"Salir", "Reproducir o pausar", "10 s", "Biblioteca", "Cola", "Ayuda", "Idioma o tema"}},
	} {
		t.Run(probe.name, func(t *testing.T) {
			m := NewPlayerModelWithPreferences(context.Background(), nil, nil, 120, 40, preferences{Language: probe.language, Theme: "standard"}, nil, "", nil)
			m, _ = m.Update(playerViewKey("?"))
			view := ansi.Strip(m.View().Content)
			if !strings.Contains(view, "<Esc> / ?") {
				t.Fatalf("the help view did not open:\n%s", view)
			}
			for _, want := range probe.want {
				if !strings.Contains(view, want) {
					t.Fatalf("the help screen misses the legend word %q:\n%s", want, view)
				}
			}
		})
	}
}

// TestHelpKeepsOneStateSetForEverySession fija la decisión de composición
// (S5, S6): la ayuda ya no tiene una variante sin catálogo. La única escena
// escribe el estado, el dispositivo, el aleatorio y la repetición en su
// franja, así que la ayuda no añade filas de sesión en ninguna variante.
func TestHelpKeepsOneStateSetForEverySession(t *testing.T) {
	for _, probe := range []struct {
		width, height int
		language      string
		source        librarySource
	}{
		{80, 24, "en", nil},
		{60, 22, "es", nil},
		{120, 40, "en", &libraryFake{playlists: libraryPlaylistsFixture()}},
	} {
		t.Run(fmt.Sprintf("%dx%d/%s", probe.width, probe.height, probe.language), func(t *testing.T) {
			state := guidedSplitState("")
			state.Device = "Desk Speaker"
			m, _, _ := libraryNewPlayer(t, probe.width, probe.height, preferences{Language: probe.language}, state, probe.source, nil, "")
			main := ansi.Strip(m.View().Content)
			// La única escena escribe el estado real en su franja; el indicador
			// conectado nombra el dispositivo aunque no haya fuente del catálogo.
			for _, want := range map[string][]string{
				"en": {"Desk Speaker", "Shuffle: on", "Repeat: All"},
				"es": {"Conectado | Desk", "Aleatorio: activado", "Repetición: Todo"},
			}[probe.language] {
				if !strings.Contains(main, want) {
					t.Fatalf("the strip lost the session state %q:\n%s", want, main)
				}
			}
			m, _ = m.Update(playerViewKey("?"))
			rows := playerViewRows(t, m, probe.width, probe.height)
			view := strings.Join(rows, "\n")
			for _, gone := range []string{"Session", "Sesión"} {
				if strings.Contains(view, gone) {
					t.Errorf("help kept the single-scene session section %q:\n%s", gone, view)
				}
			}
		})
	}
}

func TestHelpBounds(t *testing.T) {
	m, _ := playerViewModel(t, 120, 40, playerState{Connected: true, Status: "playing"})
	m, _ = m.Update(playerViewKey("?"))
	for _, size := range []struct{ width, height int }{
		{120, 40}, {100, 30}, {80, 24}, {40, 12}, {20, 8}, {1, 1}, {0, 10}, {10, 0},
	} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			rows := playerViewRows(t, m, size.width, size.height)
			if size.width < 1 || size.height < 1 {
				return
			}
			view := strings.Join(rows, "\n")
			for _, r := range view {
				if r == '\n' {
					continue
				}
				if r >= 0x1F000 {
					t.Fatalf("emoji %q in the help screen at %dx%d", r, size.width, size.height)
				}
				if lipgloss.Width(string(r)) != 1 {
					t.Fatalf("wide glyph %q in the help screen at %dx%d", r, size.width, size.height)
				}
			}
		})
	}
}
