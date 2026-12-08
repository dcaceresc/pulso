package ui

import (
	"context"
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// assistantKeyModel entra al paso de la clave sin empezar Soloist.
func assistantKeyModel(t *testing.T, language string) tea.Model {
	t.Helper()
	model := NewSetupModelWithPreferences(t.Context(), SetupService{
		Inspect: func(context.Context) (SetupState, error) { return SetupNeedsKey, nil },
		Start:   func(context.Context, string) error { return nil },
	}, preferences{Language: language}, nil)
	model, _ = runSetupCmd(t, model, model.Init())
	return model
}

// assistantPairingServiceWatch bloquea el vigilante para que la prueba decida
// cuándo llega el nombre del dispositivo.
func assistantPairingService(diagnose func(context.Context) (PairingDiagnosis, error)) SetupService {
	return SetupService{
		Inspect: func(context.Context) (SetupState, error) { return SetupAwaitPairing, nil },
		Watch: func(ctx context.Context, _ func(string) bool) error {
			<-ctx.Done()
			return ctx.Err()
		},
		Diagnose: diagnose,
	}
}

// assistantPairing entra al paso de emparejamiento y, si `device` no está
// vacío, simula el nombre que Soloist anuncia por el vigilante.
func assistantPairing(t *testing.T, language string, service SetupService, device string) tea.Model {
	t.Helper()
	model := NewSetupModelWithPreferences(t.Context(), service, preferences{Language: language}, nil)
	model = completeSetup(t, model, model.Init())
	if device != "" {
		model, _ = model.Update(setupPairingUpdate{
			session: model.(*setupModel).pairing,
			status:  setupPairingWaiting,
			device:  device,
		})
	}
	return model
}

// assistantLineIndex devuelve la primera fila que contiene `needle`, sin códigos
// de color, para fijar el orden de lectura de la columna.
func assistantLineIndex(t *testing.T, view, needle string) int {
	t.Helper()
	for i, line := range strings.Split(view, "\n") {
		if strings.Contains(ansi.Strip(line), needle) {
			return i
		}
	}
	t.Fatalf("view has no line with %q:\n%s", needle, view)
	return -1
}

// assistantNoChecklist comprueba que la etapa no volvió a la lista antigua de
// casillas: el reparto guiado usa un navegador de marcadores y una tarea.
func assistantNoChecklist(t *testing.T, view string) {
	t.Helper()
	for _, banned := range []string{"[>]", "[ ]", "PROGRESS", "PROGRESO"} {
		if strings.Contains(view, banned) {
			t.Fatalf("one-column assistant rendered %q:\n%s", banned, view)
		}
	}
}

func TestSetupAssistantKeyStepOneColumn(t *testing.T) {
	for _, tc := range []struct {
		name, language, orientation, heading, status, help, prompt, hints string
	}{
		{"english", "en", "Required 1/4 · now: Key", "Soloist key", "Waiting for key",
			"Soloist is installed. To create your Soloist key:", "Key: ******", "Enter: start | Quit: Esc"},
		{"spanish", "es", "Requerido 1/4 · ahora: Clave", "Clave de Soloist", "Esperando la clave",
			"Soloist está instalado. Para crear tu clave de Soloist:", "Clave: ******", "Enter: iniciar | Salir: Esc"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := assistantKeyModel(t, tc.language)
			model, _ = model.Update(setupRunes("spak_1"))
			for _, size := range []struct{ width, height int }{{80, 24}, {40, 16}, {30, 10}} {
				model, _ = model.Update(tea.WindowSizeMsg{Width: size.width, Height: size.height})
				view := plainSetupView(model)
				expectSetupBounds(t, view, size.width, size.height)
				if !utf8.ValidString(view) {
					t.Fatalf("render split a UTF-8 character at %dx%d:\n%s", size.width, size.height, view)
				}
				if size.width >= 60 && size.height >= 22 {
					expectSetupText(t, view, tc.orientation)
					if strings.Contains(view, "Welcome to Pulso") || strings.Contains(view, "[ SETUP ]") {
						t.Fatalf("narrow setup duplicated the orientation:\n%s", view)
					}
				} else {
					title := "Welcome to Pulso"
					if tc.language == "es" {
						title = "Bienvenido a Pulso"
					}
					expectSetupText(t, view, title)
					if size.width >= 25 && size.height >= 12 {
						expectSetupText(t, view, "[ SETUP ]")
					}
				}
				expectSetupText(t, view, tc.heading, tc.status, ": Esc")
				if size.width >= 60 && size.height >= 22 {
					expectSetupText(t, view, strings.Replace(tc.prompt, "******", "[******]", 1))
					action := map[string]string{"en": "Continue", "es": "Continuar"}[tc.language]
					expectSetupAction(t, view, action, "Enter")
				} else {
					expectSetupText(t, view, tc.prompt, tc.hints)
				}
				if size.width >= 40 {
					expectSetupText(t, setupFlat(view), tc.help)
				}
				assistantNoChecklist(t, view)
				t.Logf("%dx%d\n%s", size.width, size.height, view)
			}
		})
	}
}

