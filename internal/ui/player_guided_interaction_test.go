package ui

import (
	"context"
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/dcaceresc/pulso/internal/spotify"
)

// guidedRemoveFixture sirve una lista con una pista de nombre largo y registra
// las retiradas: la confirmación destructiva tiene que poder leerse entera antes
// de que Enter quite nada.
func guidedRemoveFixture(track, playlist string) *saveFake {
	source := newSaveFake(func(context.Context, int) ([]libraryPlaylist, int, bool, error) {
		return []libraryPlaylist{{Name: playlist, URI: "spotify:playlist:clasicos", Total: 1}}, 1, false, nil
	})
	source.items = func(context.Context, string, int) (spotify.PlaylistItemsPage, error) {
		return spotify.PlaylistItemsPage{
			Tracks: []libraryTrack{{Name: track, URI: "spotify:track:one"}},
			Total:  1, Snapshot: "snapshot-fixture",
		}, nil
	}
	return source
}

// guidedConfirmationText recoge las filas que dibujan la confirmación de quitar
// y las une con espacios, como las lee una persona: el texto envuelto no puede
// perder palabras ni cambiar de orden.
func guidedConfirmationText(t *testing.T, rows []string) string {
	t.Helper()
	var prompt []string
	for _, row := range rows {
		row = strings.TrimSpace(row)
		if len(prompt) > 0 && (row == "" || strings.ContainsRune("┌└│─", []rune(row)[0])) {
			break
		}
		if len(prompt) > 0 || (strings.HasPrefix(row, "Remove ") && !strings.HasPrefix(row, "Remove from playlist")) {
			prompt = append(prompt, row)
		}
	}
	return strings.Join(prompt, " ")
}

// TestPlayerGuidedStackedKeepsFullRemoveConfirmation fija la confirmación
// destructiva del apilado guiado: el texto completo de la pista y la lista se
// dibuja envuelto dentro de la ventana, también en el piso 60×22, y Esc sigue
// cancelando sin tocar Spotify.
func TestPlayerGuidedStackedKeepsFullRemoveConfirmation(t *testing.T) {
	const track = "Bohemian Rhapsody (Live at Wembley Stadium, 1986 — Remastered Anniversary Edition)"
	const playlist = "Clásicos del Rock Chileno y Latinoamericano — versión para carretera"
	want := "Remove " + track + " from " + playlist + "?"
	for _, size := range [][2]int{{100, 30}, {60, 22}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			source := guidedRemoveFixture(track, playlist)
			m, _, _ := libraryNewPlayer(t, size[0], size[1], preferences{Language: "en"}, guidedSplitState(""), source, nil, "")
			opened, cmd := libraryOpenFirst(t, m)
			m = librarySettle(t, opened, cmd)
			m, cmd = m.Update(playerViewKey("x"))
			if cmd != nil {
				t.Fatal("opening the confirmation sent a command")
			}
			rows := playerViewRows(t, m, size[0], size[1])
			if got := guidedConfirmationText(t, rows); got != want {
				t.Fatalf("confirmation = %q, want %q:\n%s", got, want, strings.Join(rows, "\n"))
			}
			m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
			if len(source.removed()) != 0 {
				t.Fatal("cancelling removed the track")
			}
		})
	}
}

// TestPlayerGuidedStackedRefusesUnfittableRemoveConfirmation fija el respaldo
// seguro: cuando la confirmación completa no cabe ni envuelta, la tecla no abre
// un diálogo recortado ni deja ejecutar la retirada; usa el aviso de fallo que
// ya existe y Enter no quita nada.
func TestPlayerGuidedStackedRefusesUnfittableRemoveConfirmation(t *testing.T) {
	track := strings.Repeat("Track ", 80)
	playlist := strings.Repeat("Lista ", 80)
	source := guidedRemoveFixture(track, playlist)
	m, _, _ := libraryNewPlayer(t, 60, 22, preferences{Language: "en"}, guidedSplitState(""), source, nil, "")
	opened, cmd := libraryOpenFirst(t, m)
	m = librarySettle(t, opened, cmd)
	m, cmd = m.Update(playerViewKey("x"))
	if cmd != nil {
		t.Fatal("refusing the confirmation sent a command")
	}
	rows := playerViewRows(t, m, 60, 22)
	view := strings.Join(rows, "\n")
	if strings.Contains(view, "Remove "+track) {
		t.Fatalf("a confirmation that does not fit was still opened:\n%s", view)
	}
	if !strings.Contains(view, "Could not remove") {
		t.Fatalf("the safe refusal notice is missing:\n%s", view)
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if len(source.removed()) != 0 {
		t.Fatal("Enter removed the track without a complete confirmation")
	}
}

// TestPlayerGuidedSplitKeepsContextWhenQueueEmpty fija que la cola vacía no
// borra el contexto real que Soloist informa: el aviso de cola vacía y el
// bloque CONTEXTO conviven cuando la columna tiene filas suficientes.
func TestPlayerGuidedSplitKeepsContextWhenQueueEmpty(t *testing.T) {
	for _, size := range [][2]int{{120, 30}, {108, 22}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			source := newSaveFake(libraryPlaylistsFixture())
			state := guidedSplitState("")
			state.PlaylistContext = "Soloist Context"
			state.Queue = nil
			m, _, _ := libraryNewPlayer(t, size[0], size[1], preferences{Language: "en"}, state, source, nil, "")
			view := ansi.Strip(m.View().Content)
			for _, want := range []string{"Nothing here yet", "CONTEXT", "Soloist Context", "Upcoming: 0"} {
				if !strings.Contains(view, want) {
					t.Errorf("%dx%d: missing %q in an empty queue:\n%s", size[0], size[1], want, view)
				}
			}
		})
	}
}

