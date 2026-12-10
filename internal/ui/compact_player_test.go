package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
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
			rows := strings.Split(ansi.Strip(m.View().Content), "\n")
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
			art, ok := m.coverGraphicArt()
			if !ok || art.image.Bounds().Dx() != size.cols*10 || art.image.Bounds().Dy() != size.rows*20 {
				t.Fatalf("wrong pixel slot: %+v", art)
			}
		})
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
	rows := playerViewRows(t, m, 60, 20)
	if playerViewFindRow(rows, "Device Kitchen") < 0 {
		t.Fatal("the player lost the device label")
	}
	for _, row := range rows {
		if !compactPlayerTop(row) {
			continue
		}
		for _, want := range []string{"Playing", "Shuffle: off", "Repeat: off", "Volume: 37%"} {
			if !strings.Contains(row, want) {
				t.Errorf("player header lost %q: %q", want, row)
			}
		}
		return
	}
	t.Fatal("missing player header")
}