func TestSetupAssistantKeyErrorSitsAboveTheField(t *testing.T) {
	for _, tc := range []struct {
		name, language, keyIssue, prompt string
	}{
		{"english", "en", "A Soloist key starts with spak_. Check the value you pasted.", "Key: "},
		{"spanish", "es", "Una clave de Soloist empieza por spak_. Revisa el valor que pegaste.", "Clave: "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := assistantKeyModel(t, tc.language)
			model, _ = model.Update(setupRunes("legacy"))
			model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			if cmd != nil {
				t.Fatal("an invalid key must not start Soloist")
			}
			view := plainSetupView(model)
			expectSetupBounds(t, view, 80, 24)
			expectSetupText(t, view, tc.keyIssue)
			if got, field := assistantLineIndex(t, view, tc.keyIssue), assistantLineIndex(t, view, tc.prompt); got != field-1 {
				t.Fatalf("key error at line %d, field at line %d; want the help directly above the field:\n%s", got, field, view)
			}
			assistantNoChecklist(t, view)
			t.Logf("\n%s", view)
		})
	}
}

func TestSetupAssistantStartFailureKeepsFieldAndExit(t *testing.T) {
	model := NewSetupModelWithPreferences(t.Context(), SetupService{
		Inspect: func(context.Context) (SetupState, error) { return SetupNeedsKey, nil },
		Start:   func(context.Context, string) error { return context.DeadlineExceeded },
	}, preferences{Language: "en"}, nil)
	model, _ = runSetupCmd(t, model, model.Init())
	model, _ = model.Update(setupRunes("spak_fixture"))
	model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model, _ = runSetupCmd(t, model, cmd)
	model, _ = model.Update(tea.WindowSizeMsg{Width: 40, Height: 12})
	view := plainSetupView(model)
	expectSetupBounds(t, view, 40, 12)
	expectSetupText(t, setupFlat(view), "Soloist key", "Retry needed", "Could not start Soloist. Enter your key to retry.")
	expectSetupText(t, view, "Key:", "Enter: start", "Quit: Esc")
	for _, leaked := range []string{"spak_fixture", "context deadline exceeded"} {
		if strings.Contains(view, leaked) {
			t.Fatalf("retry view leaked %q:\n%s", leaked, view)
		}
	}
	assistantNoChecklist(t, view)
	t.Logf("\n%s", view)
}

func TestSetupAssistantPairingShowsDiscoveredDeviceBeforeSteps(t *testing.T) {
	for _, tc := range []struct {
		name, language, heading, status, device, step string
	}{
		{"english", "en", "Pair with Spotify", "Waiting for pairing",
			"│ pulso-laptop", "choose the device above"},
		{"spanish", "es", "Emparejar con Spotify", "Esperando el emparejamiento",
			"│ pulso-laptop", "elige el dispositivo de arriba"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := assistantPairing(t, tc.language, assistantPairingService(nil), "pulso-laptop")
			view := plainSetupView(model)
			expectSetupBounds(t, view, 80, 24)
			expectSetupText(t, view, tc.heading, tc.status, tc.device, ": Esc")
			expectSetupText(t, setupFlat(view), tc.step)
			if device, first := assistantLineIndex(t, view, tc.device), assistantLineIndex(t, view, map[string]string{"en": "Open Spotify", "es": "Abre Spotify"}[tc.language]); device >= first {
				t.Fatalf("device at line %d, first step at line %d; want the exact name before the steps:\n%s", device, first, view)
			}
			assistantNoChecklist(t, view)
			t.Logf("\n%s", view)
		})
	}
}

