package ui

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	coverFramePrefix = "\x1b_pulso-sixel;"
	coverFrameEnd    = "\x1b\\"
)

type coverOutput struct{ output io.Writer }

type terminalCoverOutput struct {
	coverOutput
	io.ReadWriteCloser
	fd uintptr
}

func (w terminalCoverOutput) Fd() uintptr                 { return w.fd }
func (w terminalCoverOutput) Write(p []byte) (int, error) { return w.coverOutput.Write(p) }

// CoverOutput conserva el descriptor para que Bubble Tea detecte el terminal
// y entrega las imágenes después de que el renderizador escriba las celdas.
func CoverOutput(output io.Writer) io.Writer {
	writer := coverOutput{output}
	if file, ok := output.(interface {
		io.ReadWriteCloser
		Fd() uintptr
	}); ok {
		return terminalCoverOutput{coverOutput: writer, ReadWriteCloser: file, fd: file.Fd()}
	}
	return writer
}

func (w coverOutput) Write(p []byte) (int, error) {
	if !bytes.Contains(p, []byte(coverFramePrefix)) {
		return w.output.Write(p)
	}

	before, rest, found := strings.Cut(string(p), coverFramePrefix)
	var frame strings.Builder
	frame.WriteString(before)
	var image string
	for found {
		marker, after, complete := strings.Cut(rest, coverFrameEnd)
		if !complete {
			break
		}
		if sequence := coverOverlay(marker); sequence != "" {
			image = sequence
		}
		before, rest, found = strings.Cut(after, coverFramePrefix)
		frame.WriteString(before)
	}
	// Si el terminal agrupa las actualizaciones, la imagen forma parte del mismo cuadro.
	const endSync = "\x1b[?2026l"
	rendered := frame.String()
	if image != "" {
		body, sync := strings.CutSuffix(rendered, endSync)
		rendered = body + image
		if sync {
			rendered += endSync
		}
	}
	n, err := io.WriteString(w.output, rendered)
	if err == nil && n != len(rendered) {
		err = io.ErrShortWrite
	}
	if err != nil {
		return 0, err
	}
	return len(p), nil
}

func coverOverlay(marker string) string {
	row, rest, ok := strings.Cut(marker, ";")
	if !ok {
		return ""
	}
	column, data, ok := strings.Cut(rest, ";")
	if !ok {
		return ""
	}
	r, rowErr := strconv.Atoi(row)
	c, columnErr := strconv.Atoi(column)
	if rowErr != nil || columnErr != nil || r < 1 || c < 1 || !strings.HasPrefix(data, "0;0;8q") {
		return ""
	}
	return fmt.Sprintf("\x1b7\x1b[%d;%dH\x1bP%s%s\x1b8", r, c, data, coverFrameEnd)
}
