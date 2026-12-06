package ui

import (
	"context"
	"math"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/dcaceresc/pulso/internal/firewall"
	"github.com/dcaceresc/pulso/internal/netcheck"
)

// setupGuidedModel llega a la etapa pedida con el gancho de autorización
// declarado, para que el navegador tenga los cuatro pasos reales del asistente.
func setupGuidedModel(t *testing.T, state SetupState, language string) tea.Model {
	t.Helper()
	return setupGuidedThemeModel(t, state, language, "standard")
}

func setupGuidedThemeModel(t *testing.T, state SetupState, language, theme string) tea.Model {
	t.Helper()
	model := NewSetupModelWithPreferences(t.Context(), SetupService{
		Inspect: func(context.Context) (SetupState, error) { return state, nil },
		Watch: func(ctx context.Context, _ func(string) bool) error {
			<-ctx.Done()
			return ctx.Err()
		},
		Start: func(context.Context, string) error { return nil },
		Authorize: func(context.Context, string, func(string)) (CatalogAPI, error) {
			return nil, nil
		},
	}, preferences{Language: language, Theme: theme}, nil)
	return completeSetup(t, model, model.Init())
}

// setupGuidedLine devuelve la primera fila visible que contiene `needle`.
func setupGuidedLine(t *testing.T, view, needle string) string {
	t.Helper()
	for _, line := range strings.Split(ansi.Strip(view), "\n") {
		if strings.Contains(line, needle) {
			return line
		}
	}
	t.Fatalf("view has no visible line with %q:\n%s", needle, view)
	return ""
}

// expectGuidedNavigator exige la columna de 27 celdas y su separador en la
// columna 28, sin códigos de color.
func setupGuidedRawLine(t *testing.T, view, needle string) string {
	t.Helper()
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(ansi.Strip(line), needle) {
			return line
		}
	}
	t.Fatalf("view has no line with %q:\n%s", needle, view)
	return ""
}

func expectGuidedNavigator(t *testing.T, view string, width int) {
	t.Helper()
	rows := 0
	for _, line := range strings.Split(ansi.Strip(view), "\n") {
		byteIndex := strings.IndexRune(line, '│')
		if byteIndex < 0 {
			continue
		}
		index := len([]rune(line[:byteIndex]))
		if index != 28 {
			t.Fatalf("navigator separator at column %d, want 28:\n%s", index, view)
		}
		if got := len([]rune(line)); got != width {
			t.Fatalf("split row has %d cells, want %d: %q", got, width, line)
		}
		rows++
	}
	if rows == 0 {
		t.Fatalf("split view has no navigator separator:\n%s", view)
	}
}

func expectNoDuplicateOrientation(t *testing.T, view string) {
	t.Helper()
	for _, banned := range []string{"Welcome to Pulso", "Bienvenido a Pulso", "[ SETUP ]", "[>]", "[ ]", "PROGRESS", "PROGRESO"} {
		if strings.Contains(view, banned) {
			t.Fatalf("guided view duplicated the orientation with %q:\n%s", banned, view)
		}
	}
}

func expectNoNavigator(t *testing.T, view string) {
	t.Helper()
	// «REQUIRED/REQUERIDO» ya no delata al navegador: la etiqueta del paso del
	// catálogo también lo dice (S5). La ruta de la sesión solo vive ahí.
	for _, banned := range []string{"This session's path", "Ruta de esta sesión", "OPTIONAL", "OPCIONAL", "[>]", "[ ]", "PROGRESS", "PROGRESO"} {
		if strings.Contains(view, banned) {
			t.Fatalf("view kept %q:\n%s", banned, view)
		}
	}
}

func expectNoGuidedChrome(t *testing.T, view string) {
	t.Helper()
	expectNoDuplicateOrientation(t, view)
	expectNoNavigator(t, view)
	for _, row := range strings.Split(ansi.Strip(view), "\n") {
		if cells := []rune(row); len(cells) > 28 && cells[28] == '│' && !strings.Contains(row, "│ Nombre") {
			t.Fatalf("narrow view kept a sidebar separator: %q", row)
		}
	}
}

