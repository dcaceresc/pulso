package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Los tres documentos de usuario describen la misma interfaz que el código. Las
// pruebas de este archivo fallan en cuanto uno de ellos se separa de los otros
// dos, del mapa de bandas o del modelo de teclas, que es como se colaron las
// frases que prometían más de lo que la aplicación hace.

const (
	docsSpanish = "INSTRUCTIONS.md"
	docsEnglish = "INSTRUCTIONS.en.md"
	docsPlan    = "docs/UI-PLAN.md"
)

// docsBandProbe nombra cada fila de la matriz con un tamaño que la dibuja y el
// nombre con que la llaman los documentos de cada lengua. Las filas guiadas
// llevan su composición (0 ninguna, 1 apilada, 2 panorámica); las clásicas
// conservan la banda que resuelve su tamaño.
type docsBandProbe struct {
	guided         int
	band           int
	width, height  int
	nameES, nameEN string
}

var docsBands = []docsBandProbe{
	{2, -1, 108, 23, "Guiado panorámico", "Guided panoramic"},
	{1, -1, 64, 22, "Guiado estrecho", "Guided narrow"},
	{0, playerBandCompact, 80, 20, "Compacto", "Compact"},
	{0, playerBandMinimum, 40, 12, "Mínimo", "Minimum"},
	{0, playerBandInsufficient, 39, 11, "Insuficiente", "Insufficient"},
}

func docsText(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", name))
	if err != nil {
		t.Fatalf("reading %s: %v", name, err)
	}
	return string(data)
}

// Los ejemplos actuales usan la misma decodificación que las capturas de E6;
// la tabla Markdown mantiene su parser separado porque no representa celdas TUI.
func TestDocsCurrentExamplesMatchView(t *testing.T) {
	// Se analiza la cerca completa para no tomar el cierre de un bloque
	// etiquetado como apertura de uno de los ejemplos clásicos.
	fences := regexp.MustCompile("(?ms)^```([^\\n]*)\\n(.*?)\\n^```$").FindAllStringSubmatch(docsText(t, docsPlan), -1)
	var blocks []string
	for _, fence := range fences {
		if fence[1] == "" {
			blocks = append(blocks, fence[2])
		}
	}
	sizes := [][2]int{{120, 34}, {80, 24}, {40, 12}}
	if len(blocks) != len(sizes) {
		t.Fatalf("current examples %d, want %d", len(blocks), len(sizes))
	}
	m := e6DeclaredWorkspace(t)
	for i, size := range sizes {
		recorded := strings.Split(blocks[i], "\n")
		actual := playerViewRows(t, m, size[0], size[1])
		if err := e6CompareRows(recorded, actual, size[0], size[1]); err != nil {
			t.Errorf("%s example %dx%d: %v", docsPlan, size[0], size[1], err)
		}
	}
}

// Las capturas guiadas tienen su propio bloque; no se alteran los ejemplos
// clásicos ni se relajan sus comprobaciones de ancho y alto. Desde S5 la escena
// es única y con catálogo, así que las capturas comparan solo los dos tamaños
// de esa escena.
func TestDocsGuidedPlayerCapturesMatchView(t *testing.T) {
	_, section, ok := strings.Cut(docsText(t, docsPlan), "<!-- guided-player-captures -->")
	section, _, closed := strings.Cut(section, "<!-- /guided-player-captures -->")
	if !ok || !closed {
		t.Fatal("no guided player capture section")
	}
	blocks := regexp.MustCompile("(?s)```text\\n(.*?)\\n```").FindAllStringSubmatch(section, -1)
	probes := []struct {
		w, h int
	}{{108, 23}, {64, 22}}
	if len(blocks) != len(probes) {
		t.Fatalf("guided captures %d, want %d", len(blocks), len(probes))
	}
	for i, probe := range probes {
		m := guidedSplitModel(t, probe.w, probe.h, "es", true, "")
		actual := playerViewRows(t, m, probe.w, probe.h)
		if err := e6CompareRows(strings.Split(blocks[i][1], "\n"), actual, probe.w, probe.h); err != nil {
			t.Errorf("%s example %dx%d: %v", docsPlan, probe.w, probe.h, err)
		}
	}
}

