package ui

import (
	"bytes"
	"fmt"
	"image"
	"os"
	"strings"

	"github.com/mattn/go-sixel"
)

const (
	// coverOverrideEnv fuerza el modo de la carátula: `kitty`, `sixel` o `blocks`.
	coverOverrideEnv = "PULSO_COVER"
	// coverGraphicColumn es la columna (desde uno) donde empieza la ranura: el
	// borde de la caja, dos espacios de margen y la primera celda de la imagen.
	coverGraphicColumn = 4
	// coverGraphicRowOffset son las filas (desde uno) que hay del borde superior de
	// la caja clásica a la primera fila de la imagen: borde y conversión a base
	// uno. Las escenas guiadas anclan por su propia fila de carátula.
	coverGraphicRowOffset = playerArtFirstRow + 2
)

// coverRenderer es el modo con el que la caja dibuja la carátula.
type coverRenderer uint8

const (
	// coverBlocks es el medio bloque: cada celda pinta dos píxeles de la imagen
	// reducida. Es el respaldo cuando no hay protocolo gráfico disponible.
	coverBlocks coverRenderer = iota
	// coverSixel deja la ranura en blanco y escribe la imagen con el protocolo
	// gráfico del terminal.
	coverSixel
	coverKitty
)

// coverCell es el tamaño de una celda del terminal en píxeles: la imagen se
// escala a la ranura en píxeles —columnas por ancho de celda, filas por alto de
// celda— y no al número de celdas, que es lo que hace que una carátula se vea
// nítida en lugar de pixelada.
type coverCell struct{ width, height int }

// coverGraphicPlan es la imagen que este cuadro lleva y el lugar exacto del
// terminal donde hay que dibujarla.
type coverGraphicPlan struct {
	coverGraphicArt
	row    int
	column int
}

// coverGraphics es el estado de la carátula gráfica: el modo decidido una vez,
// la medida vigente de la celda y la codificación cacheada, sin asumir su entrega.
type coverGraphics struct {
	renderer   coverRenderer
	probing    bool
	cell       coverCell
	windowCell func(columns, rows int) coverCell
	// encodedKey identifica los bytes codificados, no una imagen ya entregada.
	encodedKey string
	encoded    []byte
	// failed es la clave cuya codificación falló: esa imagen, y solo esa, no se
	// vuelve a intentar.
	failed string
	// damage describe la imagen, su posición y las filas completas que cubre
	// esta vista. No afirma que el terminal haya recibido ningún cuadro.
	damage string
}

func newCoverGraphics() coverGraphics {
	return coverGraphicsFor(os.Getenv(coverOverrideEnv), coverTerminalOutput)
}

func coverGraphicsFor(override string, terminal func() bool) coverGraphics {
	switch strings.ToLower(strings.TrimSpace(override)) {
	case "kitty":
		return coverGraphics{renderer: coverKitty}
	case "sixel":
		return coverGraphics{renderer: coverSixel, windowCell: coverWindowCell}
	case "blocks":
		return coverGraphics{}
	}
	return coverGraphics{probing: terminal()}
}

// resize reemplaza la medida de la celda solo con una medición válida. Un
// fallo conserva la última celda y Sixel activo: la celda en píxeles depende
// de la fuente del terminal, no del tamaño de la ventana, así que descartarla
// degradaría la carátula a medios bloques sin motivo.
func (s *coverGraphics) resize(columns, rows int) {
	if s.windowCell == nil {
		return
	}
	if columns <= 0 || rows <= 0 {
		return
	}
	measured := s.windowCell(columns, rows)
	if measured.width <= 0 || measured.height <= 0 {
		return
	}
	s.cell = measured
}

// active distingue el modo gráfico del medio bloque.
func (s *coverGraphics) active() bool {
	return s.renderer == coverKitty || (s.renderer == coverSixel && s.cell.width > 0 && s.cell.height > 0)
}

// forget libera la codificación cuando la ranura deja de dibujarse.
func (s *coverGraphics) forget() {
	s.encodedKey = ""
	s.encoded = nil
}