func TestSetupGuidedSplitNavigatorAndTask(t *testing.T) {
	for _, tc := range []struct {
		name, language                              string
		title, context, required                    string
		install, key, pair, catalog                 string
		done, now, pending                          string
		heading, status, device, step, hints, count string
	}{
		{
			name: "english", language: "en",
			title: "SETUP", context: "This session's path", required: "REQUIRED",
			install: "Install", key: "Key", pair: "Pair", catalog: "Catalog",
			done: "done", now: "now", pending: "pending",
			heading: "Pair with Spotify", status: "Waiting for pairing",
			device: "Device name: unknown.", step: "On the same network",
			hints: "Check again", count: "Required 2/4",
		},
		{
			name: "spanish", language: "es",
			title: "CONFIGURACIÓN", context: "Ruta de esta sesión", required: "REQUERIDO",
			install: "Instalar", key: "Clave", pair: "Vincular", catalog: "Catálogo",
			done: "hecho", now: "ahora", pending: "pendiente",
			heading: "Emparejar con Spotify", status: "Esperando el emparejamiento",
			device: "Nombre del dispositivo: desconocido.", step: "En la misma red",
			hints: "Volver a comprobar", count: "Requerido 2/4",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := setupGuidedModel(t, SetupAwaitPairing, tc.language)
			model, _ = model.Update(tea.WindowSizeMsg{Width: 108, Height: 23})
			view := plainSetupView(model)
			expectSetupBounds(t, view, 108, 23)
			expectSetupText(t, view, tc.title, tc.context, tc.required,
				tc.install, tc.key, tc.pair, tc.catalog,
				"✓ "+tc.install, "✓ "+tc.key, "▸ "+tc.pair, "○ "+tc.catalog,
				tc.count, tc.heading, tc.status, tc.device, tc.hints)
			for _, banned := range []string{"OPTIONAL", "OPCIONAL", "Optional 1", "Opcional 1", "optional:", "opcional:", "F4"} {
				if strings.Contains(view, banned) {
					t.Fatalf("navigator kept the optional group with %q:\n%s", banned, view)
				}
			}
			expectSetupText(t, setupFlat(view), tc.step)
			expectGuidedNavigator(t, view, 108)
			if line := setupGuidedLine(t, view, "▸ "+tc.pair); !strings.Contains(line, tc.now) {
				t.Fatalf("current pairing row = %q, want %q:\n%s", line, tc.now, view)
			}
			if line := setupGuidedLine(t, view, "○ "+tc.catalog); !strings.Contains(line, tc.pending) {
				t.Fatalf("catalog row = %q, want %q:\n%s", line, tc.pending, view)
			}
			expectNoDuplicateOrientation(t, view)
			t.Logf("\n%s", view)
		})
	}
}

func TestSetupGuidedSplitCurrentStepFollowsNativeProgress(t *testing.T) {
	for _, tc := range []struct {
		name, language, state string
		current               string
		count                 string
		task                  []string
	}{
		{"install", "en", "install", "▸ Install", "Required 0/4",
			[]string{"Install Soloist", "Enter / Y"}},
		{"key", "en", "key", "▸ Key", "Required 1/4",
			[]string{"Soloist key", "Waiting for key", "Key:"}},
		{"catalog", "en", "catalog", "▸ Catalog", "Required 3/4",
			[]string{"Spotify catalog", "STEP 4 OF 4 · REQUIRED", "Without the catalog", "Client ID: [_]"}},
		{"instalar", "es", "install", "▸ Instalar", "Requerido 0/4",
			[]string{"Instalar Soloist", "Enter / Y"}},
		{"clave", "es", "key", "▸ Clave", "Requerido 1/4",
			[]string{"Clave de Soloist", "Esperando la clave", "Clave:"}},
		{"catalogo", "es", "catalog", "▸ Catálogo", "Requerido 3/4",
			[]string{"Catálogo de Spotify", "PASO 4 DE 4 · REQUERIDO", "Sin catálogo", "Client ID: [_]"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := map[string]SetupState{"install": SetupMissing, "key": SetupNeedsKey, "catalog": SetupReady}[tc.state]
			model := setupGuidedModel(t, state, tc.language)
			model, _ = model.Update(tea.WindowSizeMsg{Width: 108, Height: 23})
			view := plainSetupView(model)
			expectSetupBounds(t, view, 108, 23)
			expectSetupText(t, view, tc.current, tc.count)
			for _, part := range tc.task {
				expectSetupText(t, view, part)
			}
			expectGuidedNavigator(t, view, 108)
			expectNoDuplicateOrientation(t, view)
			t.Logf("\n%s", view)
		})
	}
}

// TestSetupGuidedNavigatorAlwaysFourRequiredSteps fija el contrato de S5: el
// navegador muestra siempre los cuatro pasos requeridos, con «Requerido n/4»
// como única cuenta, en el reparto y en el resumen estrecho.
func TestSetupGuidedNavigatorAlwaysFourRequiredSteps(t *testing.T) {
	for _, tc := range []struct {
		name, language, summary string
		rows                    []string
	}{
		{"split-en", "en", "Required 2/4",
			[]string{"✓ Install", "✓ Key", "▸ Pair", "○ Catalog"}},
		{"split-es", "es", "Requerido 2/4",
			[]string{"✓ Instalar", "✓ Clave", "▸ Vincular", "○ Catálogo"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := setupGuidedModel(t, SetupAwaitPairing, tc.language)
			model, _ = model.Update(tea.WindowSizeMsg{Width: 108, Height: 23})
			view := plainSetupView(model)
			expectSetupBounds(t, view, 108, 23)
			expectSetupText(t, view, tc.summary)
			expectSetupText(t, view, tc.rows...)
			for _, banned := range []string{"OPTIONAL", "OPCIONAL", "Optional", "Opcional", "F4"} {
				if strings.Contains(view, banned) {
					t.Fatalf("split navigator kept %q:\n%s", banned, view)
				}
			}
			expectGuidedNavigator(t, view, 108)

			model, _ = model.Update(tea.WindowSizeMsg{Width: 64, Height: 22})
			view = plainSetupView(model)
			expectSetupBounds(t, view, 64, 22)
			expectSetupText(t, view, tc.summary)
			for _, banned := range []string{"OPTIONAL", "OPCIONAL", "Optional", "Opcional", "F4"} {
				if strings.Contains(view, banned) {
					t.Fatalf("narrow summary kept %q:\n%s", banned, view)
				}
			}
			expectNoGuidedChrome(t, view)
		})
	}
}