// docsTableRows devuelve las filas de la primera tabla Markdown que empieza por
// la cabecera que contiene marker, sin la cabecera ni la regla de separación.
func docsTableRows(t *testing.T, name, marker string) [][]string {
	t.Helper()
	lines := strings.Split(docsText(t, name), "\n")
	for i, line := range lines {
		if !strings.HasPrefix(line, "|") || !strings.Contains(line, marker) {
			continue
		}
		var rows [][]string
		for j := i + 2; j < len(lines) && strings.HasPrefix(lines[j], "|"); j++ {
			rows = append(rows, docsCells(lines[j]))
		}
		return rows
	}
	t.Fatalf("%s: no table starts with the header %q", name, marker)
	return nil
}

func docsCells(line string) []string {
	line = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(line), "|"), "|")
	cells := strings.Split(line, "|")
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
	}
	return cells
}

// docsNumbers devuelve los enteros de una celda en su orden, que es la
// firma numérica con la que se comparan las matrices entre lenguas.
func docsNumbers(text string) []int {
	numbers := []int{}
	for _, match := range regexp.MustCompile(`[0-9]+`).FindAllString(text, -1) {
		if value, err := strconv.Atoi(match); err == nil {
			numbers = append(numbers, value)
		}
	}
	return numbers
}

// docsCover reduce la celda de la carátula a sí, no o ninguno, para que las dos
// lenguas se comparen sin traducir la tabla. El tamaño entre paréntesis se retira
// aquí porque lo compara docsCoverSize.
func docsCover(cell string) string {
	if i := strings.Index(cell, " ("); i >= 0 {
		cell = cell[:i]
	}
	switch cell {
	case "sí", "yes":
		return "yes"
	case "no":
		return "no"
	case "—":
		return "none"
	}
	return cell
}

// docsCoverSize devuelve las columnas y filas que la celda de la carátula
// declara entre paréntesis, o nada cuando la banda no tiene ranura.
func docsCoverSize(cell string) []int {
	open := strings.Index(cell, " (")
	close := strings.Index(cell, ")")
	if open < 0 || close < open {
		return nil
	}
	return docsNumbers(cell[open:close])
}

// docsSlotSize es el tamaño que la celda de la carátula debe declarar para la
// ranura que la banda resuelve.
func docsSlotSize(slot artSlot) []int {
	if !slot.ok() {
		return nil
	}
	return []int{slot.columns, slot.rows}
}

// docsCondition construye la condición que la matriz debe declarar para la
// banda index, con los umbrales del código y la lengua del documento.
func docsCondition(lang string, index int) string {
	width, height := "ancho", "alto"
	and, or := "y", "o"
	if lang == "en" {
		width, height = "width", "height"
		and, or = "and", "or"
	}
	switch index {
	case 0:
		return fmt.Sprintf("%s ≥ %d %s %s ≥ %d", width, playerSplitWideWidth, and, height, setupNarrowMinHeight)
	case 1:
		return fmt.Sprintf("%s ≥ %d %s %s ≤ %d %s %s ≥ %d",
			width, setupNarrowMinWidth, and, width, playerSplitWideWidth-1, and, height, setupNarrowMinHeight)
	case 2:
		return fmt.Sprintf("%s ≥ %d %s %s ≥ %d %s %s ≤ %d",
			width, playerCompactWidth, and, height, playerCompactHeight, and, height, setupNarrowMinHeight-1)
	case 3:
		if lang == "es" {
			return fmt.Sprintf("%s ≥ %d %s %s ≥ %d fuera de las filas anteriores",
				width, playerMinWidth, and, height, playerMinHeight)
		}
		return fmt.Sprintf("%s ≥ %d %s %s ≥ %d outside the rows above",
			width, playerMinWidth, and, height, playerMinHeight)
	}
	return fmt.Sprintf("%s < %d %s %s < %d", width, playerMinWidth, or, height, playerMinHeight)
}