func TestSetupAssistantPairingUnknownDeviceIsTruthful(t *testing.T) {
	for _, tc := range []struct {
		name, language, fallback, step string
		forbidden                      []string
	}{
		{"english", "en", "Device name: unknown.", "Select the Soloist entry Spotify lists",
			[]string{"pulso-<host>", "Device: pulso-", "Select the device shown below"}},
		{"spanish", "es", "Nombre del dispositivo: desconocido.", "Selecciona la entrada de Soloist que muestra Spotify",
			[]string{"pulso-<equipo>", "Dispositivo: pulso-", "Selecciona el dispositivo que aparece abajo"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := assistantPairing(t, tc.language, assistantPairingService(nil), "")
			view := plainSetupView(model)
			expectSetupBounds(t, view, 80, 24)
			expectSetupText(t, view, tc.fallback)
			expectSetupText(t, setupFlat(view), tc.step)
			if fallback, first := assistantLineIndex(t, view, tc.fallback), assistantLineIndex(t, view, map[string]string{"en": "On the same network", "es": "En la misma red"}[tc.language]); fallback >= first {
				t.Fatalf("fallback at line %d, first step at line %d:\n%s", fallback, first, view)
			}
			for _, banned := range tc.forbidden {
				if strings.Contains(view, banned) {
					t.Fatalf("unknown device guessed %q:\n%s", banned, view)
				}
			}
			assistantNoChecklist(t, view)
			t.Logf("\n%s", view)
		})
	}
}

func TestSetupAssistantCompactPairingKeepsDeviceAndExit(t *testing.T) {
	for _, tc := range []struct {
		name, language, status, device, check, quit string
	}{
		{"english", "en", "Waiting for pairing", "Device: pulso-laptop", "Enter: recheck", "Quit: Esc"},
		{"spanish", "es", "emparejamiento", "Dispositivo: pulso-laptop", "Enter: volver a comprobar", "Salir: Esc"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := assistantPairing(t, tc.language, assistantPairingService(nil), "pulso-laptop")
			model, _ = model.Update(tea.WindowSizeMsg{Width: 30, Height: 10})
			view := plainSetupView(model)
			expectSetupBounds(t, view, 30, 10)
			if !utf8.ValidString(view) {
				t.Fatalf("compact render split a character:\n%s", view)
			}
			expectSetupText(t, view, tc.status, tc.device, tc.check, tc.quit)
			assistantNoChecklist(t, view)
			t.Logf("\n%s", view)
		})
	}
}

func TestSetupAssistantDiagnosisShowsCauseCommandsAndConfirmation(t *testing.T) {
	for _, tc := range []struct {
		name, language, heading, cause, causeLine, commands, apply, back string
	}{
		{"english", "en", "Pairing diagnosis", "CAUSE", "Discovery (UDP 5353) is blocked.",
			"COMMANDS", "a: apply rules", "Back to pairing"},
		{"spanish", "es", "Diagnóstico del emparejamiento", "CAUSA", "El descubrimiento (UDP 5353) está bloqueado.",
			"COMANDOS", "a: aplicar reglas", "Volver al emparejamiento"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			model := NewSetupModelWithPreferences(ctx, setupDiagnosisService(
				func(context.Context) (PairingDiagnosis, error) { return setupDiagnosisFixture(), nil },
				func([]string) tea.Cmd { return nil }), preferences{Language: tc.language}, nil)
			model = completeSetup(t, model, model.Init())
			model, _ = model.Update(setupRunes("d"))
			view := plainSetupView(model)
			expectSetupBounds(t, view, 80, 24)
			expectSetupText(t, view, tc.heading, tc.cause, tc.causeLine, tc.commands, tc.apply, ": Esc")
			expectSetupAction(t, view, tc.back, "Enter")
			cause := assistantLineIndex(t, view, tc.cause)
			finding := assistantLineIndex(t, view, tc.causeLine)
			commands := assistantLineIndex(t, view, tc.commands)
			command := assistantLineIndex(t, view, "$ sudo ufw allow from 192.168.1.0/24")
			confirmation := assistantLineIndex(t, view, tc.apply)
			if !(cause < finding && finding < commands && commands < command && command < confirmation) {
				t.Fatalf("cause/commands/confirmation order = %d/%d/%d/%d/%d:\n%s",
					cause, finding, commands, command, confirmation, view)
			}
			assistantNoChecklist(t, view)
			t.Logf("\n%s", view)
		})
	}
}

