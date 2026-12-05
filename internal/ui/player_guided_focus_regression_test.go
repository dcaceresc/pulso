package ui

import (
	"context"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// guidedFocusSource sirve veinte listas reales con nombre y URI propias: el
// cursor puede pasar de la primera página visible de la caja sin inventar filas.
func guidedFocusSource() *libraryFake {
	return &libraryFake{
		playlists: func(context.Context, int) ([]libraryPlaylist, int, bool, error) {
			playlists := make([]libraryPlaylist, 20)
			for i := range playlists {
				playlists[i] = libraryPlaylist{
					Name:  fmt.Sprintf("Probe List %02d", i+1),
					URI:   fmt.Sprintf("spotify:playlist:probe-%02d", i+1),
					Total: 1,
				}
			}
			return playlists, len(playlists), false, nil
		},
		items: libraryTracksFixture(42),
	}
}

func guidedFocusState() playerState {
	return playerState{
		Connected: true, Status: "playing", Volume: 71, OptionsKnown: true, Shuffle: true, Repeat: "track",
		Track: playerTrack{Title: "Solar Almanac", Artist: "P. Arc", Album: "Lunar Almanac", DurationMS: 301000},
		Queue: []playerTrack{{Title: "Later Comet", Artist: "Queue Artist", DurationMS: 129000}},
	}
}

// TestPlayerGuidedFocusKeepsSelectedPlaylistVisible recorre los cuatro presets
// públicos del artboard con las dos lenguas: tras l y quince j, la lista 16 debe
// estar dibujada y Enter debe abrir exactamente su URI. En estrecho, además, el
// marcador de foco no puede recortar la ayuda completa de la tecla l.
func TestPlayerGuidedFocusKeepsSelectedPlaylistVisible(t *testing.T) {
	for _, probe := range []struct {
		name          string
		width, height int
		language      string
		hint          string
	}{
		{"wide-en", 108, 23, "en", "l library"},
		{"wide-es", 108, 23, "es", "l biblioteca"},
		{"narrow-en", 64, 22, "en", "l library"},
		{"narrow-es", 64, 22, "es", "l biblioteca"},
	} {
		t.Run(probe.name, func(t *testing.T) {
			source := guidedFocusSource()
			m, _, _ := libraryNewPlayer(t, probe.width, probe.height,
				preferences{Language: probe.language}, guidedFocusState(), source, nil, "")
			m = libraryFocusSidebar(t, m)
			for step := 0; step < 15; step++ {
				var cmd tea.Cmd
				m, cmd = m.Update(playerViewKey("j"))
				if cmd != nil {
					t.Fatalf("j %d scheduled work", step+1)
				}
			}

			view := ansi.Strip(m.View())
			if !strings.Contains(view, "Probe List 16") {
				t.Fatalf("selected playlist 16 is not rendered at %dx%d %s:\n%s",
					probe.width, probe.height, probe.language, view)
			}
			if probe.width < playerCompactWidth && !strings.Contains(view, probe.hint) {
				t.Fatalf("focused context loses %q at %dx%d %s:\n%s",
					probe.hint, probe.width, probe.height, probe.language, view)
			}

			m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			m = librarySettle(t, m, cmd)
			_, _, uris := source.requests()
			if len(uris) != 1 || uris[0] != "spotify:playlist:probe-16" {
				t.Fatalf("Enter opened %v, want exactly spotify:playlist:probe-16", uris)
			}
		})
	}
}
