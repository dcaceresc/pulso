package ui

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/dcaceresc/pulso/internal/spotify"
)

type panelCollectionFunc func(context.Context, spotify.SavedLibraryKind, string, string) (spotify.SavedLibraryPage, error)

func (f panelCollectionFunc) SavedLibrary(ctx context.Context, kind spotify.SavedLibraryKind, parent, cursor string) (spotify.SavedLibraryPage, error) {
	return f(ctx, kind, parent, cursor)
}

func TestWorkspacePanelFocusAndBounds(t *testing.T) {
	for _, size := range [][2]int{{60, 22}, {100, 24}, {140, 40}} {
		m := guidedSplitModel(t, size[0], size[1], "en", true, "")
		probes := []struct {
			key   string
			title string
			panel playerPanel
		}{
			{"1", "[1] Search", playerFocusSearch},
			{"2", "[2] Library", playerFocusCollection},
			{"3", "[3] Playlists", playerFocusSidebar},
			{"4", "[4] Content", playerFocusTable},
		}
		for _, probe := range probes {
			m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
			m.Update(playerViewKey(probe.key))
			if m.focus != probe.panel {
				t.Fatalf("%s focused %d, want %d", probe.key, m.focus, probe.panel)
			}
			rows := playerViewRows(t, m, size[0], size[1])
			playerViewExactWidth(t, rows, size[0])
			styles := guidedPlayerStyles(m.styles(), m.preferences.Theme)
			prefix := strings.TrimSuffix(styles.accent.Render("┌─ "+probe.title), "\x1b[m")
			if !strings.Contains(m.View().Content, prefix) {
				t.Fatalf("%s has no accented edge", probe.title)
			}
		}
		m.Update(playerViewKey("1"))
		m.Update(playerViewKey("5"))
		if m.focus != playerFocusSearch || m.query != "5" {
			t.Fatal("search treated a digit as a focus shortcut")
		}
	}
}

func TestWorkspaceLibrarySortAndLoad(t *testing.T) {
	m := guidedSplitModel(t, 108, 23, "es", true, "")
	labels := func() []string {
		var names []string
		for _, section := range m.collectionSections() {
			names = append(names, section.label)
		}
		return names
	}
	if want := []string{"Álbumes", "Artistas que sigo", "Canciones que me gustan", "Descubrir", "Pódcasts", "Reproducidos recientemente"}; !reflect.DeepEqual(labels(), want) {
		t.Fatalf("Spanish labels = %v, want %v", labels(), want)
	}
	m.collection.source = panelCollectionFunc(func(_ context.Context, kind spotify.SavedLibraryKind, parent, cursor string) (spotify.SavedLibraryPage, error) {
		if kind != spotify.SavedTracks || parent != "" || cursor != "" {
			t.Fatalf("unexpected request kind=%v parent=%q cursor=%q", kind, parent, cursor)
		}
		return spotify.SavedLibraryPage{Items: []spotify.Item{{Name: "Saved song", URI: "spotify:track:saved"}}}, nil
	})
	m.Update(playerViewKey("2"))
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil || m.focus != playerFocusTable {
		t.Fatal("opening a section did not start loading it in Content")
	}
	m.Update(cmd())
	if view := ansi.Strip(m.View().Content); !strings.Contains(view, "Saved song") || !strings.Contains(view, "Contenido") {
		t.Fatalf("section is missing from Content:\n%s", view)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyF2})
	if want := []string{"Albums", "Discover", "Followed artists", "Liked songs", "Podcasts", "Recently played"}; !reflect.DeepEqual(labels(), want) {
		t.Fatalf("English labels = %v, want %v", labels(), want)
	}
	if m.collectionSections()[m.collectionCursor].kind != spotify.SavedTracks {
		t.Fatal("changing language switched the selected library category")
	}
}