func docsCoverWord(lang string, slot bool) string {
	if lang == "es" {
		if slot {
			return "sí"
		}
		return "no"
	}
	if slot {
		return "yes"
	}
	return "no"
}

// docsMatrix declara cómo se lee la matriz de cada documento: la cabecera que la
// identifica, la lengua con la que la escribe y las columnas de condición,
// reproductor, carátula y nombre de banda (-1 cuando no la lleva).
type docsMatrix struct {
	name, lang    string
	header        string
	condition     int
	player, cover int
	band          int
}

var docsMatrices = []docsMatrix{
	{docsSpanish, "es", "| Tamaño |", 0, 2, 3, -1},
	{docsEnglish, "en", "| Size |", 0, 2, 3, -1},
	{docsPlan, "en", "| Band |", 1, 3, 4, 0},
}

// TestDocsDeclareTheSameMatrixAndControls fija que los tres documentos declaren
// las mismas cinco bandas y la misma tabla de dieciséis controles: la matriz de
// tamaños se compara por su firma numérica y la de controles por sus teclas, así
// que una fila añadida, quitada o reordenada en uno solo de ellos falla.
func TestDocsDeclareTheSameMatrixAndControls(t *testing.T) {
	type docsRow struct {
		condition, player []int
		cover             string
		size              []int
	}
	var reference []docsRow
	for _, doc := range docsMatrices {
		rows := docsTableRows(t, doc.name, doc.header)
		if len(rows) != len(docsBands) {
			t.Fatalf("%s: %d matrix rows, want %d", doc.name, len(rows), len(docsBands))
		}
		var got []docsRow
		for i, row := range rows {
			if len(row) <= doc.cover {
				t.Fatalf("%s: matrix row %d has %d cells, want at least %d", doc.name, i+1, len(row), doc.cover+1)
			}
			got = append(got, docsRow{
				condition: docsNumbers(row[doc.condition]),
				player:    docsNumbers(row[doc.player]),
				cover:     docsCover(row[doc.cover]),
				size:      docsCoverSize(row[doc.cover]),
			})
		}
		if reference == nil {
			reference = got
			continue
		}
		if !reflect.DeepEqual(reference, got) {
			t.Errorf("%s declares a different size matrix:\n got %+v\nwant %+v", doc.name, got, reference)
		}
	}

	controls := []struct{ name, header string }{
		{docsSpanish, "| Ámbito |"},
		{docsEnglish, "| Scope |"},
		{docsPlan, "| Scope |"},
	}
	var keys []string
	for _, doc := range controls {
		rows := docsTableRows(t, doc.name, doc.header)
		if len(rows) != 17 {
			t.Fatalf("%s: %d control rows, want 17", doc.name, len(rows))
		}
		got := make([]string, len(rows))
		for i, row := range rows {
			if len(row) < 2 {
				t.Fatalf("%s: control row %d has %d cells, want at least 2", doc.name, i+1, len(row))
			}
			got[i] = row[1]
		}
		if keys == nil {
			keys = got
			continue
		}
		if !reflect.DeepEqual(keys, got) {
			t.Errorf("%s declares different controls:\n got %v\nwant %v", doc.name, got, keys)
		}
	}
}

