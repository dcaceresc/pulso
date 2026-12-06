package ui

import (
	"bytes"
	"fmt"
	"image"
	"os"
	"strings"

	"github.com/mattn/go-sixel"
)

// La carátula gráfica: cuando el terminal habla el protocolo Sixel, la caja deja
// su ranura en blanco y cada cuadro lleva la imagen encima, en
// lugar de reducirla a medios bloques. El medio bloque sigue siendo el respaldo
// de todo lo que no sea Sixel y de cualquier emisión que falle.
//
// La imagen viaja en una secuencia APC de ancho cero, junto con su anclaje.
// El escritor de Pulso la convierte en Sixel al final del repintado.
// La detección es una heurística y el usuario puede imponer el modo con
// PULSO_COVER: un terminal que no conteste a la consulta no pierde la carátula,
// solo la reduce a bloques.

const (
	// coverOverrideEnv fuerza el modo de la carátula: `sixel` o `blocks`.
	coverOverrideEnv = "PULSO_COVER"
	// coverSixelColumn es la columna (desde uno) donde empieza la ranura: el
	// borde de la caja, dos espacios de margen y la primera celda de la imagen.
	coverSixelColumn = 4
	// coverSixelRowOffset son las filas (desde uno) que hay del borde superior de
	// la caja clásica a la primera fila de la imagen: borde y conversión a base
	// uno. Las escenas guiadas anclan por su propia fila de carátula.
	coverSixelRowOffset = playerArtFirstRow + 2
)

// coverRenderer es el modo con el que la caja dibuja la carátula.
type coverRenderer uint8

const (
	// coverBlocks es el medio bloque: cada celda pinta dos píxeles de la imagen
	// reducida. Es el respaldo y el modo de todo terminal sin Sixel.
	coverBlocks coverRenderer = iota
	// coverSixel deja la ranura en blanco y escribe la imagen con el protocolo
	// gráfico del terminal.
	coverSixel
)

// coverCell es el tamaño de una celda del terminal en píxeles: la imagen se
// escala a la ranura en píxeles —columnas por ancho de celda, filas por alto de
// celda— y no al número de celdas, que es lo que hace que una carátula se vea
// nítida en lugar de pixelada.
type coverCell struct{ width, height int }

// coverSixelPlan es la imagen que este cuadro lleva y el lugar exacto del
// terminal donde hay que dibujarla.
type coverSixelPlan struct {
	key    string
	image  image.Image
	row    int
	column int
}