// coverGraphicArt es la imagen que la caja coloca en su ranura, con la clave que
// identifica lo que muestra.
type coverGraphicArt struct {
	key   string
	image image.Image
	slot  artSlot
}

// coverGraphicArt devuelve la carátula gráfica de la pista en reproducción: la
// imagen decodificada para Kitty o escalada en píxeles para Sixel.
func (m *playerModel) coverGraphicArt() (coverGraphicArt, bool) {
	if !m.graphics.active() || m.quit || m.help || m.settings.open || m.playerBoxCondition() != playerBoxLive {
		return coverGraphicArt{}, false
	}
	slot := playerSceneArtSlot(m.width, m.height)
	if !slot.ok() {
		return coverGraphicArt{}, false
	}
	uri := playerText(m.state.Track.URI)
	link, source := m.covers.sourceImage(uri)
	if source == nil {
		return coverGraphicArt{}, false
	}
	width, height := slot.columns, slot.rows
	if m.graphics.renderer == coverSixel {
		width *= m.graphics.cell.width
		height *= m.graphics.cell.height
		source = m.covers.scaledImage(link, source, width, height)
	}
	key := fmt.Sprintf("%s|%s|%dx%d|%dx%d", uri, link, m.width, m.height, width, height)
	if m.graphics.failed == key {
		return coverGraphicArt{}, false
	}
	return coverGraphicArt{key: key, image: source, slot: slot}, true
}

// coverGraphicPlan es la imagen que este cuadro debe llevar y dónde: la ranura
// que la banda resuelta pide, anclada a la primera fila de carátula que la
// escena dibuja. La columna la aporta cada escena: el borde izquierdo del
// catálogo y del reproductor clásico, la sangría del panel local centrado y el
// margen de la escena local sin marco.
func (m *playerModel) coverGraphicPlan(artTop, column int) (coverGraphicPlan, bool) {
	art, ok := m.coverGraphicArt()
	if !ok || artTop < 0 {
		return coverGraphicPlan{}, false
	}
	return coverGraphicPlan{
		coverGraphicArt: art,
		row:             artTop + 1,
		column:          column,
	}, true
}

// coverGraphicFrame adjunta la imagen a la última línea para que el renderizador
// diferencial la compare como parte del cuadro.
func (m *playerModel) coverGraphicFrame(rows []string, artTop, column int) string {
	lastRow := len(rows)
	last := rows[lastRow-1]
	plan, ok := m.coverGraphicPlan(artTop, column)
	if !ok {
		m.graphics.forget()
		return last
	}
	data, ok := m.coverGraphicData(plan.coverGraphicArt)
	if !ok {
		return last
	}
	first := plan.row - 1
	end := first + plan.slot.rows
	if first < 0 || end > len(rows) {
		return last
	}
	m.graphics.damage = fmt.Sprintf("%s|%d;%d|%s", plan.key, plan.row, plan.column,
		strings.Join(rows[first:end], "\n"))
	return fmt.Sprintf("%s%d;%d;%s%s", coverFramePrefix, plan.row, plan.column, data, coverFrameEnd) + last
}

// Se cachea la codificación, nunca una entrega que View no puede confirmar.
func (m *playerModel) coverGraphicData(art coverGraphicArt) ([]byte, bool) {
	if m.graphics.failed == art.key {
		return nil, false
	}
	if m.graphics.encodedKey == art.key {
		return m.graphics.encoded, true
	}
	var data []byte
	var err error
	if m.graphics.renderer == coverKitty {
		data, err = coverKittyEncode(art.image, art.slot)
	} else {
		data, err = coverSixelEncode(art.image)
		if err == nil {
			data = data[2 : len(data)-2]
		}
	}
	if err != nil {
		m.graphics.failed = art.key
		return nil, false
	}
	m.graphics.encodedKey, m.graphics.encoded = art.key, data
	return data, true
}

// coverSixelEncode codifica la imagen ya escalada al tamaño de la ranura. El
// codificador cuantiza a su paleta y no cambia el tamaño, así que los píxeles que
// llegan son los que se ven.
func coverSixelEncode(img image.Image) ([]byte, error) {
	var buffer bytes.Buffer
	if err := sixel.NewEncoder(&buffer).Encode(img); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}