// TestDocsMatrixMatchesTheLayout fija que cada fila de la matriz sea la que
// playerBand, playerBoxBand y playerArtSlot resuelven, y que la escalera de
// bandas baje a la forma siguiente cuando el alto no alcanza.
func TestDocsMatrixMatchesTheLayout(t *testing.T) {
	for _, doc := range docsMatrices {
		rows := docsTableRows(t, doc.name, doc.header)
		if len(rows) != len(docsBands) {
			t.Fatalf("%s: %d matrix rows, want %d", doc.name, len(rows), len(docsBands))
		}
		for i, probe := range docsBands {
			row := rows[i]
			switch probe.guided {
			case 1:
				if !playerGuidedNarrow(probe.width, probe.height) {
					t.Fatalf("%s: row %d describes a stacked scene that %dx%d does not resolve to",
						doc.name, i+1, probe.width, probe.height)
				}
			case 2:
				if !playerGuidedWide(probe.width, probe.height) {
					t.Fatalf("%s: row %d describes a panoramic scene that %dx%d does not resolve to",
						doc.name, i+1, probe.width, probe.height)
				}
			default:
				if playerGuidedEligible(probe.width, probe.height) {
					t.Fatalf("%s: row %d describes a fallback that %dx%d resolves to the guided scene",
						doc.name, i+1, probe.width, probe.height)
				}
				if got := playerBand(probe.width, probe.height); got != probe.band {
					t.Fatalf("%s: row %d describes a band that %dx%d does not resolve to (got %d)",
						doc.name, i+1, probe.width, probe.height, got)
				}
			}
			if doc.band >= 0 {
				want := probe.nameEN
				if doc.lang == "es" {
					want = probe.nameES
				}
				if row[doc.band] != want {
					t.Errorf("%s: row %d names the band %q, want %q", doc.name, i+1, row[doc.band], want)
				}
			}
			if want := docsCondition(doc.lang, i); row[doc.condition] != want {
				t.Errorf("%s: row %d declares %q, want %q", doc.name, i+1, row[doc.condition], want)
			}
			if probe.band == playerBandInsufficient {
				if row[doc.player] != "—" || row[doc.cover] != "—" {
					t.Errorf("%s: row %d promises a player box or a cover the size message does not have", doc.name, i+1)
				}
				continue
			}
			wantRows := playerBoxBand(probe.width)
			if probe.guided != 0 {
				wantRows = guidedPlaybackRows
			}
			if got := docsNumbers(row[doc.player]); len(got) == 0 || got[0] != wantRows {
				t.Errorf("%s: row %d declares %q player rows, want %d", doc.name, i+1, row[doc.player], wantRows)
			}
			slot := playerSceneArtSlot(probe.width, probe.height)
			if want := docsCover(docsCoverWord(doc.lang, slot.ok())); docsCover(row[doc.cover]) != want {
				t.Errorf("%s: row %d declares cover %q, want %q", doc.name, i+1, row[doc.cover], want)
			}
			if got, want := docsCoverSize(row[doc.cover]), docsSlotSize(slot); !reflect.DeepEqual(got, want) {
				t.Errorf("%s: row %d declares the cover size %v, want %v", doc.name, i+1, got, want)
			}
		}
		// El piso compartido con Configuración y el corte de columnas del
		// reproductor: el mismo tamaño no puede caer en dos escenas.
		for _, probe := range []struct {
			width, height  int
			stacked, split bool
		}{
			{60, 22, true, false},
			{107, 22, true, false},
			{108, 22, false, true},
			{59, 30, false, false},
			{120, 21, false, false},
		} {
			if got := playerGuidedNarrow(probe.width, probe.height); got != probe.stacked {
				t.Errorf("playerGuidedNarrow(%d, %d) = %t, want %t", probe.width, probe.height, got, probe.stacked)
			}
			if got := playerGuidedWide(probe.width, probe.height); got != probe.split {
				t.Errorf("playerGuidedWide(%d, %d) = %t, want %t", probe.width, probe.height, got, probe.split)
			}
		}
	}

	// La escalera: el ancho es un piso y el alto decide, así que un alto que no
	// llega a la banda de su ancho baja a la siguiente forma más rica que cabe,
	// nunca a la más pobre. Los tres tamaños casi-límite son los que la matriz no
	// describe con una cota superior y los documentos nombran como ejemplo.
	for _, probe := range []struct {
		width, height, band int
	}{
		{120, 30, playerBandWide},
		{120, 29, playerBandMedium},
		{119, 40, playerBandMedium},
		{100, 25, playerBandCompact},
		{99, 40, playerBandCompact},
		{80, 19, playerBandMinimum},
		{79, 24, playerBandMinimum},
		{40, 12, playerBandMinimum},
		{39, 12, playerBandInsufficient},
		{40, 11, playerBandInsufficient},
	} {
		if got := playerBand(probe.width, probe.height); got != probe.band {
			t.Errorf("playerBand(%d, %d) = %d, want %d", probe.width, probe.height, got, probe.band)
		}
	}
}

