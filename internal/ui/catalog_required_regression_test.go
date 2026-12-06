package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// Regresión de S5 y S6 sobre el trabajo ya entregado: el catálogo es el cuarto
// paso requerido del asistente y el reproductor guiado conserva una única
// escena conectada. Los casos reutilizan los aparejos de las pruebas
// existentes y solo afirman efectos visibles: texto de la vista, fase del
// modelo y comandos devueltos o emitidos. Si vuelve el comportamiento del
// catálogo opcional, alguna de estas tres pruebas debe fallar.

const catalogRegressionStoredID = "0123456789abcdef0123456789abcdef"

// catalogText elige el texto visible según el idioma de la prueba.
func catalogText(language, en, es string) string {
	if language == "es" {
		return es
	}
	return en
}

// catalogGuidedModel construye el asistente guiado directamente en el paso del
// catálogo con el mismo gancho de setupGuidedThemeModel, pero acepta un
// Client ID guardado y una autorización propia: los estados de espera y de
// fallo solo se alcanzan a través de esa autorización.
func catalogGuidedModel(t *testing.T, language string, size [2]int, storedID string, authorize func(context.Context, string, func(string)) (CatalogAPI, error)) tea.Model {
	t.Helper()
	catalogTestStore(t)
	service := SetupService{
		Inspect: func(context.Context) (SetupState, error) { return SetupReady, nil },
		Watch: func(ctx context.Context, _ func(string) bool) error {
			<-ctx.Done()
			return ctx.Err()
		},
		Start:                 func(context.Context, string) error { return nil },
		Authorize:             authorize,
		PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
		ClientID:              storedID,
	}
	model := NewSetupModelWithPreferences(t.Context(), service, preferences{Language: language, Theme: "standard"}, nil)
	model, _ = model.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
	return completeSetup(t, model, model.Init())
}

// catalogFieldDelta exige que dos vistas coincidan fila por fila salvo la del
// Client ID, que debe mostrar exactamente el texto escrito. Con un Client ID
// guardado, escribir oculta además su única pista: es la reserva diseñada del
// paso, así que se permite exactamente esa fila desaparecida y nada más.
func catalogFieldDelta(t *testing.T, before, after, hint, field string) {
	t.Helper()
	oldRows, newRows := strings.Split(before, "\n"), strings.Split(after, "\n")
	if len(oldRows) != len(newRows) {
		t.Fatalf("la vista cambió de alto (%d → %d filas)", len(oldRows), len(newRows))
	}
	fieldRows, hintRows := 0, 0
	for i, old := range oldRows {
		if old == newRows[i] {
			continue
		}
		switch {
		case strings.Contains(newRows[i], field):
			fieldRows++
		case hint != "" && strings.Contains(old, hint) && strings.TrimSpace(newRows[i]) == "":
			hintRows++
		default:
			t.Fatalf("la fila %d cambió sin ser el campo %q: %q", i+1, field, newRows[i])
		}
	}
	if fieldRows != 1 || hintRows != min(1, max(0, len(strings.Fields(hint)))) {
		t.Fatalf("se esperaba la fila del Client ID %q y su pista; campo %d, pista %d:\nantes\n%s\ndespués\n%s", field, fieldRows, hintRows, before, after)
	}
}

