package ui

import (
	"context"
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/dcaceresc/pulso/internal/spotify"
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

// TestPlayerGuidedBannerNamesFocusedZone fija el mapa del foco real a la
// palabra del banner (T2, S2): la zona que el usuario mira, en los dos idiomas
// y los dos presets, sin palabra del catálogo y sin recorte en el estrecho.
// Cada paso nombra el estado que lo produce: la cola sin catálogo, la cola
// devuelta por `c`, las pistas de la lista abierta, los resultados de la
// búsqueda en la tabla, el campo de búsqueda enfocado y la biblioteca.
func TestPlayerGuidedBannerNamesFocusedZone(t *testing.T) {
	for _, size := range [][2]int{{108, 23}, {64, 22}} {
		for _, language := range []string{"es", "en"} {
			for _, step := range []struct {
				name    string
				catalog bool
				focus   func(m *playerModel)
				es, en  string
			}{
				{"queue without catalog", false, func(m *playerModel) {}, "reproductor | Cola", "player | Queue"},
				{"queue after c", true, func(m *playerModel) { m.library.closePlaylist() }, "reproductor | Cola", "player | Queue"},
				{"tracks of the open playlist", true, func(m *playerModel) {}, "reproductor | Pistas", "player | Tracks"},
				{"search results in the table", true, func(m *playerModel) {
					m.library.closePlaylist()
					m.search.active = true
				}, "reproductor | Búsqueda", "player | Search"},
				{"focused search field", true, func(m *playerModel) { m.focus = playerFocusSearch }, "reproductor | Búsqueda", "player | Search"},
				{"focused library", true, func(m *playerModel) { m.focus = playerFocusSidebar }, "reproductor | Biblioteca", "player | Library"},
			} {
				want := map[string]string{"es": step.es, "en": step.en}[language]
				t.Run(fmt.Sprintf("%dx%d/%s/%s", size[0], size[1], language, step.name), func(t *testing.T) {
					m := guidedSplitModel(t, size[0], size[1], language, step.catalog, "")
					step.focus(m)
					rows := playerViewRows(t, m, size[0], size[1])
					banner := strings.TrimRight(ansi.Strip(rows[0]), " ")
					if lipgloss.Width(ansi.Strip(rows[0])) != size[0] {
						t.Fatalf("banner measures %d cells, want %d: %q", lipgloss.Width(ansi.Strip(rows[0])), size[0], rows[0])
					}
					if !strings.HasPrefix(banner, "Pulso") {
						t.Fatalf("banner lost Pulso: %q", banner)
					}
					if !strings.HasSuffix(banner, want) {
						t.Fatalf("banner does not name the focused zone: %q, want suffix %q", banner, want)
					}
					for _, gone := range []string{"catálogo", "catalog", " · "} {
						if strings.Contains(banner, gone) {
							t.Fatalf("banner still carries %q: %q", gone, banner)
						}
					}
				})
			}
		}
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
		{"wide-en", 108, 23, "en", "[3] Playlists"},
		{"wide-es", 108, 23, "es", "[3] Listas de reproducción"},
		{"narrow-en", 64, 22, "en", "[3] Playlists"},
		{"narrow-es", 64, 22, "es", "[3] Listas de reproducción"},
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

			view := ansi.Strip(m.View().Content)
			if !strings.Contains(view, "Probe List 16") {
				t.Fatalf("selected playlist 16 is not rendered at %dx%d %s:\n%s",
					probe.width, probe.height, probe.language, view)
			}
			if probe.width < playerCompactWidth && !strings.Contains(view, probe.hint) {
				t.Fatalf("focused context loses %q at %dx%d %s:\n%s",
					probe.hint, probe.width, probe.height, probe.language, view)
			}

			m, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			m = librarySettle(t, m, cmd)
			_, offsets, uris := source.requests()
			if len(uris) != 2 || uris[0] != "spotify:playlist:probe-16" || uris[1] != uris[0] || offsets[0] != 0 || offsets[1] != spotify.PlaylistPageSize {
				t.Fatalf("Enter requested %v at %v, want both pages of spotify:playlist:probe-16", uris, offsets)
			}
		})
	}
}
