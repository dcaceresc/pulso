package ui

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"io"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"
)

func TestCoverProtocolSelection(t *testing.T) {
	for _, tt := range []struct {
		name     string
		terminal bool
		override string
		replies  []tea.Msg
		want     coverRenderer
	}{
		{"Kitty takes precedence over Sixel", true, "", []tea.Msg{
			uv.KittyGraphicsEvent{Options: kitty.Options{ID: coverKittyQueryID}, Payload: []byte("OK")},
			uv.PrimaryDeviceAttributesEvent{62, 4},
		}, coverKitty},
		{"Sixel when Kitty does not answer", true, "", []tea.Msg{uv.PrimaryDeviceAttributesEvent{62, 4}}, coverSixel},
		{"Sixel when Kitty rejects the query", true, "", []tea.Msg{
			uv.KittyGraphicsEvent{Options: kitty.Options{ID: coverKittyQueryID}, Payload: []byte("EINVAL")},
			uv.PrimaryDeviceAttributesEvent{62, 4},
		}, coverSixel},
		{"blocks when neither protocol answers", true, "", nil, coverBlocks},
		{"blocks when DA1 lacks the Sixel attribute", true, "", []tea.Msg{uv.PrimaryDeviceAttributesEvent{62, 22}}, coverBlocks},
		{"blocks when stdout is redirected", false, "", []tea.Msg{uv.PrimaryDeviceAttributesEvent{62, 4}}, coverBlocks},
		{"force Kitty", false, " KITTY ", nil, coverKitty},
		{"force Sixel", false, "sixel", nil, coverSixel},
		{"force blocks", true, "blocks", []tea.Msg{uv.PrimaryDeviceAttributesEvent{62, 4}}, coverBlocks},
		{"unknown override uses detection", true, "unknown", []tea.Msg{uv.PrimaryDeviceAttributesEvent{62, 4}}, coverSixel},
	} {
		t.Run(tt.name, func(t *testing.T) {
			graphics := coverGraphicsFor(tt.override, func() bool { return tt.terminal })
			for _, reply := range tt.replies {
				graphics.report(reply, 120, 40)
			}
			if graphics.renderer != tt.want {
				t.Fatalf("renderer = %v, want %v", graphics.renderer, tt.want)
			}
		})
	}
}

func TestCoverSixelMeasuresFromTerminalReports(t *testing.T) {
	graphics := coverGraphicsFor("", func() bool { return true })
	cmd, _ := graphics.report(uv.PrimaryDeviceAttributesEvent{62, 4}, 0, 0)
	if cmd == nil || cmd() != (tea.RawMsg{Msg: ansi.WindowOp(16) + ansi.WindowOp(14)}) {
		t.Fatal("Sixel fallback did not request cell and window dimensions")
	}
	graphics.report(uv.CellSizeEvent{Width: 0, Height: 20}, 120, 40)
	if graphics.active() {
		t.Fatal("Sixel activated with incomplete dimensions")
	}
	graphics.report(uv.PixelSizeEvent{Width: 1200, Height: 800}, 120, 40)
	if !graphics.active() || graphics.cell != (coverCell{width: 10, height: 20}) {
		t.Fatalf("cell after window size = %+v", graphics.cell)
	}
	graphics.report(uv.CellSizeEvent{Width: 11, Height: 21}, 120, 40)
	graphics.report(uv.PixelSizeEvent{Width: 1200, Height: 800}, 120, 40)
	if graphics.cell != (coverCell{width: 11, height: 21}) {
		t.Fatalf("cell after direct measurement = %+v", graphics.cell)
	}
}

