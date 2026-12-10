package ui

import (
	"bytes"
	"image"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"
)

const (
	coverKittyStart   = "\x1b_G"
	coverKittyFrame   = "kitty;"
	coverKittyClear   = "clear-kitty"
	coverKittyMaxSide = 256
)

var coverKittyImageID = os.Getpid()

func coverKittyEncode(source image.Image, slot artSlot) ([]byte, error) {
	width, height := source.Bounds().Dx(), source.Bounds().Dy()
	if longest := max(width, height); longest > coverKittyMaxSide {
		width = max(1, width*coverKittyMaxSide/longest)
		height = max(1, height*coverKittyMaxSide/longest)
		source = coverScale(source, width, height)
	}
	var frame bytes.Buffer
	frame.WriteString(coverKittyFrame)
	err := kitty.EncodeGraphics(&frame, source, &kitty.Options{
		Action:          kitty.TransmitAndPut,
		Transmission:    kitty.Direct,
		Format:          kitty.PNG,
		ID:              coverKittyImageID,
		Columns:         slot.columns,
		Rows:            slot.rows,
		Quiet:           2,
		DoNotMoveCursor: true,
		Chunk:           true,
		ChunkFormatter: func(chunk string) string {
			// Los separadores viajan como datos dentro de una sola APC de Pulso.
			chunk = strings.TrimPrefix(chunk, coverKittyStart)
			return strings.TrimSuffix(chunk, coverFrameEnd) + "|"
		},
	})
	return frame.Bytes(), err
}

func deleteKittyCover() string {
	return ansi.KittyGraphics(nil, "a=d", "d=I", "q=2", "i="+strconv.Itoa(coverKittyImageID))
}