func TestSetupAssistantDiagnosisCompactKeepsCauseAndConfirmation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	model := NewSetupModelWithPreferences(ctx, setupDiagnosisService(
		func(context.Context) (PairingDiagnosis, error) { return setupDiagnosisFixture(), nil },
		func([]string) tea.Cmd { return nil }), preferences{Language: "en"}, nil)
	model = completeSetup(t, model, model.Init())
	model, _ = model.Update(tea.WindowSizeMsg{Width: 40, Height: 16})
	model, _ = model.Update(setupRunes("d"))
	view := plainSetupView(model)
	expectSetupBounds(t, view, 40, 16)
	if !utf8.ValidString(view) {
		t.Fatalf("compact render split a character:\n%s", view)
	}
	expectSetupText(t, view, "CAUSE", "Discovery (UDP 5353) is blocked.", "a: apply rules", ": Esc")
	assistantNoChecklist(t, view)
	// Un comando que no cabe entero se omite; nunca se recorta a medias.
	if strings.Contains(view, "$") {
		joined := strings.Join(strings.Fields(view), "")
		for _, argv := range [][]string{
			{"sudo", "ufw", "allow", "from", "192.168.1.0/24", "to", "any", "port", "5353", "proto", "udp"},
			{"sudo", "ufw", "allow", "from", "192.168.1.0/24"},
		} {
			if want := strings.Join(argv, ""); !strings.Contains(joined, want) {
				t.Fatalf("clipped command %q:\n%s", strings.Join(argv, " "), view)
			}
		}
	}
	t.Logf("\n%s", view)
}

func TestSetupAssistantPhasesDropTheChecklist(t *testing.T) {
	t.Run("key", func(t *testing.T) {
		model := assistantKeyModel(t, "en")
		model, _ = model.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
		view := plainSetupView(model)
		expectSetupBounds(t, view, 100, 30)
		expectSetupText(t, view, "Soloist key", "Waiting for key", "Key:", "REQUIRED", "│")
		assistantNoChecklist(t, view)
		t.Logf("\n%s", view)
	})
	t.Run("pairing", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		model := newEnglishSetupModel(ctx, setupDiagnosisService(
			func(context.Context) (PairingDiagnosis, error) { return setupDiagnosisFixture(), nil },
			func([]string) tea.Cmd { return nil }))
		model = completeSetup(t, model, model.Init())
		model, _ = model.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
		view := plainSetupView(model)
		expectSetupBounds(t, view, 100, 30)
		expectSetupText(t, view, "Pair with Spotify", "Waiting for pairing", "d: diagnostics", "REQUIRED", "│")
		assistantNoChecklist(t, view)
		t.Logf("\n%s", view)
	})
	t.Run("stopped", func(t *testing.T) {
		checks := 0
		model := newEnglishSetupModel(t.Context(), SetupService{
			Inspect: func(context.Context) (SetupState, error) {
				checks++
				if checks == 1 {
					return SetupAwaitPairing, nil
				}
				return SetupNeedsKey, nil
			},
			Watch: func(ctx context.Context, _ func(string) bool) error {
				<-ctx.Done()
				return ctx.Err()
			},
		})
		model, _ = runSetupCmd(t, model, model.Init())
		model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		model, _ = runSetupCmd(t, model, cmd)
		model, _ = model.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
		view := plainSetupView(model)
		expectSetupBounds(t, view, 100, 30)
		expectSetupText(t, view, "Pair with Spotify", "Soloist stopped. Start it again, then press Enter to recheck.", "REQUIRED", "│")
		expectSetupAction(t, view, "Check again", "Enter")
		assistantNoChecklist(t, view)
		t.Logf("\n%s", view)
	})
	t.Run("diagnosis", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		model := newEnglishSetupModel(ctx, setupDiagnosisService(
			func(context.Context) (PairingDiagnosis, error) { return setupDiagnosisFixture(), nil },
			func([]string) tea.Cmd { return nil }))
		model = completeSetup(t, model, model.Init())
		model, _ = model.Update(setupRunes("d"))
		model, _ = model.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
		view := plainSetupView(model)
		expectSetupBounds(t, view, 100, 30)
		expectSetupText(t, view, "Pairing diagnosis", "CAUSE", "COMMANDS", "a: apply rules", "REQUIRED", "│")
		assistantNoChecklist(t, view)
		t.Logf("\n%s", view)
	})
}

