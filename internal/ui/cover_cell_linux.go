package ui

import (
	"os"

	"golang.org/x/sys/unix"
)

// La consulta al núcleo no consume bytes de entrada del terminal.
func coverWindowCell(columns, rows int) coverCell {
	size, err := unix.IoctlGetWinsize(int(os.Stdout.Fd()), unix.TIOCGWINSZ)
	if err != nil || columns <= 0 || rows <= 0 || int(size.Col) != columns || int(size.Row) != rows {
		return coverCell{}
	}
	// Redondear hacia abajo no permite que la imagen exceda su ranura.
	return coverCell{width: int(size.Xpixel) / columns, height: int(size.Ypixel) / rows}
}