func TestSetupGuidedNarrowKeepsOneOrientationLine(t *testing.T) {
	for _, tc := range []struct {
		name, language, state, summary string
		body                           []string
	}{
		{"key-en", "en", "key", "Required 1/4 · now: Key",
			[]string{"Soloist key", "Waiting for key", "Key:", "Continue"}},
		{"key-es", "es", "key", "Requerido 1/4 · ahora: Clave",
			[]string{"Clave de Soloist", "Esperando la clave", "Clave:", "Continuar"}},
		{"pair-en", "en", "pair", "Required 2/4 · now: Pair",
			[]string{"Pair with Spotify", "Waiting for pairing", "On the same network"}},
		{"pair-es", "es", "pair", "Requerido 2/4 · ahora: Vincular",
			[]string{"Emparejar con Spotify", "Esperando el emparejamiento", "En la misma red"}},
		{"catalog-en", "en", "catalog", "Required 3/4 · now: Catalog (required)",
			[]string{"Spotify catalog", "Client ID: [_]"}},
		{"catalog-es", "es", "catalog", "Requerido 3/4 · ahora: Catálogo (requerido)",
			[]string{"Catálogo de Spotify", "Client ID: [_]"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := map[string]SetupState{"key": SetupNeedsKey, "pair": SetupAwaitPairing, "catalog": SetupReady}[tc.state]
			model := setupGuidedModel(t, state, tc.language)
			model, _ = model.Update(tea.WindowSizeMsg{Width: 64, Height: 22})
			view := plainSetupView(model)
			expectSetupBounds(t, view, 64, 22)
			expectSetupText(t, view, tc.summary)
			for _, part := range tc.body {
				expectSetupText(t, view, part)
			}
			expectNoGuidedChrome(t, view)
			// El resumen ocupa exactamente una fila: no hay una segunda
			// orientación ni una lista lateral escalada.
			summaryRows := 0
			for _, line := range strings.Split(ansi.Strip(view), "\n") {
				if strings.Contains(line, tc.summary) {
					summaryRows++
				}
			}
			if summaryRows != 1 {
				t.Fatalf("orientation summary occupies %d rows, want one:\n%s", summaryRows, view)
			}
			t.Logf("\n%s", view)
		})
	}
}

func TestSetupGuidedTinyKeepsExistingEssentials(t *testing.T) {
	model := setupGuidedModel(t, SetupNeedsKey, "en")
	model, _ = model.Update(tea.WindowSizeMsg{Width: 40, Height: 16})
	view := plainSetupView(model)
	expectSetupBounds(t, view, 40, 16)
	expectSetupText(t, view, "Welcome to Pulso", "[ SETUP ]", "Soloist key", "Waiting for key", "Key:", "Enter: start", "Quit: Esc")
	expectNoNavigator(t, view)

	model = setupGuidedModel(t, SetupAwaitPairing, "es")
	model, _ = model.Update(tea.WindowSizeMsg{Width: 25, Height: 8})
	view = plainSetupView(model)
	expectSetupBounds(t, view, 25, 8)
	expectSetupText(t, setupFlat(view), "Esperando el emparejamiento")
	expectSetupText(t, view, "Salir: Esc")
	expectNoNavigator(t, view)
	t.Logf("\n%s", view)
}

