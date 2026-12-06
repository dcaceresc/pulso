package ui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func TestPlayerRefinementArtwork(t *testing.T) {
	// El respaldo clásico solo alcanza la banda compacta por debajo del piso
	// guiado; la caja grande de las bandas amplia y media ya no se dibuja.
	for _, size := range []struct{ w, h, cols, rows, total int }{
		{120, 21, 7, 4, 7}, {100, 21, 7, 4, 7},
		{80, 20, 7, 4, 7}, {180, 21, 7, 4, 7},
	} {
		t.Run(fmt.Sprintf("%dx%d", size.w, size.h), func(t *testing.T) {
			m := coverSixelPlayer(t, size.w, size.h)
			rows := strings.Split(ansi.Strip(m.View()), "\n")
			top := size.h - size.total
			if len(rows) != size.h || !compactPlayerTop(rows[top]) {
				t.Fatalf("player height changed: %q", rows)
			}
			art, ok := m.coverSixelArt()
			if !ok || art.image.Bounds().Dx() != size.cols*10 || art.image.Bounds().Dy() != size.rows*20 {
				t.Fatalf("art raster = %v, want %dx%d", art.image.Bounds(), size.cols*10, size.rows*20)
			}
			if !strings.Contains(rows[size.h-2], "0:00 / 6:21 (-6:21)") || !strings.HasSuffix(rows[size.h-2], "─│") {
				t.Fatalf("progress must occupy the final interior row: %q", rows[size.h-2])
			}
			for _, row := range rows[top+1+size.rows : size.h-2] {
				if row != "│"+strings.Repeat(" ", size.w-2)+"│" {
					t.Fatalf("artwork must have a blank breathing gap before progress: %q", row)
				}
			}
			for _, row := range rows {
				if lipgloss.Width(row) != size.w {
					t.Fatalf("row width changed: %q", row)
				}
			}
		})
	}
}

// La última secuencia anterior debe restablecer el color: una negrita anidada
// dentro de un gris heredado no basta para recuperar el primer plano normal.
func playerRefinementPrimary(t *testing.T, row, value string) {
	t.Helper()
	styled := lipgloss.NewStyle().Bold(true).Render(value)
	index := strings.Index(row, styled)
	if index < 0 {
		t.Fatalf("primary value %q must have normal foreground and bold SGR: %q", value, row)
	}
	codes := regexp.MustCompile(`\x1b\[[0-9;]*m`).FindAllString(row[:index], -1)
	if len(codes) == 0 || codes[len(codes)-1] != "\x1b[0m" {
		t.Fatalf("primary value %q inherits a non-default SGR: %q", value, row[:index])
	}
}

func TestPlayerRefinementContrast(t *testing.T) {
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
	for _, language := range []string{"en", "es"} {
		for _, status := range []string{"playing", "paused"} {
			t.Run(language+"/"+status, func(t *testing.T) {
				m := e6DeclaredWorkspace(t).(*playerModel)
				m.width, m.height = 120, 21
				m.preferences.Language = language
				m.state.Status = status
				rows := strings.Split(m.View(), "\n")
				top := len(rows) - 7
				header := rows[top]
				word := m.text("Paused", "En pausa")
				if status == "playing" {
					word = m.text("Playing", "Reproduciendo")
				}
				for _, value := range []string{word} {
					playerRefinementPrimary(t, header, value)
				}
				// El volumen ya no es un valor primario: se destaca solo mientras dura
				// su cambio, así que en reposo queda atenuado.
				volume := fmt.Sprintf(m.text("Volume %d%%", "Volumen %d%%"), 85)
				if !strings.Contains(header, m.styles().muted.Render(volume)) {
					t.Fatalf("el volumen en reposo debe quedar atenuado: %q", header)
				}
				if !strings.HasPrefix(header, m.styles().muted.Render("┌")) || !strings.HasSuffix(header, m.styles().muted.Render("┐")) {
					t.Fatal("frame must remain muted")
				}
				timeRow := rows[len(rows)-2]
				playerRefinementPrimary(t, timeRow, "0:00 / 6:21 (-6:21)")
				if !strings.Contains(timeRow, m.styles().muted.Render("╸"+strings.Repeat("─", 94))) {
					t.Error("progress bar must remain muted")
				}
			})
		}
	}
}

func TestPlayerRefinementPreservesTransport(t *testing.T) {
	for _, zone := range []string{"table", "queue", "library"} {
		m, out := playerViewRetiredZone(t, zone)
		focus := m.(*playerModel).focus
		m.View()
		m.Update(tea.KeyMsg{Type: tea.KeySpace})
		select {
		case got := <-out:
			if got.Name != "play" || got.SessionID != 4 {
				t.Fatalf("transport from %s = %+v", zone, got)
			}
		default:
			t.Fatalf("transport lost from %s", zone)
		}
		if m.(*playerModel).focus != focus {
			t.Fatal("transport must not focus the player")
		}
	}
}