// coverGraphics es el estado de la carátula gráfica: el modo decidido una vez,
// la medida vigente de la celda y la codificación cacheada, sin asumir su entrega.
type coverGraphics struct {
	renderer   coverRenderer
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

// coverRendererFor decide el modo una sola vez al arrancar. Un PULSO_COVER
// explícito manda sobre cualquier detección; sin él, Sixel exige que la salida
// sea un terminal —una imagen escrita en una tubería no la ve nadie— y que el
// terminal declare el protocolo al preguntárselo.
func coverRendererFor(override string, terminal, supported func() bool) coverRenderer {
	switch strings.ToLower(strings.TrimSpace(override)) {
	case "sixel":
		return coverSixel
	case "blocks":
		return coverBlocks
	}
	if !terminal() || !supported() {
		return coverBlocks
	}
	return coverSixel
}

// coverTerminalOutput dice si la salida del programa es un terminal. La consulta
// al terminal abre /dev/tty, así que primero se comprueba esto: sin un terminal
// al que escribir la respuesta no sirve de nada y una prueba no la dispara.
func coverTerminalOutput() bool {
	info, err := os.Stdout.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// coverSixelSupported pregunta al terminal si dibuja Sixel (DA1).
func coverSixelSupported() bool { return sixel.IsSupported() }

// coverCellSize solo acepta dimensiones medidas y positivas.
func coverCellSize(measure func() (int, int, error)) coverCell {
	width, height, err := measure()
	if err != nil || width <= 0 || height <= 0 {
		return coverCell{}
	}
	return coverCell{width: width, height: height}
}

// newCoverSixel construye el estado de arranque: decide el modo y, solo cuando
// hay Sixel, mide la celda del terminal.
func newCoverSixel() coverGraphics {
	renderer := coverRendererFor(os.Getenv(coverOverrideEnv), coverTerminalOutput, coverSixelSupported)
	sixelState := coverGraphics{renderer: renderer}
	if renderer == coverSixel {
		sixelState.cell = coverCellSize(sixel.CellSize)
		sixelState.windowCell = coverWindowCell
	}
	return sixelState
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
	return s.renderer == coverSixel && s.cell.width > 0 && s.cell.height > 0
}

// forget libera la codificación cuando la ranura deja de dibujarse.
func (s *coverGraphics) forget() {
	s.encodedKey = ""
	s.encoded = nil
}

// coverSixelArt es la imagen que la caja coloca en su ranura, con la clave que
// identifica lo que muestra.
type coverSixelArt struct {
	key   string
	image image.Image
}

// coverSixelArt devuelve la carátula gráfica de la pista en reproducción: la
// imagen decodificada escalada al tamaño en píxeles de la ranura que la banda
// resuelta pide. La ranura vacía, una caja que no afirma nada de la sesión y una
// imagen ausente o ya fallida no tienen carátula gráfica.
func (m *playerModel) coverSixelArt() (coverSixelArt, bool) {
	if !m.sixel.active() || m.quit || m.help || m.playerBoxCondition() != playerBoxLive {
		return coverSixelArt{}, false
	}
	slot := playerSceneArtSlot(m.width, m.height)
	if !slot.ok() {
		return coverSixelArt{}, false
	}
	uri := playerText(m.state.Track.URI)
	link, img, ok := m.covers.artwork(uri, slot, m.sixel.cell)
	if !ok {
		return coverSixelArt{}, false
	}
	// La clave reúne todo lo que cambia lo que se ve: la pista, la imagen, el
	// tamaño de la ventana y el tamaño en píxeles de la ranura. Cambiar
	// cualquiera obliga a escribir la imagen otra vez.
	key := fmt.Sprintf("%s|%s|%dx%d|%dx%d", uri, link, m.width, m.height,
		slot.columns*m.sixel.cell.width, slot.rows*m.sixel.cell.height)
	if m.sixel.failed == key {
		return coverSixelArt{}, false
	}
	return coverSixelArt{key: key, image: img}, true
}

// coverSixelPlan es la imagen que este cuadro debe llevar y dónde: la ranura
// que la banda resuelta pide, anclada a la primera fila de carátula que la
// escena dibuja. La columna la aporta cada escena: el borde izquierdo del
// catálogo y del reproductor clásico, la sangría del panel local centrado y el
// margen de la escena local sin marco.
func (m *playerModel) coverSixelPlan(artTop, column int) (coverSixelPlan, bool) {
	art, ok := m.coverSixelArt()
	if !ok || artTop < 0 {
		return coverSixelPlan{}, false
	}
	return coverSixelPlan{
		key:    art.key,
		image:  art.image,
		row:    artTop + 1,
		column: column,
	}, true
}

// coverSixelFrame adjunta la imagen a la última línea para que el renderizador
// diferencial la compare como parte del cuadro.
func (m *playerModel) coverSixelFrame(rows []string, artTop, column int) string {
	lastRow := len(rows)
	last := rows[lastRow-1]
	plan, ok := m.coverSixelPlan(artTop, column)
	if !ok {
		m.sixel.forget()
		return last
	}
	data, ok := m.coverSixelData(coverSixelArt{key: plan.key, image: plan.image})
	if !ok {
		return last
	}
	first := plan.row - 1
	end := first + playerSceneArtSlot(m.width, m.height).rows
	if first < 0 || end > len(rows) {
		return last
	}
	m.sixel.damage = fmt.Sprintf("%s|%d;%d|%s", plan.key, plan.row, plan.column,
		strings.Join(rows[first:end], "\n"))
	return fmt.Sprintf("%s%d;%d;%s%s", coverFramePrefix, plan.row, plan.column, data[2:len(data)-2], coverFrameEnd) + last
}

// Se cachea la codificación, nunca una entrega que View no puede confirmar.
func (m *playerModel) coverSixelData(art coverSixelArt) ([]byte, bool) {
	if m.sixel.failed == art.key {
		return nil, false
	}
	if m.sixel.encodedKey == art.key {
		return m.sixel.encoded, true
	}
	data, err := coverSixelEncode(art.image)
	if err != nil {
		m.sixel.failed = art.key
		return nil, false
	}
	m.sixel.encodedKey, m.sixel.encoded = art.key, data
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