func TestSetupGuidedBreakpoints(t *testing.T) {
	for _, tc := range []struct {
		name          string
		width, height int
		split, narrow bool
	}{
		{"wide artboard", 108, 23, true, false},
		{"split minimum", 95, 22, true, false},
		{"below split width", 94, 27, false, true},
		{"below split height", 108, 21, false, false},
		{"narrow artboard", 64, 22, false, true},
		{"narrow default", 80, 24, false, true},
		{"narrow minimum", 60, 22, false, true},
		{"tiny", 40, 16, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := setupGuidedModel(t, SetupAwaitPairing, "en")
			model, _ = model.Update(tea.WindowSizeMsg{Width: tc.width, Height: tc.height})
			view := plainSetupView(model)
			expectSetupBounds(t, view, tc.width, tc.height)
			if got := strings.Contains(view, "This session's path"); got != tc.split {
				t.Fatalf("%dx%d split navigator = %v, want %v:\n%s", tc.width, tc.height, got, tc.split, view)
			}
			if got := strings.Contains(view, "Required 2/4 · now: Pair"); got != tc.narrow {
				t.Fatalf("%dx%d narrow summary = %v, want %v:\n%s", tc.width, tc.height, got, tc.narrow, view)
			}
			if tc.split {
				expectGuidedNavigator(t, view, tc.width)
			}
			if !tc.split && !tc.narrow {
				expectSetupText(t, view, "Welcome to Pulso", "[ SETUP ]")
				expectNoNavigator(t, view)
			}
			t.Logf("\n%s", view)
		})
	}
}

func TestSetupGuidedInstallKeepsExplanationsAndTarget(t *testing.T) {
	model := setupInstallModel(t, SetupService{
		Inspect:       func(context.Context) (SetupState, error) { return SetupMissing, nil },
		InstallTarget: func() (string, error) { return setupInstallTarget, nil },
		Install:       func(context.Context) error { return nil },
	}, preferences{})
	model, _ = model.Update(tea.WindowSizeMsg{Width: 108, Height: 23})
	view := plainSetupView(model)
	expectSetupBounds(t, view, 108, 23)
	expectSetupText(t, setupGuidedFlat(view), "Install Soloist", "Pulso needs Soloist to play audio through the official Spotify client.",
		"Source: official Spotify build", "Permissions: user folder only", "No administrator rights are needed and PATH is not modified.",
		"Target: "+setupInstallTarget)
	expectSetupText(t, view, "Quit: Esc")
	expectSetupAction(t, view, "Install Soloist", "Enter / Y")
	expectSetupText(t, view, "Required 0/4")
	for _, banned := range []string{"OPTIONAL", "Optional 1", "optional: catalog", "OPCIONAL", "Opcional"} {
		if strings.Contains(view, banned) {
			t.Fatalf("install without an authorization hook invented %q:\n%s", banned, view)
		}
	}
	if line := setupGuidedLine(t, view, "▸ Install"); !strings.Contains(line, "now") {
		t.Fatalf("install row = %q, want current:\n%s", line, view)
	}
	expectGuidedNavigator(t, view, 108)
	expectNoDuplicateOrientation(t, view)

	model, _ = model.Update(tea.WindowSizeMsg{Width: 64, Height: 22})
	view = plainSetupView(model)
	expectSetupBounds(t, view, 64, 22)
	expectSetupText(t, view, "Required 0/4 · now: Install")
	if strings.Contains(view, "optional:") || strings.Contains(view, "OPTIONAL") || strings.Contains(view, "opcional:") {
		t.Fatalf("narrow install invented an optional step:\n%s", view)
	}
	expectSetupText(t, setupFlat(view), "Pulso needs Soloist to play audio through the official Spotify client.",
		"Source: official Spotify build", "Permissions: user folder only", "No administrator rights are needed and PATH is not modified.",
		"Target: "+setupInstallTarget, "Quit: Esc")
	expectSetupAction(t, view, "Install Soloist", "Enter / Y")
	expectNoGuidedChrome(t, view)
	t.Logf("\n%s", view)
}

func TestSetupGuidedInstallFailureKeepsRecoveryVisible(t *testing.T) {
	model := setupInstallFailure(t, func() (string, error) { return setupInstallTarget, nil }, preferences{},
		context.DeadlineExceeded)
	model, _ = model.Update(tea.WindowSizeMsg{Width: 64, Height: 22})
	view := plainSetupView(model)
	expectSetupBounds(t, view, 64, 22)
	flat := setupFlat(view)
	expectSetupText(t, flat, "Installation failed", "Soloist download timed out.", "Check your connection and retry.",
		"Install Soloist manually from the official Spotify downloads", "Put the executable on your PATH",
		"c: recheck", "Quit: Esc")
	expectSetupAction(t, view, "Retry installation", "r")
	expectSetupText(t, view, "Required 0/4 · now: Install")
	if !strings.Contains(strings.Join(strings.Fields(view), ""), "https://developer.spotify.com") {
		t.Fatalf("guided failure dropped the official downloads link:\n%s", view)
	}
	expectNoGuidedChrome(t, view)
	t.Logf("\n%s", view)
}

