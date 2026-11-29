package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// e6DecodeRows restaura solo las celdas vacías finales omitidas por Markdown.
// No recorta filas demasiado anchas ni agrega o elimina filas.
func e6DecodeRows(recorded []string, width, height int) ([]string, error) {
	if len(recorded) != height {
		return nil, fmt.Errorf("recorded height %d, want %d", len(recorded), height)
	}
	decoded := make([]string, height)
	for i, row := range recorded {
		cells := lipgloss.Width(row)
		if cells > width {
			return nil, fmt.Errorf("recorded row %d width %d exceeds %d", i, cells, width)
		}
		decoded[i] = row + strings.Repeat(" ", width-cells)
	}
	return decoded, nil
}

// La vista real nunca se rellena ni se recorta: ancho y alto se comprueban
// independientemente antes de comparar sus bytes con el registro decodificado.
func e6CompareRows(recorded, actual []string, width, height int) error {
	if len(actual) != height {
		return fmt.Errorf("actual height %d, want %d", len(actual), height)
	}
	for i, row := range actual {
		if cells := lipgloss.Width(row); cells != width {
			return fmt.Errorf("actual row %d width %d, want %d", i, cells, width)
		}
	}
	decoded, err := e6DecodeRows(recorded, width, height)
	if err != nil {
		return err
	}
	if strings.Join(decoded, "\n") != strings.Join(actual, "\n") {
		return fmt.Errorf("decoded capture differs from actual view")
	}
	return nil
}

func TestE6SnapshotEncoding(t *testing.T) {
	actual := []string{"│ A │ ", "      ", "└───┘ "}
	for _, recorded := range [][]string{
		actual, {"│ A │", "", "└───┘"}, {"│ A │ ", "   ", "└───┘"},
	} {
		if err := e6CompareRows(recorded, actual, 6, 3); err != nil {
			t.Errorf("padding-only encoding changed the rendering: %v", err)
		}
	}
	for _, mutation := range []struct {
		name string
		recorded, actual []string
	}{
		{"visible glyph", []string{"│   │", "", "└───┘"}, actual},
		{"alignment", []string{"│A  │", "", "└───┘"}, actual},
		{"missing row", []string{"│ A │", "└───┘"}, actual},
		{"overwide record", []string{"│ A │  ", "", "└───┘"}, actual},
		{"short actual", actual, []string{"│ A │", "      ", "└───┘ "}},
		{"overwide actual", actual, []string{"│ A │  ", "      ", "└───┘ "}},
		{"missing actual row", actual, actual[:2]},
	} {
		t.Run(mutation.name, func(t *testing.T) {
			if err := e6CompareRows(mutation.recorded, mutation.actual, 6, 3); err == nil {
				t.Fatal("meaningful snapshot damage went undetected")
			}
		})
	}
}

// e6Captures lee los bloques cercados de `## Capturas de E6` en su orden: antes
// 120, antes 80, después 120, después 80 y la de carátula.
func e6Captures(t *testing.T) [][]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "odd", "tasks", "tui-reformulation.md"))
	if err != nil {
		t.Fatalf("no se pudo leer el registro de E6: %v", err)
	}
	lines := strings.Split(string(data), "\n")
	var blocks [][]string
	for i := 0; i < len(lines); i++ {
		if !strings.HasPrefix(lines[i], "## Capturas de E6") {
			continue
		}
		for i++; i < len(lines) && !strings.HasPrefix(lines[i], "## "); i++ {
			if strings.TrimSpace(lines[i]) != "```" {
				continue
			}
			var block []string
			for i++; i < len(lines) && strings.TrimSpace(lines[i]) != "```"; i++ {
				block = append(block, lines[i])
			}
			blocks = append(blocks, block)
		}
		break
	}
	if len(blocks) != 5 {
		t.Fatalf("el registro de E6 guarda %d capturas; se esperaban cinco", len(blocks))
	}
	// Solo el después usa la codificación canónica; el antes histórico conserva
	// sus filas literales y sus comprobaciones de ancho originales.
	for _, capture := range []struct{ index, width, height int }{
		{2, 120, 34}, {3, 80, 24}, {4, 120, 34},
	} {
		decoded, err := e6DecodeRows(blocks[capture.index], capture.width, capture.height)
		if err != nil {
			t.Fatalf("capture %d: %v", capture.index, err)
		}
		blocks[capture.index] = decoded
	}
	return blocks
}