// Ninguna tecla de omisión existe ya: F4 (con o sin Alt) y las letras `s`/`S`
// no dejan el paso del catálogo en ninguno de sus estados ni en ninguno de los
// dos tamaños del artboard, `e` sigue vaciando el campo y `Esc` sigue saliendo
// (S5). En el campo, `s` y `S` son texto del Client ID.
func TestCatalogStepIgnoresEverySkipKey(t *testing.T) {
	const pendingLink = "http://127.0.0.1:8899/callback?state=fixture"
	for _, language := range []string{"en", "es"} {
		for _, size := range [][2]int{{108, 23}, {64, 22}} {
			for _, state := range []string{"client", "saved", "pending without link", "pending with link", "failed"} {
				t.Run(fmt.Sprintf("%s/%dx%d/%s", language, size[0], size[1], state), func(t *testing.T) {
					authorizations := 0
					authorize := func(ctx context.Context, _ string, send func(string)) (CatalogAPI, error) {
						authorizations++
						switch state {
						case "pending without link", "pending with link":
							send(pendingLink)
							<-ctx.Done()
							return nil, ctx.Err()
						default: // "failed"
							return nil, errors.New("offline")
						}
					}
					storedID := ""
					if state != "client" {
						storedID = catalogRegressionStoredID
					}
					model := catalogGuidedModel(t, language, size, storedID, authorize).(*setupModel)
					// Referencia del mismo paso sin Client ID guardado: con texto en
					// el campo, la vista del estado guardado debe coincidir con ella,
					// porque escribir oculta la única pista y reacomoda el cuerpo.
					var reference *setupModel
					if state == "saved" {
						reference = catalogGuidedModel(t, language, size, "", authorize).(*setupModel)
					}
					if state != "client" && state != "saved" {
						// Confirmar el Client ID guardado inicia la única
						// autorización del paso: sin ejecutar el comando queda la
						// espera sin enlace y ejecutándolo llega el enlace o el
						// fallo.
						next, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
						if cmd == nil {
							t.Fatal("confirming the saved Client ID must start the authorization")
						}
						model = next.(*setupModel)
						if state != "pending without link" {
							settled, _ := runSetupCmd(t, model, cmd)
							model = settled.(*setupModel)
						}
					}
					before := ansi.Strip(model.View().Content)
					for _, gone := range []string{"F4", "F4 / s", "Continue without", "continuar sin", "Optional", "Opcional"} {
						if strings.Contains(before, gone) {
							t.Fatalf("el paso del catálogo ofreció la omisión %q:\n%s", gone, before)
						}
					}
					// Las cuatro teclas de omisión no hacen nada fuera del campo;
					// dentro del campo `s` y `S` son texto del Client ID.
					typed := ""
					for _, key := range []tea.KeyPressMsg{{Code: tea.KeyF4}, {Code: tea.KeyF4, Mod: tea.ModAlt}, setupRunes("s"), setupRunes("S")} {
						next, cmd := model.Update(key)
						if cmd != nil {
							t.Fatalf("%v devolvió un comando: %v", key, cmd)
						}
						model = next.(*setupModel)
						if model.phase != setupSpotify {
							t.Fatalf("%v dejó el paso requerido del catálogo (fase %v)", key, model.phase)
						}
						after := ansi.Strip(model.View().Content)
						if key.Text != "" && (state == "client" || state == "saved") {
							typed += key.Text
							if reference != nil {
								twin, _ := reference.Update(key)
								reference = twin.(*setupModel)
								if after != ansi.Strip(reference.View().Content) {
									t.Fatalf("el texto %q no dejó al estado guardado idéntico al campo vacío de referencia:\nestado guardado\n%s\nreferencia\n%s", typed, after, ansi.Strip(reference.View().Content))
								}
								continue
							}
							catalogFieldDelta(t, before, after, "", "Client ID: ["+typed+"_]")
						} else if after != before {
							t.Fatalf("%v cambió la vista:\nantes\n%s\ndespués\n%s", key, before, after)
						}
					}
					// Enter en la espera no abre una segunda autorización; tras un
					// fallo reintenta; con texto del campo sin valor válido no
					// autoriza nada.
					attemptsBeforeEnter := authorizations
					next, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
					switch {
					case strings.HasPrefix(state, "pending"):
						if cmd != nil {
							t.Fatal("Enter en la espera inició una segunda autorización")
						}
						model = next.(*setupModel)
						if authorizations != attemptsBeforeEnter {
							t.Fatalf("Enter en la espera llamó a autorizar %d veces más", authorizations-attemptsBeforeEnter)
						}
					case state == "failed":
						if cmd == nil {
							t.Fatal("Enter tras un fallo debe reintentar la autorización")
						}
						settled, _ := runSetupCmd(t, model, cmd)
						model = settled.(*setupModel)
						if authorizations != attemptsBeforeEnter+1 {
							t.Fatalf("el reintento llamó a autorizar %d veces", authorizations-attemptsBeforeEnter)
						}
						if model.phase != setupSpotify {
							t.Fatalf("el reintento dejó el paso requerido (fase %v)", model.phase)
						}
						expectSetupText(t, ansi.Strip(model.View().Content), catalogText(language, "Retry needed", "Reintento necesario"))
					default: // "client" y "saved"
						if cmd != nil {
							t.Fatal("el texto del campo sin valor válido no debe autorizar nada")
						}
						model = next.(*setupModel)
						if authorizations != attemptsBeforeEnter {
							t.Fatalf("Enter con el campo inválido llamó a autorizar %d veces", authorizations-attemptsBeforeEnter)
						}
						expectSetupText(t, ansi.Strip(model.View().Content), catalogText(language, "32 hex characters", "32 caracteres hexadecimales"))
					}
					// `e` solo existe fuera del campo y vacía el Client ID sin
					// borrar la pista del ID guardado.
					if strings.HasPrefix(state, "pending") || state == "failed" {
						next, cmd := model.Update(setupRunes("e"))
						if cmd != nil {
							t.Fatal("`e` devolvió un comando")
						}
						model = next.(*setupModel)
						if model.phase != setupSpotify || model.spotify != setupSpotifyClientID {
							t.Fatalf("`e` no volvió al campo del Client ID (fase %v, estado %v)", model.phase, model.spotify)
						}
						expectSetupText(t, ansi.Strip(model.View().Content), "Client ID: [_]",
							catalogText(language, "Waiting for the Client ID", "Esperando el Client ID"),
							catalogText(language, "Saved Client ID: 0123…cdef", "Client ID guardado: 0123…cdef"))
					}
					// `Esc` sigue siendo la salida honesta del asistente.
					next, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
					if cmd == nil || cmd() != (tea.QuitMsg{}) {
						t.Fatal("Esc debe seguir saliendo del asistente con tea.QuitMsg")
					}
				})
			}
		}
	}
}