func TestSetupGuidedInstallingShowsTruthfulState(t *testing.T) {
	model := setupInstallModel(t, SetupService{
		Inspect:       func(context.Context) (SetupState, error) { return SetupMissing, nil },
		InstallTarget: func() (string, error) { return setupInstallTarget, nil },
		Install:       func(context.Context) error { return nil },
	}, preferences{})
	model, _ = model.Update(tea.WindowSizeMsg{Width: 64, Height: 22})
	model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("install did not wait for its command")
	}
	view := plainSetupView(model)
	expectSetupBounds(t, view, 64, 22)
	expectSetupText(t, setupFlat(view), "Installing Soloist", "Working",
		"Downloading the official Spotify build and installing it in your user folder.",
		"Target: "+setupInstallTarget, "Quit: Esc")
	if strings.Contains(view, "%") || strings.Contains(view, "retry") {
		t.Fatalf("working state fabricated progress or offered a retry:\n%s", view)
	}
	expectNoGuidedChrome(t, view)
	t.Logf("\n%s", view)
}

// setupGuidedPlan produce un plan válido y largo: cada comando ocupa una fila
// en el ancho completo de la terminal, pero dos en el ancho real de la tarea.
func setupGuidedPlan() PairingDiagnosis {
	commands := make([]firewall.Command, 0, 8)
	for i := 0; i < 8; i++ {
		commands = append(commands, firewall.Command{Argv: []string{"sudo", "ufw", "allow", strings.Repeat("x", 80)}})
	}
	return PairingDiagnosis{
		Network: netcheck.Report{LAN: netip.MustParseAddr("192.168.1.120")},
		Firewall: firewall.Plan{
			Backend: firewall.BackendUFW,
			Findings: []firewall.Finding{
				{Kind: firewall.Active, Backend: firewall.BackendUFW},
				{Kind: firewall.ServiceMissing, Backend: firewall.BackendUFW},
			},
			Commands: commands,
		},
	}
}

func TestSetupGuidedApplyGateUsesTaskSpace(t *testing.T) {
	applied := 0
	model := NewSetupModel(t.Context(), setupDiagnosisService(
		func(context.Context) (PairingDiagnosis, error) { return setupGuidedPlan(), nil },
		func([]string) tea.Cmd {
			applied++
			return func() tea.Msg { return SetupApplyResult{} }
		}))
	model = completeSetup(t, model, model.Init())
	model, _ = model.Update(tea.WindowSizeMsg{Width: 108, Height: 34})
	model, _ = model.Update(setupRunes("d"))
	view := plainSetupView(model)
	expectSetupBounds(t, view, 108, 34)
	expectSetupText(t, view, "a: apply rules", "CAUSE", "COMMANDS")
	expectGuidedNavigator(t, view, 108)

	model, _ = model.Update(setupRunes("a"))
	expectSetupText(t, plainSetupView(model), "a: confirm · any other key cancels")

	// El alto real de la tarea ya no admite el aviso completo aunque el ancho
	// original de la terminal siga siendo 108: la confirmación se invalida.
	model, _ = model.Update(tea.WindowSizeMsg{Width: 108, Height: 23})
	view = plainSetupView(model)
	expectSetupBounds(t, view, 108, 23)
	expectSetupText(t, setupFlat(view), "Enlarge the window to review and apply the rules.")
	for _, banned := range []string{"a: apply rules", "a: confirm"} {
		if strings.Contains(view, banned) {
			t.Fatalf("task space kept %q without a complete preview:\n%s", banned, view)
		}
	}
	for _, key := range []tea.KeyPressMsg{setupRunes("a"), setupRunes("a"), setupRunes("A"), setupRunes("A")} {
		var cmd tea.Cmd
		model, cmd = model.Update(key)
		if cmd != nil || applied != 0 {
			t.Fatalf("key %v executed %d commands without a complete preview", key, applied)
		}
	}

	model, _ = model.Update(tea.WindowSizeMsg{Width: 108, Height: 34})
	expectSetupText(t, plainSetupView(model), "a: apply rules", "CAUSE", "COMMANDS")
	model, _ = model.Update(setupRunes("a"))
	expectSetupText(t, plainSetupView(model), "a: confirm · any other key cancels")
	if applied != 0 {
		t.Fatalf("arming executed %d commands", applied)
	}
	t.Logf("\n%s", view)
}

func TestSetupGuidedCatalogLinkUsesTaskSpace(t *testing.T) {
	catalogTestStore(t)
	link := "https://accounts.spotify.com/authorize?client_id=0123456789abcdef0123456789abcdef&state=" + strings.Repeat("y", 1500-len("https://accounts.spotify.com/authorize?client_id=0123456789abcdef0123456789abcdef&state="))
	model := catalogPendingModel(t, link, preferences{})
	model, _ = model.Update(tea.WindowSizeMsg{Width: 108, Height: 23})
	view := plainSetupView(model)
	expectSetupBounds(t, view, 108, 23)
	expectSetupText(t, setupGuidedFlat(view), "Enlarge the terminal to see the authorization link.")
	expectSetupText(t, view, "e: edit Client ID", "Quit: Esc")
	for _, banned := range []string{"F4", "s: skip", "Continue without catalog", "optional", "OPTIONAL"} {
		if strings.Contains(view, banned) {
			t.Fatalf("pending catalog kept the skip with %q:\n%s", banned, view)
		}
	}
	if strings.Contains(setupFlat(view), "https://") {
		t.Fatalf("task space promised a link it cannot show whole:\n%s", view)
	}
	expectNoDuplicateOrientation(t, view)

	model, _ = model.Update(tea.WindowSizeMsg{Width: 108, Height: 40})
	view = plainSetupView(model)
	expectSetupBounds(t, view, 108, 40)
	expectSetupText(t, setupGuidedFlat(view), "If the browser did not open, use this exact link", "Join the rows without spaces or line breaks:")
	if !strings.Contains(setupGuidedTask(view), link) {
		t.Fatalf("the complete authorization link is not inside the task area:\n%s", view)
	}
	t.Logf("\n%s", view)
}