// e6DeclaredWorkspace construye el espacio entregado con el estado que el
// registro declara: conectado, en reproducción, aleatorio activado, repetición
// de lista y volumen 85.
func e6DeclaredWorkspace(t *testing.T) tea.Model {
	t.Helper()
	source := &libraryFake{playlists: libraryPlaylistsFixture(), items: libraryTracksFixture(42)}
	m, _, _ := libraryNewPlayer(t, 120, 40, preferences{Language: "es"}, playerState{
		Connected: true, Status: "playing", Volume: 85, PositionMS: 0, OptionsKnown: true,
		Shuffle: true, Repeat: "context", PlaylistContext: "Rock Chileno",
		Track: playerTrack{Title: "Estrechez de Corazón", Artist: "Los Prisioneros", Album: "La Cultura de la Basura", DurationMS: 381000},
		Queue: []playerTrack{{Title: "Huelga de Dolores", Artist: "Los Miserables", DurationMS: 258000}},
	}, source, nil, "")
	next, cmd := libraryOpenFirst(t, m)
	return librarySettle(t, next, cmd)
}

// TestE6CapturesMatchTheRecord fija la verificación visual: cada captura mide el
// ancho de su banda, las dos actuales del después coinciden con la vista y las
// dos históricas del antes se conservan, y la quinta es la carátula
// dibujada y no el bloque de iniciales.
func TestE6CapturesMatchTheRecord(t *testing.T) {
	blocks := e6Captures(t)
	for i, block := range blocks {
		width := 120
		if i == 1 || i == 3 {
			width = 80
		}
		for row, line := range block {
			if got := lipgloss.Width(line); got != width {
				t.Errorf("captura %d fila %d mide %d celdas, se esperaban %d: %q", i, row, got, width, line)
			}
		}
	}
	// La línea base a 80×24 dibuja sus propias filas: se fija la altura observada
	// para que una captura recortada o inflada no pase inadvertida.
	wantHeights := []int{34, 17, 34, 24, 34}
	for i, want := range wantHeights {
		if got := len(blocks[i]); got != want {
			t.Fatalf("la captura %d tiene %d filas; se esperaban %d", i, got, want)
		}
	}

	m := e6DeclaredWorkspace(t)
	for i, size := range []struct{ width, height int }{{120, 34}, {80, 24}} {
		actual := playerViewRows(t, m, size.width, size.height)
		if err := e6CompareRows(blocks[2+i], actual, size.width, size.height); err != nil {
			t.Errorf("capture %dx%d: %v\n--- record\n%s\n--- view\n%s", size.width, size.height, err,
				strings.Join(blocks[2+i], "\n"), strings.Join(actual, "\n"))
		}
	}
}

// TestE6CoverCaptureDrawsTheCover fija que la quinta captura muestra la imagen y
// no las iniciales: siete filas de catorce medios bloques con color de 24 bits.
func TestE6CoverCaptureDrawsTheCover(t *testing.T) {
	block := e6Captures(t)[4]
	m := coverSlotPlayer(t, coverFixtureURL, coverSlotSolid(t))
	actual := playerViewRows(t, m, 120, 34)
	if err := e6CompareRows(block, actual, 120, 34); err != nil {
		t.Fatalf("delivered cover capture: %v\n%s", err, strings.Join(actual, "\n"))
	}
	initials := "┌" + strings.Repeat("─", playerArtWide.columns-2) + "┐"
	rows := 0
	for _, line := range block {
		blocks := strings.Count(line, "▀")
		if blocks == 0 {
			continue
		}
		rows++
		if blocks != playerArtWide.columns {
			t.Fatalf("la fila %d de la carátula dibuja %d medios bloques; se esperaban %d: %q", rows, blocks, playerArtWide.columns, line)
		}
		if strings.Contains(line, "EC") || strings.Contains(line, initials) {
			t.Fatalf("la captura con carátula muestra las iniciales: %q", line)
		}
	}
	if rows != playerArtWide.rows {
		t.Fatalf("la captura con carátula dibuja %d filas; se esperaban %d", rows, playerArtWide.rows)
	}
}