// TestSetupPairingRecheckShowsWorkingState: pulsar Enter en el emparejamiento
// deja una pantalla de comprobación con su estado y su salida, no solo la marca.
func TestSetupPairingRecheckShowsWorkingState(t *testing.T) {
	for _, tc := range []struct {
		language, orientation, heading, checking, working, quit string
	}{
		{"en", "Required 2/4 · checking", "Pair with Spotify", "Checking Soloist...", "Working", "Quit: Esc"},
		{"es", "Requerido 2/4 · comprobando", "Emparejar con Spotify", "Comprobando Soloist...", "Trabajando", "Salir: Esc"},
	} {
		t.Run(tc.language, func(t *testing.T) {
			model := NewSetupModelWithPreferences(t.Context(), assistantPairingService(nil), preferences{Language: tc.language}, nil)
			model, _ = runSetupCmd(t, model, model.Init())
			model, _ = model.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
			model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			view := plainSetupView(model)
			expectSetupBounds(t, view, 80, 24)
			expectSetupText(t, view, tc.orientation, tc.heading, tc.checking, tc.working, tc.quit)
			if strings.Contains(view, "[ SETUP ]") {
				t.Fatalf("narrow setup duplicated the orientation:\n%s", view)
			}
			assistantNoChecklist(t, view)
			t.Logf("\n%s", view)
		})
	}
}

// TestSetupCompactPairingKeepsExitDiagnosisAndDevice fija la prioridad del
// terminal mínimo: primero la salida y el diagnóstico, después el dispositivo y
// el estado; las instrucciones opcionales aparecen si caben.
func TestSetupCompactPairingKeepsExitDiagnosisAndDevice(t *testing.T) {
	for _, tc := range []struct {
		name, language, device, diagnostics, quit, status string
	}{
		{"english 25x8", "en", "Device: pulso-laptop", "d: diagnostics", "Quit: Esc", "Waiting for pairing"},
		{"spanish 25x8", "es", "Dispositivo:", "d: diagnóstico", "Salir: Esc", "emparejamiento"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			model := NewSetupModelWithPreferences(ctx, setupDiagnosisService(
				func(context.Context) (PairingDiagnosis, error) { return setupDiagnosisFixture(), nil },
				func([]string) tea.Cmd { return nil }), preferences{Language: tc.language}, nil)
			model = completeSetup(t, model, model.Init())
			model, _ = model.Update(setupPairingUpdate{
				session: model.(*setupModel).pairing,
				status:  setupPairingWaiting,
				device:  "pulso-laptop",
			})
			model, _ = model.Update(tea.WindowSizeMsg{Width: 25, Height: 8})
			view := plainSetupView(model)
			expectSetupBounds(t, view, 25, 8)
			if !utf8.ValidString(view) {
				t.Fatalf("compact render split a character:\n%s", view)
			}
			expectSetupText(t, view, tc.device, tc.diagnostics, tc.quit, "pulso-laptop")
			expectSetupText(t, setupFlat(view), tc.status)
			assistantNoChecklist(t, view)
			t.Logf("\n%s", view)
		})
	}
}

// TestSetupAssistantPairingKeepsProvidedDeviceSpacing: el nombre que llega del
// vigilante se dibuja tal cual, con sus espacios literales y sin controles. El
// servicio ya lo normaliza; la vista no lo vuelve a plegar.
func TestSetupAssistantPairingKeepsProvidedDeviceSpacing(t *testing.T) {
	model := assistantPairing(t, "en", assistantPairingService(nil), "pulso-Team  Work\u202e")
	view := plainSetupView(model)
	expectSetupBounds(t, view, 80, 24)
	if !strings.Contains(view, "│ pulso-Team  Work") {
		t.Fatalf("provided device name lost its literal spaces:\n%s", view)
	}
	if strings.ContainsAny(view, "\u202e") {
		t.Fatalf("device name kept an invisible control:\n%s", view)
	}
	t.Logf("\n%s", view)
}
