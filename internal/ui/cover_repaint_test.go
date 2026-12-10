package ui

import (
	"bytes"
	"fmt"
	"image/color"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestCoverBlocksPreservesUpdates(t *testing.T) {
	m := coverSixelPlayer(t, 120, 40)
	m.graphics.renderer = coverBlocks
	initial := m.View().Content
	model, cmd := m.Update(struct{}{})
	if cmd != nil || model.View().Content != initial {
		t.Fatal("an unrelated message changed the block view or scheduled a command")
	}
	state := coverTrackState(coverFixtureURI)
	state.Track.Album = "Updated block album"
	state.PositionMS = 62000
	m = coverState(t, m, state)
	if view := m.View().Content; !strings.Contains(view, state.Track.Album) || !strings.Contains(view, "1:02") || !strings.Contains(view, coverUpperHalf) || coverSixelImages(view) != 0 {
		t.Fatal("block mode lost its text, time or half-block cover after a state update")
	}
	for _, msg := range []tea.Msg{
		textKey(string('?')),
		tea.KeyPressMsg{Code: tea.KeyEsc},
		tea.WindowSizeMsg{Width: 80, Height: 24},
	} {
		model, cmd = m.Update(msg)
		m = coverSettle(t, model.(*playerModel), cmd)
	}
	if view := m.View().Content; !strings.Contains(view, coverUpperHalf) || coverSixelImages(view) != 0 {
		t.Fatal("block cover did not survive help and resize")
	}
}

func TestCoverSixelSurvivesDiscardedViews(t *testing.T) {
	m := coverSixelPlayer(t, 120, 40)
	for i := 0; i < 3; i++ {
		view := m.View().Content
		if coverSixelImages(view) != 1 {
			t.Fatalf("view %d lost the graphical image before rendering", i)
		}
		if strings.Contains(view, coverUpperHalf) {
			t.Fatalf("view %d paints blocks underneath the graphical image", i)
		}
	}
}

type coverRenderBuffer struct {
	sync.Mutex
	buffer  bytes.Buffer
	changed chan struct{}
}

func (b *coverRenderBuffer) Write(p []byte) (int, error) {
	b.Lock()
	n, err := b.buffer.Write(p)
	b.Unlock()
	select {
	case b.changed <- struct{}{}:
	default:
	}
	return n, err
}
func (b *coverRenderBuffer) snapshot() string {
	b.Lock()
	defer b.Unlock()
	return b.buffer.String()
}
func (b *coverRenderBuffer) wait(t *testing.T, condition func(string) bool) {
	t.Helper()
	deadline := time.NewTimer(3 * time.Second)
	defer deadline.Stop()
	for {
		if condition(b.snapshot()) {
			return
		}
		select {
		case <-b.changed:
		case <-deadline.C:
			t.Fatal("renderer did not repaint the current image after the changed cover row")
		}
	}
}

type coverRenderChange struct {
	state   playerState
	discard bool
}
type coverRenderTick time.Time

type coverRenderModel struct{ player *playerModel }

func (m *coverRenderModel) Init() tea.Cmd  { return nil }
func (m *coverRenderModel) View() tea.View { return m.player.View() }
func (m *coverRenderModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if tick, ok := msg.(coverRenderTick); ok {
		m.player.clock = func() time.Time { return time.Time(tick) }
		msg = playerTickMsg{}
	}
	if change, ok := msg.(coverRenderChange); ok {
		m.player.pending = true
		_, cmd := m.player.Update(playerViewState{state: change.state, ok: true})
		if change.discard {
			m.player.View()
			m.player.View()
		}
		return m, cmd
	}
	_, cmd := m.player.Update(msg)
	return m, cmd
}

func coverRenderPayload(t *testing.T, view string) string {
	t.Helper()
	start := strings.Index(view, "0;0;8q")
	if start < 0 {
		t.Fatal("missing Sixel payload")
	}
	end := strings.Index(view[start:], "\x1b\\")
	if end < 0 {
		t.Fatal("unterminated Sixel payload")
	}
	return "\x1bP" + view[start:start+end+2]
}

// La prueba observa bytes volcados por tea.Program, no solo el resultado de View.
func TestCoverSixelRealRendererRepairsChangedRows(t *testing.T) {
	m := coverSixelPlayer(t, 120, 40)
	anchor := time.Unix(1234, 0)
	m.clock = func() time.Time { return anchor }
	const alternateURI = "spotify:track:alternate"
	const alternateURL = "https://i.scdn.co/alternate-cover.png"
	alternate := coverBytesMsg{url: alternateURL, data: coverImagePNG(t, 40, 40, color.RGBA{R: 255, A: 255})}
	m.covers.urls[alternateURI] = alternateURL
	m.covers.land(alternate)
	payloadA := coverRenderPayload(t, m.View().Content)
	fixtureB := coverSixelPlayer(t, 120, 40)
	fixtureB.covers.urls[coverFixtureURI] = alternateURL
	fixtureB.covers.land(alternate)
	payloadB := coverRenderPayload(t, fixtureB.View().Content)
	if payloadA == payloadB {
		t.Fatal("the two cover fixtures must encode different images")
	}
	output := &coverRenderBuffer{changed: make(chan struct{}, 1)}
	program := tea.NewProgram(&coverRenderModel{player: m}, tea.WithInput(nil), tea.WithOutput(CoverOutput(output)), tea.WithWindowSize(120, 40), tea.WithoutSignalHandler())
	done := make(chan error, 1)
	go func() { _, err := program.Run(); done <- err }()
	stopped := false
	defer func() {
		if stopped {
			return
		}
		program.Quit()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("program: %v", err)
			}
		case <-time.After(3 * time.Second):
			program.Kill()
			t.Error("program did not stop")
		}
	}()
	output.wait(t, func(s string) bool { return strings.Contains(s, payloadA) })
	send := func(state playerState, payload string) {
		t.Helper()
		start := len(output.snapshot())
		program.Send(coverRenderChange{state: state, discard: true})
		output.wait(t, func(s string) bool {
			s = s[start:]
			row := strings.LastIndex(s, state.Track.Album)
			return row >= 0 && strings.Contains(s[row:], payload)
		})
	}
	state := coverTrackState(coverFixtureURI)
	state.Track.Album = "Album updated 1"
	send(state, payloadA)
	state.Track.URI, state.Track.Album = alternateURI, "Album updated 2"
	send(state, payloadB)
	state.Track.URI, state.Track.Album = coverFixtureURI, "Album updated 3"
	send(state, payloadA)
	start := len(output.snapshot())
	// La única escena (S5, S6) comparte las filas cubiertas con el progreso de
	// la franja: un avance de tiempo cambia el daño y el renderizador debe
	// limpiar y reparar la franja entera. La carátula no se corrompe: vuelve
	// intacta, en la misma esquina, y los bloques no la tapan.
	state.PositionMS, state.Speed, state.AnchorAt = 62000, 1, anchor
	program.Send(coverRenderChange{state: state, discard: true})
	output.wait(t, func(s string) bool {
		frame := s[start:]
		return strings.Contains(frame, "1:02") && strings.Contains(frame, "\x1b[2J") && strings.Contains(frame, payloadA)
	})
	timeFrame := output.snapshot()[start:]
	if !strings.Contains(timeFrame, "\x1b[2J") {
		t.Fatal("a time-only update did not clear the covered strip rows")
	}
	if !strings.Contains(timeFrame, state.Track.Album) || !strings.Contains(timeFrame, state.Track.Title) {
		t.Fatal("a time-only update did not repaint the strip rows beside the cover")
	}
	if !strings.Contains(timeFrame, payloadA+"\x1b8") {
		t.Fatal("the repaired image is not intact at its anchor")
	}
	if strings.Contains(timeFrame, coverUpperHalf) {
		t.Fatal("the repaired frame drew block art over the image")
	}
	start = len(output.snapshot())
	program.Send(coverRenderTick(anchor.Add(time.Second)))
	output.wait(t, func(s string) bool { return strings.Contains(ansi.Strip(s[start:]), "3") })
	tickFrame := output.snapshot()[start:]
	// El tic interpola sin mensaje de estado: el daño ya refleja el tiempo
	// nuevo antes de la comparación, así que el renderizador solo reescribe la
	// fila del progreso y la carátula no vuelve a emitirse.
	if strings.Contains(tickFrame, "\x1b[2J") || strings.Contains(tickFrame, state.Track.Album) ||
		strings.Contains(tickFrame, state.Track.Title) || strings.Contains(tickFrame, payloadA) {
		t.Fatal("playhead tick cleared the screen or repainted artwork rows")
	}
	if strings.Contains(tickFrame, coverUpperHalf) {
		t.Fatal("the tick frame drew block art over the image")
	}
	start = len(output.snapshot())
	for i := 0; i < 20; i++ {
		state.Track.URI, state.Track.Album = alternateURI, "Burst B"
		program.Send(coverRenderChange{state: state, discard: true})
		state.Track.URI, state.Track.Album = coverFixtureURI, fmt.Sprintf("Burst final A %02d", i)
		program.Send(coverRenderChange{state: state, discard: true})
	}
	output.wait(t, func(s string) bool {
		s = s[start:]
		row := strings.LastIndex(s, state.Track.Album)
		return row >= 0 && strings.Contains(s[row:], payloadA)
	})
	start = len(output.snapshot())
	program.Send(textKey(string('?')))
	output.wait(t, func(s string) bool { return strings.Contains(s[start:], "Pulso · Help") })
	for _, msg := range []tea.Msg{
		tea.KeyPressMsg{Code: tea.KeyEsc},
		tea.WindowSizeMsg{Width: 80, Height: 24},
		tea.WindowSizeMsg{Width: 120, Height: 40},
	} {
		start = len(output.snapshot())
		program.Send(msg)
		output.wait(t, func(s string) bool { return coverSixelImages(s[start:]) > 0 })
	}
	start = len(output.snapshot())
	program.Send(tea.WindowSizeMsg{Width: 60, Height: 16})
	output.wait(t, func(s string) bool { return strings.Contains(s[start:], state.Track.Album) })
	if coverSixelImages(output.snapshot()[start:]) != 0 {
		t.Fatal("a window without an art slot emitted a graphic")
	}
	start = len(output.snapshot())
	program.Send(tea.WindowSizeMsg{Width: 120, Height: 40})
	// La vuelta desde 60 columnas provoca también el redimensionado del
	// renderizador: se espera el marco completo, no solo su imagen intermedia.
	output.wait(t, func(s string) bool {
		s = s[start:]
		return strings.Contains(s, state.Track.Album) && strings.Contains(s, payloadA+"\x1b8")
	})
	start = len(output.snapshot())
	program.Send(coverRenderChange{state: playerState{}})
	output.wait(t, func(s string) bool { return strings.Contains(s[start:], "Disconnected") })
	if coverSixelImages(output.snapshot()[start:]) != 0 {
		t.Fatalf("an unavailable slot emitted a graphic: %q", output.snapshot()[start:])
	}
	state.Track.Album = "Restored A"
	send(state, payloadA)
	if strings.Contains(output.snapshot(), coverUpperHalf) {
		t.Fatal("renderer overwrote graphical rows with block art")
	}
	program.Send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	select {
	case err := <-done:
		stopped = true
		if err != nil {
			t.Fatalf("program exit: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Ctrl+C did not stop the program")
	}
}