// setupGuidedTask une el contenido visible de la región de tarea, sin el
// navegador ni el pie, para comprobar que un enlace largo cabe entero ahí.
func setupTaskText(view string) string {
	if task := setupGuidedTask(view); task != "" {
		return task
	}
	return strings.Join(strings.Fields(view), "")
}

func setupGuidedFlat(view string) string {
	return setupFlat(strings.Join(setupGuidedTaskRows(view), "\n"))
}

func setupGuidedTaskRows(view string) []string {
	var task []string
	for _, line := range strings.Split(ansi.Strip(view), "\n") {
		index := strings.Index(line, "│ ")
		if index < 0 {
			continue
		}
		task = append(task, strings.TrimSpace(line[index+len("│ "):]))
	}
	return task
}

func setupGuidedTask(view string) string {
	var task []string
	for _, line := range strings.Split(ansi.Strip(view), "\n") {
		index := strings.Index(line, "│ ")
		if index < 0 {
			continue
		}
		task = append(task, strings.TrimSpace(line[index+len("│ "):]))
	}
	return strings.Join(task, "")
}

func TestSetupGuidedReinspectionDoesNotClaimReady(t *testing.T) {
	for _, tc := range []struct {
		language, summary, heading, working, ready, failedSummary, failedAction string
	}{
		{"en", "Required 1/4 · checking", "Checking Soloist", "Working", "ready", "Required 1/4 · retry needed", "Could not check Soloist"},
		{"es", "Requerido 1/4 · comprobando", "Comprobando Soloist", "Trabajando", "listo", "Requerido 1/4 · reintento necesario", "No se pudo comprobar Soloist"},
	} {
		t.Run(tc.language, func(t *testing.T) {
			model := NewSetupModelWithPreferences(t.Context(), SetupService{
				Inspect: func(context.Context) (SetupState, error) { return SetupNeedsKey, nil },
				Start:   func(context.Context, string) error { return nil },
				Authorize: func(context.Context, string, func(string)) (CatalogAPI, error) {
					return nil, nil
				},
			}, preferences{Language: tc.language}, nil)
			model, _ = runSetupCmd(t, model, model.Init())
			model, _ = model.Update(setupRunes("spak_fixture"))
			model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			if cmd == nil {
				t.Fatal("submitting a key should start Soloist")
			}
			// El resultado correcto programa la reinspección; no la ejecutamos:
			// la pantalla debe seguir siendo honesta mientras está pendiente.
			model, _ = model.Update(cmd())
			model, _ = model.Update(tea.WindowSizeMsg{Width: 64, Height: 22})
			view := plainSetupView(model)
			expectSetupBounds(t, view, 64, 22)
			expectSetupText(t, view, tc.summary, tc.heading, tc.working)
			if strings.Contains(view, tc.ready) {
				t.Fatalf("pending reinspection claimed %q:\n%s", tc.ready, view)
			}
			model, _ = model.Update(setupInspection{err: context.DeadlineExceeded})
			view = plainSetupView(model)
			expectSetupBounds(t, view, 64, 22)
			expectSetupText(t, view, tc.failedSummary, tc.failedAction)
			if strings.Contains(view, tc.ready) {
				t.Fatalf("failed reinspection claimed %q:\n%s", tc.ready, view)
			}
		})
	}
}