func TestPlayerGuidedQueueScrollsPastTen(t *testing.T) {
	state := guidedSplitState("")
	state.PlaylistContext = "Playlist context"
	state.Queue = make([]playerTrack, 15)
	for i := range state.Queue {
		state.Queue[i].Title = fmt.Sprintf("Upcoming %02d", i+1)
	}
	m, _, _ := libraryNewPlayer(t, 108, 23, preferences{Language: "en"}, state,
		newSaveFake(libraryPlaylistsFixture()), nil, "")
	m, _ = m.Update(playerViewKey("c"))
	for range 14 {
		m, _ = m.Update(playerViewKey("j"))
	}
	rows := playerViewRows(t, m, 108, 23)
	if playerViewFindRow(rows, "› 15", "Upcoming 15") < 0 ||
		playerViewFindRow(rows, "Upcoming: 15") < 0 {
		t.Fatalf("queue lost the last track or upcoming count:\n%s", strings.Join(rows, "\n"))
	}
}

// guidedOpenRemoval opens the fixture playlist and the remove confirmation,
// leaving the fake writer ready to record any operation Enter might send.
func guidedOpenRemoval(t *testing.T, width, height int, track, playlist string) (tea.Model, *saveFake) {
	t.Helper()
	source := guidedRemoveFixture(track, playlist)
	m, _, _ := libraryNewPlayer(t, width, height, preferences{Language: "en"}, guidedSplitState(""), source, nil, "")
	opened, cmd := libraryOpenFirst(t, m)
	m = librarySettle(t, opened, cmd)
	m, cmd = m.Update(playerViewKey("x"))
	if cmd != nil {
		t.Fatal("opening the confirmation sent a command")
	}
	return m, source
}

func guidedSavePhase(m tea.Model) savePhase { return m.(*playerModel).saveTo.phase }