// El navegador enseña los cuatro pasos requeridos y nada más: un solo grupo
// REQUERIDO, sus cuatro filas con Catálogo incluido, el contador Requerido n/4
// y ninguna copia opcional ni de omisión; en el preset estrecho queda la única
// fila de resumen en lugar del navegador (S5).
func TestNavigatorShowsFourRequiredStepsOnly(t *testing.T) {
	for _, language := range []string{"en", "es"} {
		labels := []string{"Install", "Key", "Pair", "Catalog"}
		stateWords := []string{"done", "now", "pending"}
		if language == "es" {
			labels = []string{"Instalar", "Clave", "Vincular", "Catálogo"}
			stateWords = []string{"hecho", "ahora", "pendiente"}
		}
		for _, size := range [][2]int{{108, 23}, {64, 22}} {
			for _, step := range []struct {
				name  string
				state SetupState
				done  int
				now   string
			}{
				{"install", SetupMissing, 0, catalogText(language, "Install", "Instalar")},
				{"key", SetupNeedsKey, 1, catalogText(language, "Key", "Clave")},
				{"pairing", SetupAwaitPairing, 2, catalogText(language, "Pair", "Vincular")},
				{"catalog", SetupReady, 3, catalogText(language, "Catalog (required)", "Catálogo (requerido)")},
			} {
				t.Run(fmt.Sprintf("%s/%dx%d/%s", language, size[0], size[1], step.name), func(t *testing.T) {
					model := setupGuidedModel(t, step.state, language)
					model, _ = model.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
					view := ansi.Strip(model.View().Content)
					for _, gone := range []string{"OPTIONAL", "OPCIONAL", "Optional", "Opcional", "omitted", "omitido", "F4", "of 3", "de 3"} {
						if strings.Contains(view, gone) {
							t.Fatalf("el navegador mostró la copia retirada %q:\n%s", gone, view)
						}
					}
					counter := fmt.Sprintf(catalogText(language, "Required %d/4", "Requerido %d/4"), step.done)
					if n := strings.Count(view, counter); n != 1 {
						t.Fatalf("el contador %q aparece %d veces:\n%s", counter, n, view)
					}
					if size[0] >= setupSplitMinWidth {
						// En el reparto cada fila combina la columna del navegador con la
						// tarea: el grupo es la celda izquierda del separador «│», y el
						// rótulo del paso del catálogo vive a su derecha.
						group := catalogText(language, "REQUIRED", "REQUERIDO")
						groups := 0
						for _, row := range strings.Split(view, "\n") {
							sep := strings.IndexRune(row, '│')
							if sep < 0 {
								continue
							}
							if strings.TrimSpace(row[:sep]) == group {
								groups++
							}
						}
						if groups != 1 {
							t.Fatalf("el navegador tiene %d grupos %q:\n%s", groups, group, view)
						}
						for _, label := range labels {
							found := false
							for _, row := range strings.Split(view, "\n") {
								if strings.Contains(row, label) && catalogRowHasAny(row, stateWords) {
									found = true
									break
								}
							}
							if !found {
								t.Fatalf("el navegador no tiene la fila del paso %q:\n%s", label, view)
							}
						}
						return
					}
					// El preset estrecho sustituye el navegador por la única fila
					// de resumen, que nombra el paso actual junto al contador.
					expectNoNavigator(t, view)
					now := catalogText(language, "now: ", "ahora: ") + step.now
					for _, row := range strings.Split(view, "\n") {
						if strings.Contains(row, counter) && !strings.Contains(row, now) {
							t.Fatalf("la fila de resumen no nombra el paso actual %q: %q", now, row)
						}
					}
				})
			}
		}
	}
}

// catalogRowHasAny informa si una fila contiene alguna de las palabras de estado.
func catalogRowHasAny(row string, words []string) bool {
	for _, word := range words {
		if strings.Contains(row, word) {
			return true
		}
	}
	return false
}