func TestSetupGuidedCatalogStatesHaveDistinctSummaries(t *testing.T) {
	catalogTestStore(t)
	const stored = "0123456789abcdef0123456789abcdef"
	for _, tc := range []struct {
		language, required, pending, retry, waiting, entryStatus, failedStatus string
	}{
		{"en", "Required 3/4 · now: Catalog (required)", "Catalog (pending)", "Catalog (retry needed)",
			"Waiting for Spotify authorization", "Waiting for the Client ID", "Retry needed"},
		{"es", "Requerido 3/4 · ahora: Catálogo (requerido)", "Catálogo (pendiente)",
			"Catálogo (reintento necesario)", "Esperando autorización de Spotify", "Esperando el Client ID", "Reintento necesario"},
	} {
		t.Run(tc.language, func(t *testing.T) {
			entry := NewSetupModelWithPreferences(t.Context(), SetupService{
				Inspect: func(context.Context) (SetupState, error) { return SetupReady, nil },
				Authorize: func(context.Context, string, func(string)) (CatalogAPI, error) {
					return nil, nil
				},
			}, preferences{Language: tc.language}, nil)
			entry, _ = runSetupCmd(t, entry, entry.Init())
			entry, _ = entry.Update(tea.WindowSizeMsg{Width: 64, Height: 22})
			expectSetupText(t, plainSetupView(entry), tc.required, tc.entryStatus)

			pending := NewSetupModelWithPreferences(t.Context(), SetupService{
				Inspect:  func(context.Context) (SetupState, error) { return SetupReady, nil },
				ClientID: stored,
				Authorize: func(context.Context, string, func(string)) (CatalogAPI, error) {
					return nil, nil
				},
			}, preferences{Language: tc.language}, nil)
			pending, _ = runSetupCmd(t, pending, pending.Init())
			pending, cmd := pending.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			if cmd == nil {
				t.Fatal("confirming a Client ID should start authorization")
			}
			pending, _ = pending.Update(tea.WindowSizeMsg{Width: 64, Height: 22})
			expectSetupText(t, plainSetupView(pending), tc.pending, tc.waiting)
			if strings.Contains(plainSetupView(pending), tc.retry) {
				t.Fatalf("pending catalog claimed a retry:\n%s", plainSetupView(pending))
			}

			failed := NewSetupModelWithPreferences(t.Context(), SetupService{
				Inspect:  func(context.Context) (SetupState, error) { return SetupReady, nil },
				ClientID: stored,
				Authorize: func(context.Context, string, func(string)) (CatalogAPI, error) {
					return nil, context.DeadlineExceeded
				},
			}, preferences{Language: tc.language}, nil)
			failed, _ = runSetupCmd(t, failed, failed.Init())
			failed, cmd = failed.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			if cmd == nil {
				t.Fatal("confirming a Client ID should start authorization")
			}
			failed, _ = runSetupCmd(t, failed, cmd)
			failed, _ = failed.Update(tea.WindowSizeMsg{Width: 64, Height: 22})
			expectSetupText(t, plainSetupView(failed), tc.retry, tc.failedStatus)
			for _, pendingWord := range []string{tc.pending, "Catalog (pending)", "Catálogo (pendiente)"} {
				if strings.Contains(plainSetupView(failed), pendingWord) {
					t.Fatalf("failed catalog kept pending state %q:\n%s", pendingWord, plainSetupView(failed))
				}
			}
		})
	}
}

func TestSetupGuidedStandardThemeFocusContrast(t *testing.T) {
	for _, tc := range []struct{ theme, focus, bg string }{
		{"standard", "98;214;238", "17;23;32"},
		{"dark", "96;165;250", "17;23;32"},
		{"light", "29;78;216", "248;250;252"},
	} {
		t.Run(tc.theme, func(t *testing.T) {
			model := setupGuidedThemeModel(t, SetupAwaitPairing, "en", tc.theme)
			for _, size := range []tea.WindowSizeMsg{{Width: 108, Height: 23}, {Width: 64, Height: 22}} {
				model, _ = model.Update(size)
				view := model.View().Content
				want := "\x1b[1;38;2;" + tc.focus + ";48;2;" + tc.bg + "m"
				focus := "▸ Pair"
				if size.Width == 64 {
					focus = "now: Pair"
				}
				label := "Pair"
				if size.Width == 64 {
					label = focus
				}
				for _, pair := range [][2]string{{focus, label}, {"Pair with Spotify", "Pair with Spotify"}} {
					line := setupGuidedRawLine(t, view, pair[0])
					expectSetupText(t, line, want+pair[1])
				}
				assertSetupContrast(t, view, size.Width)
			}
		})
	}
}

var setupRGBSpan = regexp.MustCompile("\x1b\\[(?:1;)?38;2;([0-9]+);([0-9]+);([0-9]+);48;2;([0-9]+);([0-9]+);([0-9]+)m([^\x1b]*)")

func assertSetupContrast(t *testing.T, view string, width int) {
	t.Helper()
	luminance := func(rgb []string) float64 {
		var result float64
		for i, weight := range []float64{0.2126, 0.7152, 0.0722} {
			n, _ := strconv.Atoi(rgb[i])
			c := float64(n) / 255
			if c <= 0.04045 {
				c /= 12.92
			} else {
				c = math.Pow((c+0.055)/1.055, 2.4)
			}
			result += c * weight
		}
		return result
	}
	minimum := math.Inf(1)
	for _, span := range setupRGBSpan.FindAllStringSubmatch(view, -1) {
		// Las reglas decorativas no comunican texto ni estado.
		if strings.Trim(span[7], " ─│┌┐└┘") == "" {
			continue
		}
		a, b := luminance(span[1:4]), luminance(span[4:7])
		ratio := (max(a, b) + 0.05) / (min(a, b) + 0.05)
		minimum = min(minimum, ratio)
		if ratio < 4.5 {
			t.Errorf("%d columns: %q contrast = %.2f, want >= 4.5", width, span[7], ratio)
		}
	}
	if math.IsInf(minimum, 1) {
		t.Fatal("view has no TrueColor text spans")
	}
	t.Logf("%d columns: minimum text contrast %.2f:1", width, minimum)
}

