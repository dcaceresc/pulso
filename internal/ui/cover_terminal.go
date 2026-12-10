package ui

import (
	"os"
	"slices"
	"strconv"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
)

const coverKittyQueryID = 31

func coverTerminalOutput() bool {
	return term.IsTerminal(os.Stdout.Fd())
}

func (s *coverGraphics) start() tea.Cmd {
	if s.probing {
		// DA1 llega después de la respuesta Kitty y anuncia el respaldo Sixel.
		query := ansi.KittyGraphics([]byte("AAAA"), "i="+strconv.Itoa(coverKittyQueryID), "s=1", "v=1", "a=q", "t=d", "f=24")
		return tea.Raw(query + ansi.RequestPrimaryDeviceAttributes)
	}
	if s.renderer == coverSixel {
		return requestCoverCell()
	}
	return nil
}

func requestCoverCell() tea.Cmd {
	return tea.Raw(ansi.WindowOp(16) + ansi.WindowOp(14))
}

// report recibe las respuestas por la misma entrada que procesa el teclado.
func (s *coverGraphics) report(msg tea.Msg, columns, rows int) (tea.Cmd, bool) {
	switch reply := msg.(type) {
	case uv.KittyGraphicsEvent:
		if s.probing && reply.Options.ID == coverKittyQueryID && string(reply.Payload) == "OK" {
			s.probing = false
			s.renderer = coverKitty
		}
	case uv.PrimaryDeviceAttributesEvent:
		if s.probing {
			s.probing = false
			if len(reply) > 1 && slices.Contains(reply[1:], 4) {
				s.renderer = coverSixel
				s.windowCell = coverWindowCell
				s.resize(columns, rows)
				return requestCoverCell(), true
			}
		}
	case uv.CellSizeEvent:
		if s.renderer == coverSixel && reply.Width > 0 && reply.Height > 0 {
			s.cell = coverCell{width: reply.Width, height: reply.Height}
		}
	case uv.PixelSizeEvent:
		if s.renderer == coverSixel && !s.active() && columns > 0 && rows > 0 {
			width, height := reply.Width/columns, reply.Height/rows
			if width > 0 && height > 0 {
				s.cell = coverCell{width: width, height: height}
			}
		}
	default:
		return nil, false
	}
	return nil, true
}