// guidedNoCatalogPlayer replica la construcción de guidedSplitModel para el
// modo sin catálogo, pero conserva el canal de comandos que la franja debe
// emitir: guidedSplitModel lo descarta y el transporte solo se observa ahí.
func guidedNoCatalogPlayer(t *testing.T, width, height int) (*playerModel, chan playerCommand) {
	t.Helper()
	model, out, _ := libraryNewPlayer(t, width, height, preferences{Language: "es"}, guidedSplitState(""), nil,
		func(context.Context, string, func(string)) (CatalogAPI, error) {
			return nil, errors.New("la variante sin catálogo no autoriza en la prueba")
		}, "fixture-client")
	player, ok := model.(*playerModel)
	if !ok {
		t.Fatalf("unexpected model %T", model)
	}
	return player, out
}

// Sin catálogo el reproductor guiado dibuja una sola escena: la composición
// conectada con la llamada de conexión de la biblioteca, la franja de
// transporte operativa y solo los datos reales de la sesión; nunca vuelve la
// escena local retirada ni aparece una pista o cola inventada (S6).
func TestGuidedPlayerWithoutCatalogKeepsOneScene(t *testing.T) {
	for _, size := range [][2]int{{108, 23}, {64, 22}, {60, 22}} {
		w, h := size[0], size[1]
		t.Run(fmt.Sprintf("%dx%d", w, h), func(t *testing.T) {
			m := guidedSplitModel(t, w, h, "es", false, "")
			rows := playerViewRows(t, m, w, h)
			view := strings.Join(rows, "\n")
			if !strings.HasPrefix(rows[0], "Pulso") || !strings.Contains(rows[0], "reproductor | Cola") {
				t.Fatalf("la escena perdió la cabecera con la zona enfocada: %q", rows[0])
			}
			for _, want := range []string{
				"● Conectado",
				"Sin Spotify. Enter: conectar",
				// Solo los datos reales del estado aparecen: la pista y la cola
				// de la sesión, nunca una biblioteca o cuenta inventadas.
				"Estrechez de Corazón", "Los Prisioneros", "Huelga de Dolores",
			} {
				if !strings.Contains(view, want) {
					t.Errorf("falta %q en la escena sin catálogo:\n%s", want, view)
				}
			}
			for _, gone := range []string{
				"sin catálogo", "without catalog", "COLA LOCAL", "LOCAL QUEUE",
				"Reproducción local", "Local playback",
				"catálogo activo", "@usuario", "PISTAS ·",
			} {
				if strings.Contains(view, gone) {
					t.Errorf("la copia retirada o inventada %q volvió:\n%s", gone, view)
				}
			}
			if playerViewFindRow(rows, "● Reproduciendo") < 0 {
				t.Fatalf("la franja no muestra el estado real:\n%s", view)
			}
			// El indicador sigue la conexión real de la reproducción aunque no
			// haya fuente del catálogo (S3): en verde con la sesión viva, y la
			// llamada de conexión de la biblioteca dice lo del catálogo.
			if playerViewFindRow(rows, "● Conectado") < 0 || strings.Contains(view, "● Sin conexión") {
				t.Fatalf("el indicador mintió sobre la conexión sin catálogo:\n%s", view)
			}
			// El volumen vive junto a los modos y la barra llena la fila del
			// tiempo hasta el borde (S5).
			if playerViewFindRow(rows, "1:02 / 6:21 (-5:19)") < 0 || playerViewFindRow(rows, "Volumen 37%") < 0 ||
				playerViewFindRow(rows, "Volumen 37%") == playerViewFindRow(rows, "1:02 / 6:21 (-5:19)") {
				t.Fatalf("la franja perdió la fila de tiempo con la barra y el volumen:\n%s", view)
			}
			// El transporte responde aunque la Web API no esté disponible: la
			// pausa y el salto salen por el canal de comandos real.
			player, commands := guidedNoCatalogPlayer(t, w, h)
			updated, _ := player.Update(tea.KeyPressMsg{Code: tea.KeySpace})
			player = updated.(*playerModel)
			select {
			case command := <-commands:
				if command.Name != "pause" {
					t.Fatalf("Espacio envió %+v, se esperaba pause", command)
				}
			default:
				t.Fatal("Espacio no envió el comando de pausa")
			}
			updated, _ = player.Update(tea.KeyPressMsg{Code: tea.KeyRight})
			player = updated.(*playerModel)
			select {
			case command := <-commands:
				if command.Name != "seek" || command.PositionMS != 72000 {
					t.Fatalf("→ envió %+v, se esperaba seek a 72000 ms", command)
				}
			default:
				t.Fatal("→ no envió el comando de salto")
			}
		})
	}
}
