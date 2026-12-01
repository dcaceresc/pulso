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
	for _, size := range []struct{ w, h, cols, rows, total, start int }{
		{120, 34, 12, 6, 10, 1}, {80, 24, 7, 4, 7, 0},
		{100, 25, 7, 4, 7, 0}, {180, 50, 12, 6, 10, 1},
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

func TestCompactPlayerAdjacentFramesAndContext(t *testing.T) {
	m := e6DeclaredWorkspace(t)
	rows := playerViewRows(t, m, 120, 34)
	top := 34 - 10
	if !compactPlayerTop(rows[top]) || !strings.HasPrefix(rows[top-1], "└") || strings.Count(rows[top-1], "┘") != 3 {
		t.Fatalf("upper frames must touch player:\n%s", strings.Join(rows, "\n"))
	}
	if !strings.Contains(strings.Join(rows[:top], "\n"), "CONTEXTO") {
		t.Fatal("queue context removed")
	}
	if rows[2] != strings.Repeat("─", 120) {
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

func TestCompactWholeFrameFocus(t *testing.T) {
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
	m := e6DeclaredWorkspace(t).(*playerModel)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 34})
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
		styles := m.styles()
		expectedBottom := ""
		activeEdges := 0
		for _, zone := range []struct {
			offset, width int
			active        bool
		}{
			{0, 25, m.focus == playerFocusSidebar},
			{26, 63, m.focus == playerFocusTable},
			{90, 30, step.queue},
		} {
			style := styles.muted
			if zone.active {
				style = styles.accent
				activeEdges += 2
			}
			if expectedBottom != "" {
				expectedBottom += " "
			}
			expectedBottom += style.Render("└") + style.Render(strings.Repeat("─", zone.width-2)) + style.Render("┘")
			plain := []rune(ansi.Strip(rows[3]))
			label := string(plain[zone.offset+1 : zone.offset+zone.width-1])
			if !strings.Contains(rows[3], style.Render("┌")+style.Render(label)+style.Render("┐")) {
				t.Fatalf("heading/top run not using whole-frame focus: %q", rows[3])
			}
		}
		bottom := 0
		for i := 4; i < 24; i++ {
			if strings.HasPrefix(ansi.Strip(rows[i]), "└") {
				bottom = i
				break
			}
		}
		if rows[bottom] != expectedBottom {
			t.Fatalf("whole bottom frame focus mismatch: %q", rows[bottom])
		}
		if strings.Count(rows[4], styles.accent.Render("│")) != activeEdges ||
			strings.Count(rows[4], styles.muted.Render("│")) != 6-activeEdges {
			t.Fatalf("vertical frame focus mismatch: %q", rows[4])
		}
		top := 34 - 10
		for _, row := range rows[top+1 : 33] {
			if strings.Count(row, styles.muted.Render("│")) != 2 {
				t.Fatalf("player vertical edges not muted: %q", row)
			}
		}
		if rows[33] != styles.muted.Render("└")+styles.muted.Render(strings.Repeat("─", 118))+styles.muted.Render("┘") {
			t.Fatal("player bottom is not muted")
		}
		header := rows[top]
		run := strings.Repeat("─", 118-lipgloss.Width("─ "+m.playerBoxState(114)+" "))
		if !strings.HasPrefix(header, styles.muted.Render("┌")+styles.muted.Render("─ ")) ||
			!strings.HasSuffix(header, styles.muted.Render(run)+styles.muted.Render("┐")) {
			t.Fatalf("player status frame is not neutral: %q", header)
		}
	}
}