// TestPlayerGuidedSplitKeepsFullRemoveConfirmation fija la confirmación del
// reparto panorámico: el texto completo se dibuja envuelto por palabras, sin la
// copa recortada que antes podía dejar el desbordamiento, y Esc no quita nada.
func TestPlayerGuidedSplitKeepsFullRemoveConfirmation(t *testing.T) {
	const track = "Bohemian Rhapsody (Live at Wembley Stadium, 1986 — Remastered Anniversary Edition)"
	const playlist = "Clásicos del Rock Chileno y Latinoamericano — versión para carretera"
	want := "Remove " + track + " from " + playlist + "?"
	m, source := guidedOpenRemoval(t, 120, 30, track, playlist)
	if got := guidedSavePhase(m); got != saveConfirming {
		t.Fatalf("phase = %v, want saveConfirming", got)
	}
	rows := playerViewRows(t, m, 120, 30)
	if got := guidedConfirmationText(t, rows); got != want {
		t.Fatalf("confirmation = %q, want %q:\n%s", got, want, strings.Join(rows, "\n"))
	}
	if strings.Contains(guidedConfirmationText(t, rows), "…") {
		t.Fatalf("the confirmation was truncated:\n%s", strings.Join(rows, "\n"))
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if len(source.removed()) != 0 {
		t.Fatal("cancelling removed the track")
	}
}

// TestPlayerGuidedRemoveConfirmationRejectsUnbreakableWord fija que una palabra
// más ancha que la escena no se parte en silencio: la confirmación no se abre y
// Enter no encuentra una retirada armada.
func TestPlayerGuidedRemoveConfirmationRejectsUnbreakableWord(t *testing.T) {
	for _, probe := range []struct {
		width, height int
		word          string
	}{
		{60, 22, strings.Repeat("W", 100)},
		{120, 30, strings.Repeat("W", 140)},
	} {
		t.Run(fmt.Sprintf("%dx%d", probe.width, probe.height), func(t *testing.T) {
			m, source := guidedOpenRemoval(t, probe.width, probe.height, probe.word, probe.word+" playlist")
			if got := guidedSavePhase(m); got != saveIdle {
				t.Fatalf("phase = %v, want the safe refusal", got)
			}
			view := strings.Join(playerViewRows(t, m, probe.width, probe.height), "\n")
			if strings.Contains(view, "Remove "+probe.word) {
				t.Fatalf("an unsplittable confirmation was still drawn:\n%s", view)
			}
			if !strings.Contains(view, "Could not remove") {
				t.Fatalf("the safe refusal notice is missing:\n%s", view)
			}
			m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			if len(source.removed()) != 0 {
				t.Fatal("Enter removed the track without an unambiguous confirmation")
			}
		})
	}
}

// TestPlayerGuidedSplitRefusesUnfittableRemoveConfirmation fija el borde de
// altura del reparto: una confirmación que no cabe completa sobre la caja usa el
// respaldo seguro en vez de quedar recortada por el límite del desbordamiento.
func TestPlayerGuidedSplitRefusesUnfittableRemoveConfirmation(t *testing.T) {
	track := strings.Repeat("Word ", 120)
	playlist := strings.Repeat("Lista ", 120)
	m, source := guidedOpenRemoval(t, 108, 22, track, playlist)
	if got := guidedSavePhase(m); got != saveIdle {
		t.Fatalf("phase = %v, want the safe refusal", got)
	}
	view := strings.Join(playerViewRows(t, m, 108, 22), "\n")
	if strings.Contains(view, "Remove "+track) {
		t.Fatalf("a confirmation that cannot fit was still opened:\n%s", view)
	}
	if !strings.Contains(view, "Could not remove") {
		t.Fatalf("the safe refusal notice is missing:\n%s", view)
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if len(source.removed()) != 0 {
		t.Fatal("Enter removed the track without a complete confirmation")
	}
}

// TestPlayerGuidedRemoveConfirmationInvalidatedOnResize fija que un cambio de
// tamaño descarta una confirmación destructiva guiada antes de que Enter pueda
// ejecutarla: da igual que el reparto cambie de apilado a panorámico, que cruce
// el piso o que siga en la misma familia. El respaldo clásico conserva su
// diálogo, y los demás paneles no se cierran.
func TestPlayerGuidedRemoveConfirmationInvalidatedOnResize(t *testing.T) {
	const track = "Song"
	const playlist = "Lista"
	for _, probe := range []struct {
		name         string
		fromW, fromH int
		toW, toH     int
		wantPhase    savePhase
	}{
		{"stacked to split", 100, 30, 120, 30, saveIdle},
		{"stacked crosses down", 100, 30, 120, 21, saveIdle},
		{"classic crosses up", 120, 21, 100, 30, saveIdle},
		{"classic stays classic", 120, 21, 100, 21, saveConfirming},
	} {
		t.Run(probe.name, func(t *testing.T) {
			m, source := guidedOpenRemoval(t, probe.fromW, probe.fromH, track, playlist)
			if got := guidedSavePhase(m); got != saveConfirming {
				t.Fatalf("phase after x = %v, want saveConfirming", got)
			}
			m, _ = m.Update(tea.WindowSizeMsg{Width: probe.toW, Height: probe.toH})
			if got := guidedSavePhase(m); got != probe.wantPhase {
				t.Fatalf("phase after resize = %v, want %v", got, probe.wantPhase)
			}
			view := strings.Join(playerViewRows(t, m, probe.toW, probe.toH), "\n")
			if probe.wantPhase == saveIdle && strings.Contains(view, "Remove "+track) {
				t.Fatalf("the invalidated confirmation is still drawn:\n%s", view)
			}
			if probe.wantPhase == saveConfirming {
				m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
				if len(source.removed()) != 0 {
					t.Fatal("Esc removed the track")
				}
				return
			}
			m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			if len(source.removed()) != 0 {
				t.Fatal("Enter removed the track after the confirmation was invalidated")
			}
		})
	}

	t.Run("save chooser is not an invalidated removal", func(t *testing.T) {
		source := newSaveFake(libraryPlaylistsFixture())
		m, _, _ := libraryNewPlayer(t, 100, 30, preferences{Language: "en"}, guidedSplitState(""), source, nil, "")
		m, _ = m.Update(playerViewKey("a"))
		if got := guidedSavePhase(m); got != saveChoosing {
			t.Fatalf("save chooser phase = %v, want saveChoosing", got)
		}
		m, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
		if got := guidedSavePhase(m); got != saveChoosing {
			t.Fatalf("resize closed the save chooser: %v", got)
		}
		m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	})
}

// TestPlayerGuidedRemovalKeepsItsRowsWithToast fija que los avisos flotantes
// no consumen el espacio reservado para una confirmación.
func TestPlayerGuidedRemovalKeepsItsRowsWithToast(t *testing.T) {
	track := strings.Repeat("Palabra ", 14)
	playlist := strings.Repeat("Lista ", 14)
	m, source := guidedOpenRemoval(t, 60, 22, track, playlist)
	if got := guidedSavePhase(m); got != saveConfirming {
		t.Fatalf("phase = %v, want saveConfirming before the notice", got)
	}
	state := guidedSplitState(strings.Repeat("Retrying Spotify. ", 10))
	m, _ = m.Update(playerViewState{state: state, ok: true})
	if got := guidedSavePhase(m); got != saveConfirming {
		t.Fatalf("phase = %v, want the intact confirmation", got)
	}
	rows := playerViewRows(t, m, 60, 22)
	if row := playerViewFindRow(rows, "Retrying Spotify."); row != 2 {
		t.Fatalf("session notice appeared on row %d instead of in the toast", row)
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if len(source.removed()) != 0 {
		t.Fatal("closing the confirmation removed the track")
	}
}