// TestGuidedThemePaletteShared fija la paleta por tema como única fuente de
// las dos escenas guiadas (S2): el asistente deriva todos sus roles de
// guidedThemeColors, así una edición futura no puede volver a separarlos.
func TestGuidedThemePaletteShared(t *testing.T) {
	for _, tc := range []struct {
		theme string
		want  guidedThemePalette
	}{
		{"standard", guidedThemePalette{
			bg: "#111720", text: "#e7eef8", muted: "#98a5b8", dim: "#7b8a9f", line: "#344052",
			accent: "#62d6ee", binding: "#a4ecfa", ink: "#04171f", ok: "#7ed9a0", warn: "#e8c56f", bad: "#ef8f8f"}},
		{"dark", guidedThemePalette{
			bg: "#111720", text: "#e7eef8", muted: "#98a5b8", dim: "#7b8a9f", line: "#344052",
			accent: "#60a5fa", binding: "#bfdbfe", ink: "#101827", ok: "#7ed9a0", warn: "#e8c56f", bad: "#fca5a5"}},
		{"light", guidedThemePalette{
			bg: "#f8fafc", text: "#111827", muted: "#4b5563", dim: "#526276", line: "#94a3b8",
			accent: "#1d4ed8", binding: "#1e40af", ink: "#ffffff", ok: "#166534", warn: "#854d0e", bad: "#b91c1c"}},
	} {
		t.Run(tc.theme, func(t *testing.T) {
			if got := guidedThemeColors(tc.theme); got != tc.want {
				t.Fatalf("guidedThemeColors(%q) = %+v, want %+v", tc.theme, got, tc.want)
			}
			// El asistente consume la misma fuente: sus roles salen de ella
			// sin reinterpretar ningún valor.
			setup := setupModel{preferences: preferences{Language: "en", Theme: tc.theme}}
			p := setup.guidedColors()
			style := func(fg string) guidedStyle { return guidedStyle{fg: fg, bg: tc.want.bg} }
			want := guidedPalette{
				text: style(tc.want.text), muted: style(tc.want.muted), dim: style(tc.want.dim),
				line: style(tc.want.line), focus: style(tc.want.accent).Bold(true),
				key: style(tc.want.binding).Bold(true), ok: style(tc.want.ok),
				warn: style(tc.want.warn), bad: style(tc.want.bad),
				inverse: guidedStyle{fg: tc.want.ink, bg: tc.want.accent},
			}
			if p != want {
				t.Fatalf("guidedColors() = %+v, want %+v", p, want)
			}
		})
	}
}

// TestGuidedFooterIsOneLeftList fija el pie del asistente (T5, S6): una sola
// lista alineada a la izquierda con la acción primero y la tecla después; el
// tema se retira entero cuando no cabe, después el idioma, y ningún elemento
// se recorta nunca.
func TestGuidedFooterIsOneLeftList(t *testing.T) {
	for _, probe := range []struct {
		name     string
		width    int
		language string
		want     string
	}{
		{"108-es", 108, "es", " Salir: Esc | Idioma (Español): F2 | Tema (Estándar): F3"},
		{"108-en", 108, "en", " Quit: Esc | Language (English): F2 | Theme (Standard): F3"},
		// 56 columnas dejan el tema entero justo; con una menos se retira.
		{"56-es", 56, "es", " Salir: Esc | Idioma (Español): F2 | Tema (Estándar): F3"},
		{"55-es", 55, "es", " Salir: Esc | Idioma (Español): F2"},
		{"52-en", 52, "en", " Quit: Esc | Language (English): F2"},
		{"32-es", 32, "es", " Salir: Esc"},
		{"32-en", 32, "en", " Quit: Esc"},
	} {
		t.Run(probe.name, func(t *testing.T) {
			m := &setupModel{preferences: preferences{Language: probe.language, Theme: "standard"}, width: probe.width, height: 22}
			footer := m.guidedFooter()
			if got := lipgloss.Width(ansi.Strip(footer)); got != probe.width {
				t.Fatalf("footer measures %d, want %d: %q", got, probe.width, ansi.Strip(footer))
			}
			if trimmed := strings.TrimRight(ansi.Strip(footer), " "); trimmed != probe.want {
				t.Fatalf("guided footer %q, want %q", trimmed, probe.want)
			}
		})
	}
}