func TestCoverKittyRealRenderer(t *testing.T) {
	m := coverSixelPlayer(t, 120, 40)
	m.graphics = coverGraphicsFor("", func() bool { return true })
	link := m.covers.urls[coverFixtureURI]
	picture := m.covers.images[link]
	// Una imagen poco compresible obliga a cruzar varios bloques Kitty y supera
	// el búfer de datos del analizador ANSI.
	raster := image.NewNRGBA(image.Rect(0, 0, 256, 192))
	random := rand.New(rand.NewPCG(1, 2))
	for i := range raster.Pix {
		raster.Pix[i] = byte(random.Uint32())
	}
	picture.src = raster
	m.covers.images[link] = picture

	input, responses := io.Pipe()
	defer input.Close()
	defer responses.Close()
	output := &coverRenderBuffer{changed: make(chan struct{}, 1)}
	program := tea.NewProgram(&kittyCoverRenderModel{m}, tea.WithInput(input), tea.WithOutput(CoverOutput(output)), tea.WithWindowSize(120, 40), tea.WithoutSignalHandler())
	done := make(chan error, 1)
	go func() { _, err := program.Run(); done <- err }()
	t.Cleanup(program.Kill)
	output.wait(t, func(s string) bool {
		return strings.Contains(s, "a=q") && strings.Contains(s, ansi.RequestPrimaryDeviceAttributes)
	})
	if _, err := fmt.Fprintf(responses, "\x1b_Gi=%d;OK\x1b\\\x1b[?62;4c", coverKittyQueryID); err != nil {
		t.Fatal(err)
	}

	upload := "\x1b_Gf=100"
	end := coverFrameEnd + "\x1b8"
	output.wait(t, func(s string) bool {
		_, payload, found := strings.Cut(s, upload)
		return found && strings.Contains(payload, end)
	})
	frame := output.snapshot()
	_, payload, _ := strings.Cut(frame, upload)
	payload, _, _ = strings.Cut(payload, end)
	chunks := strings.Split(payload, coverFrameEnd+coverKittyStart)
	if len(chunks) < 2 || !strings.Contains(chunks[0], ",c=7,r=4,") ||
		!strings.Contains(chunks[0], ",C=1") || strings.Contains(frame, coverFramePrefix) {
		t.Fatal("the rendered upload did not preserve the Kitty placement and chunks")
	}
	var encoded strings.Builder
	for i, chunk := range chunks {
		options, data, ok := strings.Cut(chunk, ";")
		more := "m=1"
		if i == len(chunks)-1 {
			more = "m=0"
		}
		if !ok || !strings.Contains(options, more) || len(data) > kitty.MaxChunkSize {
			t.Fatalf("invalid Kitty chunk %d", i)
		}
		encoded.WriteString(data)
	}
	decoded, err := png.Decode(base64.NewDecoder(base64.StdEncoding, strings.NewReader(encoded.String())))
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := decoded.(*image.NRGBA); !ok || got.Bounds() != raster.Bounds() || !bytes.Equal(got.Pix, raster.Pix) {
		t.Fatal("the rendered Kitty upload changed the source PNG")
	}

	for _, overlay := range []struct{ key, label string }{
		{"?", "Pulso · Help"},
		{settingsKey, "Preferences"},
	} {
		start := len(output.snapshot())
		program.Send(textKey(overlay.key))
		output.wait(t, func(s string) bool {
			return strings.Contains(s[start:], overlay.label) && strings.Contains(s[start:], deleteKittyCover())
		})
		start = len(output.snapshot())
		program.Send(tea.KeyPressMsg{Code: tea.KeyEsc})
		output.wait(t, func(s string) bool {
			_, payload, found := strings.Cut(s[start:], upload)
			return found && strings.Contains(payload, end)
		})
	}
	start := len(output.snapshot())
	program.Quit()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("program did not stop")
	}
	shutdown := output.snapshot()[start:]
	if !strings.Contains(shutdown, deleteKittyCover()+ansi.ResetModeAltScreenSaveCursor) {
		t.Fatal("the Kitty image was not deleted before leaving the alternate screen")
	}
}

type kittyCoverRenderModel struct{ *playerModel }

func (m *kittyCoverRenderModel) Init() tea.Cmd { return m.graphics.start() }

func (m *kittyCoverRenderModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	_, cmd := m.playerModel.Update(msg)
	return m, cmd
}