// TestDocsCoverMatchesTheSlot fija que el plan y las dos INSTRUCTIONS declaren
// las dos ranuras que el código dibuja —12×6 y 7×4 celdas, con reducciones de
// 12×12 y 7×8 píxeles— y la regla que elige entre ellas, para que un número no se
// quede atrás.
func TestDocsCoverMatchesTheSlot(t *testing.T) {
	for _, want := range []string{
		fmt.Sprintf("slot of %d columns by %d rows", playerArtWide.columns, playerArtWide.rows),
		fmt.Sprintf("a %d×%d reduction", playerArtWide.pixelWidth(), playerArtWide.pixelHeight()),
		fmt.Sprintf("slot of %d columns by %d rows", playerArtCompact.columns, playerArtCompact.rows),
		fmt.Sprintf("a %d×%d reduction", playerArtCompact.pixelWidth(), playerArtCompact.pixelHeight()),
		fmt.Sprintf("%d pixels", playerArtWide.pixelWidth()*playerArtWide.pixelHeight()),
		fmt.Sprintf("%d pixels", playerArtCompact.pixelWidth()*playerArtCompact.pixelHeight()),
		// La regla se escribe con la banda, que es la que playerArtSlot consulta,
		// así el texto no puede volver a prometerla por filas interiores.
		"the resolved band decides",
		"the minimum band gets none",
	} {
		if !strings.Contains(docsText(t, docsPlan), want) {
			t.Errorf("%s does not declare %q", docsPlan, want)
		}
	}
	for _, doc := range []struct{ name, phrase string }{
		{docsSpanish, "doce columnas por seis filas"},
		{docsSpanish, "siete columnas por cuatro filas"},
		{docsSpanish, "la banda resuelta decide"},
		{docsSpanish, "La banda mínima no gasta ninguna"},
		{docsEnglish, "twelve columns by six rows"},
		{docsEnglish, "seven columns by four rows"},
		{docsEnglish, "the resolved band decides"},
		{docsEnglish, "The minimum band spends none"},
	} {
		if !strings.Contains(docsText(t, doc.name), doc.phrase) {
			t.Errorf("%s does not state the cover slot as %q", doc.name, doc.phrase)
		}
	}
}

// TestDocsAnnounceNoRetiredControl fija que ningún documento de usuario anuncie
// una tecla retirada ni un ciclo de foco. La leyenda guiada no devuelve Esc
// como tecla de salida ni los antiguos atajos de zona.
func TestDocsAnnounceNoRetiredControl(t *testing.T) {
	retired := []string{"`Tab`", "`Shift+Tab`", "`F1`", "`S`", "`p`"}
	footer := []string{
		"Tab focus", "Tab: library", "Tab: biblioteca", "F1 help", "q quit",
		"Esc back/quit", "Esc volver/salir", "S shuffle-list",
		"**Pie:**", "**Footer:**", "`key action`", "`tecla acción`",
	}
	for _, name := range []string{docsSpanish, docsEnglish, docsPlan} {
		text := docsText(t, name)
		for _, gone := range append(append([]string{}, retired...), footer...) {
			if strings.Contains(text, gone) {
				t.Errorf("%s still announces %q", name, gone)
			}
		}
	}
}