func TestWorkspaceLegendKeepsVersionAtRightEdge(t *testing.T) {
	for _, language := range []string{"en", "es"} {
		m := guidedSplitModel(t, 60, 22, language, true, "")
		for _, width := range []int{60, 80, 120} {
			rows := playerViewRows(t, m, width, 22)
			footer := rows[len(rows)-1]
			if !strings.HasSuffix(footer, " v"+pulsoVersion) ||
				!strings.Contains(footer, m.text("Open: <Enter>", "Abrir: <Enter>")) ||
				!strings.Contains(footer, m.text("Quit: q", "Salir: q")) {
				t.Errorf("%s at %d columns lost an essential action or the right-aligned version: %q", language, width, footer)
			}
			playerViewExactWidth(t, rows, width)
		}
	}
}

func TestDiscoverFailureUsesThemedToast(t *testing.T) {
	m := guidedSplitModel(t, 100, 24, "es", true, "")
	now := time.Now()
	m.clock = func() time.Time { return now }
	m.ticking = false
	m.discover.generation++
	before := strings.Split(ansi.Strip(m.View().Content), "\n")
	_, refresh := m.Update(discoverResultMsg{generation: m.discover.generation, err: errors.New("recommendations failed")})
	message := "No se pudieron leer las recomendaciones."
	raw := strings.Split(m.View().Content, "\n")
	if refresh == nil || playerViewFindRow(raw, message) != 2 {
		t.Fatalf("expected a timed toast at the top right: %q", raw[2])
	}
	_, toast, _ := strings.Cut(raw[2], "\x1b[39;48;2;17;23;32m ")
	if !strings.HasPrefix(toast, "\x1b[38;2;98;214;238;1m"+message) {
		t.Fatalf("toast should use theme-accent text on the normal surface: %q", raw[2])
	}
	for i := 4; i < len(before); i++ {
		if ansi.Strip(raw[i]) != before[i] {
			t.Fatalf("toast moved or covered rows outside its bounds, starting at row %d", i)
		}
	}
	now = now.Add(playerFlashFor)
	m.Update(playerTickMsg{})
	if strings.Contains(m.View().Content, message) {
		t.Fatal("discover error remained after its toast expired")
	}
}

func TestTransportFocusAndNotice(t *testing.T) {
	m := guidedSplitModel(t, 100, 24, "en", true, "")
	now := time.Now()
	m.clock = func() time.Time { return now }
	m.ticking = false
	m.state.Status, m.state.Shuffle = "paused", false

	m.Update(playerViewKey("2"))
	m.Update(playerViewKey("5"))
	if m.focus != playerFocusCollection {
		t.Fatal("5 changed the focused panel")
	}
	_, refresh := m.Update(playerViewKey("s"))
	if refresh == nil || m.focus != playerFocusPlayback {
		t.Fatal("shuffle did not focus playback or schedule the notice refresh")
	}
	rows := strings.Split(ansi.Strip(m.View().Content), "\n")
	toastRow := playerViewFindRow(rows, "│ Shuffle on. │")
	if toastRow != 2 || !strings.HasSuffix(rows[toastRow], "│ │") || !strings.HasPrefix(rows[0], "Pulso") {
		t.Fatalf("notice is not a floating box at the top right:\n%s", strings.Join(rows[:4], "\n"))
	}
	playerViewExactWidth(t, rows, m.width)
	if count := strings.Count(strings.Join(rows, "\n"), "Shuffle on."); count != 1 {
		t.Fatalf("notice appeared %d times", count)
	}
	header := playerViewFindRow(rows, "● Paused", "Shuffle: on", "Volume")
	if header < 0 || !strings.HasPrefix(rows[header], "┌─ ") {
		t.Fatalf("transport status is not in the playback border:\n%s", strings.Join(rows, "\n"))
	}
	if footer := rows[len(rows)-1]; strings.Contains(footer, "Focus") || !strings.Contains(footer, "Open: <Enter>") {
		t.Fatalf("unexpected footer: %q", footer)
	}
	now = now.Add(playerFlashFor)
	m.Update(playerTickMsg{})
	if view := ansi.Strip(m.View().Content); strings.Contains(view, "Shuffle on.") {
		t.Fatal("expired notice is still visible")
	}
}
