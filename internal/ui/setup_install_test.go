package ui

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/dcaceresc/pulso/internal/soloist"
)

const (
	setupInstallTarget  = "/home/fixture/soloist"
	setupInstallLabel   = "Enter: download and install Soloist"
	setupInstallLabelES = "Enter: descargar e instalar Soloist"
)

// setupFlat une las filas para comparar párrafos que el ancho reparte.
func setupFlat(view string) string {
	return strings.Join(strings.Fields(view), " ")
}

// setupOfferTail devuelve la última fila de la explicación de la oferta, justo
// antes del atajo: si esa fila no cierra su frase, la pantalla dejó texto a
// medias.
func setupOfferTail(view string) string {
	last := ""
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(line, "Enter:") {
			return strings.TrimSpace(last)
		}
		if strings.TrimSpace(line) != "" {
			last = line
		}
	}
	return ""
}

func setupInstallModel(t *testing.T, service SetupService, p preferences) tea.Model {
	t.Helper()
	if p.Language == "" {
		p.Language = "en"
	}
	model := NewSetupModelWithPreferences(context.Background(), service, p, nil)
	model, cmd := runSetupCmd(t, model, model.Init())
	if cmd != nil {
		t.Fatal("waiting for the install action scheduled extra work")
	}
	return model
}

func setupInstallFailure(t *testing.T, target func() (string, error), p preferences, err error) tea.Model {
	t.Helper()
	model := setupInstallModel(t, SetupService{
		Inspect:       func(context.Context) (SetupState, error) { return SetupMissing, nil },
		InstallTarget: target,
		Install:       func(context.Context) error { return err },
	}, p)
	model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("install offer did not schedule the download")
	}
	model, _ = runSetupCmd(t, model, cmd)
	return model
}

func TestSetupInstallConfirmationShowsPurposeAndScope(t *testing.T) {
	for _, tc := range []struct {
		name                string
		prefs               preferences
		orientation         string
		heading             string
		purpose, scope      string
		path, label, narrow string
	}{
		{
			name:        "english",
			prefs:       preferences{},
			orientation: "Required 0/4 · now: Install",
			heading:     "Install Soloist",
			purpose:     "Pulso needs Soloist to play audio through the official Spotify client.",
			scope:       "No administrator rights are needed and PATH is not modified.",
			path:        "Target: " + setupInstallTarget,
			label:       setupInstallLabel,
			narrow:      "official Spotify",
		},
		{
			name:        "spanish",
			prefs:       preferences{Language: "es"},
			orientation: "Requerido 0/4 · ahora: Instalar",
			heading:     "Instalar Soloist",
			purpose:     "Pulso necesita Soloist para reproducir audio con el cliente oficial de Spotify.",
			scope:       "No necesita permisos de administrador y no modifica el PATH.",
			path:        "Destino: " + setupInstallTarget,
			label:       setupInstallLabelES,
			narrow:      "oficial de Spotify",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			installs := 0
			model := setupInstallModel(t, SetupService{
				Inspect:       func(context.Context) (SetupState, error) { return SetupMissing, nil },
				InstallTarget: func() (string, error) { return setupInstallTarget, nil },
				Install:       func(context.Context) error { installs++; return nil },
			}, tc.prefs)
			if installs != 0 {
				t.Fatal("missing Soloist was downloaded without confirmation")
			}
			view := plainSetupView(model)
			expectSetupBounds(t, view, 80, 24)
			flat := setupFlat(view)
			expectSetupText(t, view, tc.orientation)
			expectSetupText(t, flat, tc.heading, tc.purpose, tc.scope, tc.path)
			expectSetupAction(t, view, tc.heading, "Enter / Y")
			if strings.Contains(view, "Welcome to Pulso") || strings.Contains(view, "Bienvenido a Pulso") || strings.Contains(view, "[ SETUP ]") {
				t.Fatalf("narrow offer duplicated the orientation:\n%s", view)
			}
			for _, obsolete := range []string{"Install it now?", "¿Instalarlo ahora?", "Waiting for confirmation", "Esperando confirmación", "STATUS", "ESTADO"} {
				if strings.Contains(flat, obsolete) {
					t.Fatalf("offer kept obsolete copy %q:\n%s", obsolete, view)
				}
			}
			t.Logf("\n%s", view)
			model, _ = model.Update(tea.WindowSizeMsg{Width: 40, Height: 16})
			view = plainSetupView(model)
			expectSetupBounds(t, view, 40, 16)
			expectSetupText(t, setupFlat(view), tc.heading, tc.purpose, tc.scope, tc.path, tc.narrow, tc.label, ": Esc")
			title := "Welcome to Pulso"
			if tc.prefs.Language == "es" {
				title = "Bienvenido a Pulso"
			}
			expectSetupText(t, view, title)
			if !utf8.ValidString(view) {
				t.Fatalf("narrow render split a character:\n%s", view)
			}
			t.Logf("\n%s", view)
		})
	}
}

func TestSetupInstallTargetIsOmittedWhenUnresolvable(t *testing.T) {
	for _, tc := range []struct {
		name   string
		target func() (string, error)
	}{
		{"no hook", nil},
		{"error", func() (string, error) { return "", errors.New("raw target details") }},
		{"empty", func() (string, error) { return "", nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			installs := 0
			model := setupInstallModel(t, SetupService{
				Inspect:       func(context.Context) (SetupState, error) { return SetupMissing, nil },
				InstallTarget: tc.target,
				Install:       func(context.Context) error { installs++; return nil },
			}, preferences{})
			view := plainSetupView(model)
			expectSetupBounds(t, view, 80, 24)
			expectSetupText(t, setupFlat(view), "Install Soloist", "Pulso needs Soloist")
			expectSetupAction(t, view, "Install Soloist", "Enter / Y")
			if strings.Contains(view, "Target:") || strings.Contains(view, "raw target details") {
				t.Fatalf("unknown target was shown:\n%s", view)
			}
			model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			if cmd == nil || installs != 0 {
				t.Fatal("install action should still be offered without a known target")
			}
		})
	}
}

func TestSetupInstallRequiresAnExplicitKey(t *testing.T) {
	for _, tc := range []struct {
		name        string
		key         tea.Msg
		wantInstall bool
	}{
		{"enter", tea.KeyPressMsg{Code: tea.KeyEnter}, true},
		{"lowercase y", setupRunes("y"), true},
		{"uppercase Y", setupRunes("Y"), true},
		{"pasted y", tea.PasteMsg{Content: "y"}, false},
		{"pasted Y", tea.PasteMsg{Content: "Y"}, false},
		{"word yes", setupRunes("yes"), false},
		{"r on the offer", setupRunes("r"), false},
		{"c on the offer", setupRunes("c"), false},
		{"unrelated", setupRunes("n"), false},
		{"space", setupRunes(" "), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checks, installs := 0, 0
			model := setupInstallModel(t, SetupService{
				Inspect: func(context.Context) (SetupState, error) {
					checks++
					if checks == 1 {
						return SetupMissing, nil
					}
					return SetupNeedsKey, nil
				},
				Install: func(context.Context) error { installs++; return nil },
			}, preferences{})
			model, cmd := model.Update(tc.key)
			if !tc.wantInstall {
				if cmd != nil || installs != 0 {
					t.Fatal("input other than Enter or Y downloaded Soloist")
				}
				expectSetupAction(t, plainSetupView(model), "Install Soloist", "Enter / Y")
				return
			}
			if cmd == nil || installs != 0 {
				t.Fatal("install key did not schedule the download")
			}
			expectSetupText(t, plainSetupView(model), "Installing Soloist")
			model, again := model.Update(tc.key)
			if again != nil {
				t.Fatal("a repeated key started a second download")
			}
			model, cmd = runSetupCmd(t, model, cmd)
			if cmd == nil {
				t.Fatal("a successful install should recheck once")
			}
			model, _ = runSetupCmd(t, model, cmd)
			if checks != 2 || installs != 1 {
				t.Fatalf("checks=%d installs=%d after one explicit install", checks, installs)
			}
			expectSetupText(t, plainSetupView(model), "Key:")
		})
	}
}

func TestSetupInstallFailureUsesRetryAndRecheckKeys(t *testing.T) {
	for _, start := range []struct {
		name string
		key  tea.KeyPressMsg
	}{
		{"enter", tea.KeyPressMsg{Code: tea.KeyEnter}},
		{"Y", setupRunes("Y")},
	} {
		t.Run(start.name, func(t *testing.T) {
			checks, installs := 0, 0
			model := setupInstallModel(t, SetupService{
				Inspect: func(context.Context) (SetupState, error) {
					checks++
					return SetupMissing, nil
				},
				Install: func(context.Context) error {
					installs++
					return fmt.Errorf("raw install details: %w", context.DeadlineExceeded)
				},
			}, preferences{})
			model, cmd := model.Update(start.key)
			if cmd == nil || installs != 0 {
				t.Fatal("offer key did not schedule the first download")
			}
			expectSetupText(t, plainSetupView(model), "Installing Soloist")
			model, repeated := model.Update(start.key)
			if repeated != nil {
				t.Fatal("a repeated offer key started a second download")
			}
			model, _ = runSetupCmd(t, model, cmd)
			if checks != 1 || installs != 1 {
				t.Fatalf("checks=%d installs=%d after the first attempt", checks, installs)
			}
			expectSetupText(t, plainSetupView(model), "Installation failed", "Retry needed")
			for _, ignored := range []tea.Msg{
				tea.KeyPressMsg{Code: tea.KeyEnter},
				setupRunes("y"),
				setupRunes("Y"),
				tea.PasteMsg{Content: "r"},
				tea.PasteMsg{Content: "c"},
				setupRunes("rr"),
				setupRunes("cc"),
				setupRunes("x"),
			} {
				model, cmd = model.Update(ignored)
				if cmd != nil || installs != 1 {
					t.Fatalf("key %v scheduled another download after failure", ignored)
				}
			}
			model, cmd = model.Update(setupRunes("r"))
			if cmd == nil || installs != 1 {
				t.Fatal("r did not schedule exactly one retry")
			}
			expectSetupText(t, plainSetupView(model), "Installing Soloist")
			model, _ = runSetupCmd(t, model, cmd)
			if checks != 1 || installs != 2 {
				t.Fatalf("checks=%d installs=%d after the retry", checks, installs)
			}
			model, cmd = model.Update(setupRunes("c"))
			if cmd == nil || installs != 2 {
				t.Fatal("c did not schedule a recheck")
			}
			model, cmd = runSetupCmd(t, model, cmd)
			if cmd != nil || checks != 2 || installs != 2 {
				t.Fatalf("checks=%d installs=%d after the recheck", checks, installs)
			}
			expectSetupAction(t, plainSetupView(model), "Install Soloist", "Enter / Y")
			model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			if cmd == nil || installs != 2 {
				t.Fatal("a fresh Enter on the new offer did not schedule an install")
			}
		})
	}
}

func TestSetupInstallingShowsTruthfulState(t *testing.T) {
	for _, tc := range []struct {
		name, heading, working, action, narrow, path string
		prefs                                        preferences
	}{
		{
			name:    "english",
			prefs:   preferences{},
			heading: "Installing Soloist",
			working: "Working",
			action:  "Downloading the official Spotify build and installing it in your user folder.",
			narrow:  "Downloading the official Spotify",
			path:    "Target: " + setupInstallTarget,
		},
		{
			name:    "spanish",
			prefs:   preferences{Language: "es"},
			heading: "Instalando Soloist",
			working: "Trabajando",
			action:  "Descargando la compilación oficial de Spotify e instalándola en tu carpeta de usuario.",
			narrow:  "Descargando la compilación oficial",
			path:    "Destino: " + setupInstallTarget,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			installs := 0
			model := setupInstallModel(t, SetupService{
				Inspect:       func(context.Context) (SetupState, error) { return SetupMissing, nil },
				InstallTarget: func() (string, error) { return setupInstallTarget, nil },
				Install:       func(context.Context) error { installs++; return nil },
			}, tc.prefs)
			model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			if cmd == nil || installs != 0 {
				t.Fatal("install did not wait for its command")
			}
			for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 40, Height: 16}} {
				model, _ = model.Update(size)
				view := plainSetupView(model)
				expectSetupBounds(t, view, size.Width, size.Height)
				expectSetupText(t, view, tc.heading, tc.working, tc.path, ": Esc")
				if size.Width == 80 {
					expectSetupText(t, setupFlat(view), tc.action)
				} else {
					expectSetupText(t, setupFlat(view), tc.narrow)
				}
				if strings.Contains(view, "%") || strings.Contains(view, "retry") {
					t.Fatalf("working state fabricated progress or offered a retry:\n%s", view)
				}
				t.Logf("\n%s", view)
			}
		})
	}
}

// setupPulseRow devuelve la fila visible del pulso de instalación, sin las
// secuencias de terminal. Falla cuando la vista no lo dibuja.
func setupPulseRow(t *testing.T, view string) string {
	t.Helper()
	for _, line := range strings.Split(ansi.Strip(view), "\n") {
		if strings.Contains(line, "█") {
			return strings.TrimSpace(line)
		}
	}
	t.Fatalf("la vista no dibuja el pulso de instalación:\n%s", view)
	return ""
}

// setupExpectedPulse reconstruye la pista esperada de un fotograma: la fase del
// pulso es proporcional al ancho, así que la tarea guiada y la columna única
// muestran el mismo punto de la vuelta con el mismo índice (S7).
func setupExpectedPulse(frame, width int) string {
	track := []rune(strings.Repeat("░", width))
	start := frame % installPulseCycle * width / installPulseCycle
	for i := start; i < min(width, start+installPulseLength); i++ {
		track[i] = '█'
	}
	return string(track)
}

// TestSetupInstallingPulseFollowsArtboard fija el formato del artboard para la
// descarga en curso: la barra indeterminada cuelga bajo la línea de estado,
// alineada con la tarea y sin la etiqueta ACTIVIDAD, y no inventa ninguna cifra
// porque el instalador solo devuelve un resultado final (S7).
func TestSetupInstallingPulseFollowsArtboard(t *testing.T) {
	for _, tc := range []struct {
		name, working, quit string
		prefs               preferences
	}{
		{"english", "Working", "Quit: Esc", preferences{}},
		{"spanish", "Trabajando", "Salir: Esc", preferences{Language: "es"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := setupInstallModel(t, SetupService{
				Inspect:       func(context.Context) (SetupState, error) { return SetupMissing, nil },
				InstallTarget: func() (string, error) { return setupInstallTarget, nil },
				Install:       func(context.Context) error { return nil },
			}, tc.prefs)
			model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			if cmd == nil {
				t.Fatal("la oferta de instalación no programó la descarga")
			}
			for _, size := range []tea.WindowSizeMsg{{Width: 108, Height: 23}, {Width: 64, Height: 22}, {Width: 40, Height: 16}} {
				model, _ = model.Update(size)
				// El redimensionado reinicia el pulso: cada talla parte del
				// fotograma 0 y avanza uno con un tick directo, sin esperar el
				// reloj (S7).
				for _, frame := range []struct {
					tick tea.Msg
					log  string
				}{{nil, "fotograma 0"}, {installPulseTick{frame: 0}, "fotograma 1"}} {
					if frame.tick != nil {
						model, _ = model.Update(frame.tick)
					}
					view := plainSetupView(model)
					expectSetupBounds(t, view, size.Width, size.Height)
					expectSetupText(t, view, tc.working, tc.quit)
					for _, banned := range []string{"ACTIVITY", "ACTIVIDAD", "%"} {
						if strings.Contains(view, banned) {
							t.Fatalf("la instalación muestra %q, que el formato ya no usa:\n%s", banned, view)
						}
					}
					rows := strings.Split(ansi.Strip(view), "\n")
					for i, row := range rows {
						if !strings.Contains(row, tc.working) {
							continue
						}
						if i+1 >= len(rows) || !strings.Contains(rows[i+1], "█") {
							t.Fatalf("el pulso no cuelga justo bajo la línea de estado:\n%s", view)
						}
						pulse := strings.TrimSpace(rows[i+1])
						// En el reparto la fila comparte línea con el navegador: el
						// pulso empieza en su primer acento (S7).
						if idx := strings.Index(pulse, "█"); idx >= 0 {
							pulse = pulse[idx:]
						}
						if strings.Trim(pulse, "░█") != "" {
							t.Fatalf("el pulso inventa una medida en lugar de la pista:\n%q", pulse)
						}
						t.Logf("%s %dx%d: fila = %s", frame.log, size.Width, size.Height, strings.TrimSpace(rows[i+1]))
						break
					}
					t.Logf("\n%s", view)
				}
			}
		})
	}
}

// TestSetupInstallPulseAdvancesWrapsAndAgreesAcrossLayouts demuestra que el
// pulso avanza por la pista con fotogramas sucesivos y se envuelve al terminar
// la vuelta, y que la tarea guiada y la columna única muestran la misma fase
// con el mismo índice de fotograma (S7).
func TestSetupInstallPulseAdvancesWrapsAndAgreesAcrossLayouts(t *testing.T) {
	scenes := []struct {
		name  string
		size  tea.WindowSizeMsg
		track int
	}{
		{"tarea guiada", tea.WindowSizeMsg{Width: 64, Height: 22}, 62},
		{"columna única", tea.WindowSizeMsg{Width: 40, Height: 16}, 38},
	}
	models := make([]tea.Model, len(scenes))
	for i, scene := range scenes {
		model := setupInstallModel(t, SetupService{
			Inspect:       func(context.Context) (SetupState, error) { return SetupMissing, nil },
			InstallTarget: func() (string, error) { return setupInstallTarget, nil },
			Install:       func(context.Context) error { return nil },
		}, preferences{})
		model, _ = model.Update(scene.size)
		var cmd tea.Cmd
		model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		if cmd == nil {
			t.Fatalf("%s: la oferta de instalación no programó la descarga", scene.name)
		}
		models[i] = model
	}
	for frame := 0; frame <= installPulseCycle; frame++ {
		for i, scene := range scenes {
			got := setupPulseRow(t, models[i].View().Content)
			want := setupExpectedPulse(frame, scene.track)
			if got != want {
				t.Fatalf("%s, fotograma %d: pulso = %q, quiero %q", scene.name, frame, got, want)
			}
			if frame == installPulseCycle && got != setupExpectedPulse(0, scene.track) {
				t.Fatalf("%s: la vuelta completa no reproduce el fotograma inicial: %q", scene.name, got)
			}
			var armed tea.Cmd
			models[i], armed = models[i].Update(installPulseTick{frame: frame})
			if armed == nil {
				t.Fatalf("%s, fotograma %d: el tick vivo no se rearmó", scene.name, frame)
			}
		}
	}
}

// TestSetupInstallPulseStopsWithInstall demuestra que el tick del pulso solo se
// rearma mientras la instalación sigue en curso: un fotograma vencido, un
// redimensionado, una cancelación, un fallo o una descarga completa dejan la
// cadena sin alimentar (S7).
func TestSetupInstallPulseStopsWithInstall(t *testing.T) {
	installing := func(t *testing.T, install func(context.Context) error) (tea.Model, tea.Cmd) {
		model := setupInstallModel(t, SetupService{
			Inspect:       func(context.Context) (SetupState, error) { return SetupMissing, nil },
			InstallTarget: func() (string, error) { return setupInstallTarget, nil },
			Install:       install,
		}, preferences{})
		model, _ = model.Update(tea.WindowSizeMsg{Width: 64, Height: 22})
		var cmd tea.Cmd
		model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		if cmd == nil {
			t.Fatal("la oferta de instalación no programó la descarga")
		}
		return model, cmd
	}
	t.Run("fotograma vencido", func(t *testing.T) {
		model, _ := installing(t, func(context.Context) error { return nil })
		model, _ = model.Update(installPulseTick{frame: 0})
		before := setupPulseRow(t, plainSetupView(model))
		var cmd tea.Cmd
		model, cmd = model.Update(installPulseTick{frame: 7})
		if cmd != nil || setupPulseRow(t, plainSetupView(model)) != before {
			t.Fatal("un tick vencido avanzó el pulso o se rearmó")
		}
	})
	t.Run("redimensionado", func(t *testing.T) {
		model, _ := installing(t, func(context.Context) error { return nil })
		model, _ = model.Update(installPulseTick{frame: 0})
		model, _ = model.Update(installPulseTick{frame: 1})
		var armed tea.Cmd
		model, armed = model.Update(tea.WindowSizeMsg{Width: 64, Height: 22})
		if armed == nil {
			t.Fatal("el redimensionado no reinició la cadena del pulso")
		}
		if got := setupPulseRow(t, plainSetupView(model)); got != setupExpectedPulse(0, 62) {
			t.Fatalf("el redimensionado no reinició el pulso: %q", got)
		}
		var cmd tea.Cmd
		model, cmd = model.Update(installPulseTick{frame: 2})
		if cmd != nil || setupPulseRow(t, plainSetupView(model)) != setupExpectedPulse(0, 62) {
			t.Fatal("el tick previo al redimensionado siguió alimentando la cadena")
		}
	})
	t.Run("cancelación", func(t *testing.T) {
		model, _ := installing(t, func(context.Context) error { return nil })
		model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
		var cmd tea.Cmd
		model, cmd = model.Update(installPulseTick{frame: 0})
		if cmd != nil || plainSetupView(model) != "" {
			t.Fatal("la cancelación dejó el pulso alimentándose")
		}
	})
	t.Run("fallo", func(t *testing.T) {
		model, install := installing(t, func(context.Context) error { return errors.New("raw install details") })
		model, _ = model.Update(installPulseTick{frame: 0})
		model, _ = runSetupCmd(t, model, install)
		if strings.ContainsAny(plainSetupView(model), "█░") {
			t.Fatalf("el fallo siguió dibujando el pulso:\n%s", plainSetupView(model))
		}
		var cmd tea.Cmd
		model, cmd = model.Update(installPulseTick{frame: 1})
		if cmd != nil {
			t.Fatal("el fallo dejó el tick rearmándose")
		}
	})
	t.Run("completado", func(t *testing.T) {
		model, install := installing(t, func(context.Context) error { return nil })
		model, _ = model.Update(installPulseTick{frame: 0})
		model, _ = runSetupCmd(t, model, install)
		if strings.ContainsAny(plainSetupView(model), "█░") {
			t.Fatalf("la descarga completada siguió dibujando el pulso:\n%s", plainSetupView(model))
		}
		var cmd tea.Cmd
		model, cmd = model.Update(installPulseTick{frame: 1})
		if cmd != nil {
			t.Fatal("la descarga completada dejó el tick rearmándose")
		}
	})
}

// TestSetupActivityIndicatorOnlyWhileInstalling conserva la oferta y el fallo
// sin el pulso: el indicador pertenece a la descarga en curso (S2, S7).
func TestSetupActivityIndicatorOnlyWhileInstalling(t *testing.T) {
	offer := setupInstallModel(t, SetupService{
		Inspect:       func(context.Context) (SetupState, error) { return SetupMissing, nil },
		InstallTarget: func() (string, error) { return setupInstallTarget, nil },
		Install:       func(context.Context) error { return nil },
	}, preferences{})
	offer, _ = offer.Update(tea.WindowSizeMsg{Width: 108, Height: 23})
	if strings.ContainsAny(plainSetupView(offer), "█░") {
		t.Fatalf("la oferta muestra el pulso de instalación:\n%s", plainSetupView(offer))
	}
	failed := setupInstallFailure(t, func() (string, error) { return setupInstallTarget, nil }, preferences{}, errors.New("raw install details"))
	failed, _ = failed.Update(tea.WindowSizeMsg{Width: 108, Height: 23})
	if strings.ContainsAny(plainSetupView(failed), "█░") {
		t.Fatalf("el fallo muestra el pulso de instalación:\n%s", plainSetupView(failed))
	}
}

// TestSetupInstallingEscapeQuitsWithoutClaimingSuccess fija la salida de la
// descarga en curso: Esc cierra el asistente y un resultado que llega después no
// anuncia una instalación completada ni pide la clave (S2).
func TestSetupInstallingEscapeQuitsWithoutClaimingSuccess(t *testing.T) {
	installs, checks := 0, 0
	model := setupInstallModel(t, SetupService{
		Inspect: func(context.Context) (SetupState, error) {
			checks++
			return SetupMissing, nil
		},
		InstallTarget: func() (string, error) { return setupInstallTarget, nil },
		Install:       func(context.Context) error { installs++; return nil },
	}, preferences{})
	model, install := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if install == nil || installs != 0 {
		t.Fatal("la oferta de instalación no programó la descarga")
	}
	model, quit := model.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if quit == nil {
		t.Fatal("Esc no cerró el asistente durante la instalación")
	}
	if _, ok := quit().(tea.QuitMsg); !ok {
		t.Fatal("Esc durante la instalación no pidió salir")
	}
	if view := plainSetupView(model); view != "" {
		t.Fatalf("la pantalla posterior a la salida no está vacía:\n%s", view)
	}
	model, next := model.Update(install())
	if next != nil || checks != 1 || installs != 1 {
		t.Fatalf("tras salir, el resultado programó trabajo: next=%v checks=%d installs=%d", next != nil, checks, installs)
	}
	if view := plainSetupView(model); view != "" {
		t.Fatalf("el resultado posterior a la salida volvió a dibujar el asistente:\n%s", view)
	}
}

func TestSetupInstallFailurePreservesRecoveryCopy(t *testing.T) {
	for _, tc := range []struct {
		name, reason, advice string
		err                  error
	}{
		{"generic", "Automatic install failed.", "", errors.New("raw install details")},
		{"permission", "Cannot write to the install location.", "Fix write access to that folder.", fmt.Errorf("raw install details: %w", fs.ErrPermission)},
		{"timeout", "Soloist download timed out.", "Check your connection and retry.", fmt.Errorf("raw install details: %w", context.DeadlineExceeded)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := setupInstallFailure(t, func() (string, error) { return setupInstallTarget, nil }, preferences{}, tc.err)
			view := plainSetupView(model)
			expectSetupBounds(t, view, 80, 24)
			flat := setupFlat(view)
			expectSetupText(t, flat, "Installation failed", "Retry needed", tc.reason, tc.advice,
				"Install Soloist manually from the official Spotify downloads", "Put the executable on your PATH",
				"Target: "+setupInstallTarget, "c: recheck", "Quit: Esc")
			expectSetupAction(t, view, "Retry installation", "r")
			for _, obsolete := range []string{"Enter: retry install", "r: recheck"} {
				if strings.Contains(flat, obsolete) {
					t.Fatalf("failure kept obsolete key label %q:\n%s", obsolete, view)
				}
			}
			if strings.Contains(view, "raw install details") {
				t.Fatalf("failure view exposed the raw error:\n%s", view)
			}
			if !strings.Contains(strings.Join(strings.Fields(view), ""), soloist.DownloadsURL) {
				t.Fatalf("failure view dropped the official downloads link:\n%s", view)
			}
			t.Logf("\n%s", view)

			model, _ = model.Update(tea.WindowSizeMsg{Width: 40, Height: 16})
			view = plainSetupView(model)
			expectSetupBounds(t, view, 40, 16)
			flat = setupFlat(view)
			expectSetupText(t, flat, "Installation failed", tc.reason, "Install Soloist manually", "PATH",
				"Target:", "r: retry install", "c: recheck", ": Esc")
			if !strings.Contains(strings.Join(strings.Fields(view), ""), soloist.DownloadsURL) {
				t.Fatalf("compact failure dropped the whole official downloads link:\n%s", view)
			}
			t.Logf("\n%s", view)
		})
	}
}

func TestSetupInstallCompactFailureKeepsReasonAndSafeExit(t *testing.T) {
	for _, tc := range []struct {
		name            string
		prefs           preferences
		width, height   int
		heading, status string
		reason          string
		retry, recheck  string
		quit            string
	}{
		{"30x10 english", preferences{}, 30, 10, "Installation failed", "Retry needed", "Soloist download timed out.", "r: retry install", "c: recheck", "Quit: Esc"},
		{"30x10 spanish", preferences{Language: "es"}, 30, 10, "La instalación falló", "Reintento necesario", "Se agotó el tiempo de descarga de Soloist.", "r: reintentar instalación", "c: volver a comprobar", "Salir: Esc"},
		{"40x12 spanish", preferences{Language: "es"}, 40, 12, "La instalación falló", "Reintento necesario", "Se agotó el tiempo de descarga de Soloist.", "r: reintentar instalación", "c: volver a comprobar", "Salir: Esc"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := setupInstallFailure(t, func() (string, error) { return setupInstallTarget, nil }, tc.prefs,
				fmt.Errorf("raw install details: %w", context.DeadlineExceeded))
			model, _ = model.Update(tea.WindowSizeMsg{Width: tc.width, Height: tc.height})
			view := plainSetupView(model)
			expectSetupBounds(t, view, tc.width, tc.height)
			if !utf8.ValidString(view) {
				t.Fatalf("compact render split a character:\n%s", view)
			}
			flat := setupFlat(view)
			expectSetupText(t, flat, tc.heading, tc.status, tc.reason, tc.retry, tc.recheck, tc.quit)
			// El bloque manual es opcional: o aparece entero o no aparece.
			manual := "Install Soloist manually from the official Spotify downloads. Put the executable on your PATH, then recheck."
			manualES := "Instala Soloist manualmente desde las descargas oficiales de Spotify. Coloca el ejecutable en tu PATH y vuelve a comprobar."
			if strings.Contains(flat, "Install Soloist manually") || strings.Contains(flat, "Instala Soloist manualmente") {
				if !strings.Contains(flat, manual) && !strings.Contains(flat, manualES) {
					t.Fatalf("compact failure clipped the manual block instead of omitting it:\n%s", view)
				}
			}
			joined := strings.Join(strings.Fields(view), "")
			if strings.Contains(joined, soloist.DownloadsURL) {
				t.Fatalf("compact failure should omit the downloads link, not fit it:\n%s", view)
			}
			if strings.Contains(joined, "https://") {
				t.Fatalf("compact failure clipped the downloads link:\n%s", view)
			}
			t.Logf("\n%s", view)
		})
	}
}

// TestSetupInstallCompactOfferKeepsCompleteCopy: la oferta completa se
// conserva donde cabe y, cuando el terminal se encoge, se sustituye por una
// versión breve y entera —motivo, descarga desde Spotify para este usuario,
// acción y salida—, nunca por una frase cortada (S1).
func TestSetupInstallCompactOfferKeepsCompleteCopy(t *testing.T) {
	for _, tc := range []struct {
		name, heading  string
		prefs          preferences
		purpose, scope string
		why, source    string
		label, exit    string
		target         string
	}{
		{
			name:    "english",
			prefs:   preferences{},
			heading: "Install Soloist",
			purpose: "Pulso needs Soloist to play audio through the official Spotify client.",
			scope:   "No administrator rights are needed and PATH is not modified.",
			why:     "Pulso needs Soloist to play audio.",
			source:  "Enter downloads Soloist from Spotify into your user folder.",
			label:   setupInstallLabel,
			exit:    "Quit: Esc",
			target:  "Target: " + setupInstallTarget,
		},
		{
			name:    "spanish",
			prefs:   preferences{Language: "es"},
			heading: "Instalar Soloist",
			purpose: "Pulso necesita Soloist para reproducir audio con el cliente oficial de Spotify.",
			scope:   "No necesita permisos de administrador y no modifica el PATH.",
			why:     "Pulso necesita Soloist para reproducir audio.",
			source:  "Enter lo descarga de Spotify en tu carpeta de usuario.",
			label:   setupInstallLabelES,
			exit:    "Salir: Esc",
			target:  "Destino: " + setupInstallTarget,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			installs := 0
			model := setupInstallModel(t, SetupService{
				Inspect:       func(context.Context) (SetupState, error) { return SetupMissing, nil },
				InstallTarget: func() (string, error) { return setupInstallTarget, nil },
				Install:       func(context.Context) error { installs++; return nil },
			}, tc.prefs)
			for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 30, Height: 10}} {
				model, _ = model.Update(size)
				view := plainSetupView(model)
				expectSetupBounds(t, view, size.Width, size.Height)
				if !utf8.ValidString(view) {
					t.Fatalf("render split a character at %dx%d:\n%s", size.Width, size.Height, view)
				}
				flat := setupFlat(view)
				expectSetupText(t, flat, tc.heading, tc.exit)
				if size.Width == 80 {
					expectSetupAction(t, view, tc.heading, "Enter / Y")
					// Mientras el alto alcanza, la oferta conserva todo el detalle.
					expectSetupText(t, flat, tc.purpose, tc.scope, tc.target)
					t.Logf("\n%s", view)
					continue
				}
				// Ya compacta, la oferta dice por qué hace falta Soloist y de
				// dónde sale, sin dejar la frase a medias.
				expectSetupText(t, flat, tc.why, tc.source, tc.label)
				if tail := setupOfferTail(view); !strings.HasSuffix(tail, ".") {
					t.Fatalf("compact offer left a dangling sentence %q:\n%s", tail, view)
				}
				t.Logf("\n%s", view)
			}
			model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			if cmd == nil || installs != 0 {
				t.Fatal("compact offer dropped the install action")
			}
		})
	}
}

// TestSetupInstallTinyOfferAsksToEnlarge: sin alto para explicar la oferta, la
// pantalla pide ampliar en vez de dejar una frase a medias; sin alto ni para el
// aviso, no queda copia parcial (S1).
func TestSetupInstallTinyOfferAsksToEnlarge(t *testing.T) {
	for _, tc := range []struct {
		name, notice string
		prefs        preferences
	}{
		{"english", "Enlarge the window to read the install offer.", preferences{}},
		{"spanish", "Amplía la ventana para leer la oferta de instalación.", preferences{Language: "es"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := setupInstallModel(t, SetupService{
				Inspect:       func(context.Context) (SetupState, error) { return SetupMissing, nil },
				InstallTarget: func() (string, error) { return setupInstallTarget, nil },
				Install:       func(context.Context) error { return nil },
			}, tc.prefs)
			model, _ = model.Update(tea.WindowSizeMsg{Width: 30, Height: 6})
			view := plainSetupView(model)
			expectSetupBounds(t, view, 30, 6)
			expectSetupText(t, setupFlat(view), tc.notice)
			for _, partial := range []string{"Pulso needs Soloist", "Pulso necesita Soloist"} {
				if strings.Contains(setupFlat(view), partial) {
					t.Fatalf("tiny offer kept partial copy %q:\n%s", partial, view)
				}
			}
			t.Logf("\n%s", view)

			model, _ = model.Update(tea.WindowSizeMsg{Width: 30, Height: 5})
			view = plainSetupView(model)
			expectSetupBounds(t, view, 30, 5)
			flat := setupFlat(view)
			for _, banned := range []string{"Pulso needs Soloist", "Pulso necesita Soloist", "Enlarge the window", "Amplía la ventana"} {
				if strings.Contains(flat, banned) {
					t.Fatalf("offer kept %q without room:\n%s", banned, view)
				}
			}
			t.Logf("\n%s", view)
		})
	}
}

func TestSetupInstallTargetPreservesSpacesAndStripsControls(t *testing.T) {
	raw := "/home/fixture/Team  Work/.config/\x1b[31mpulso\u202e/bin/soloist\a"
	clean := "/home/fixture/Team  Work/.config/pulso/bin/soloist"
	model := setupInstallModel(t, SetupService{
		Inspect:       func(context.Context) (SetupState, error) { return SetupMissing, nil },
		InstallTarget: func() (string, error) { return raw, nil },
		Install:       func(context.Context) error { return nil },
	}, preferences{})
	view := plainSetupView(model)
	expectSetupBounds(t, view, 80, 24)
	pathLine := ""
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(line, "Target:") {
			pathLine = line
		}
	}
	if pathLine == "" {
		t.Fatalf("target path was not rendered:\n%s", view)
	}
	if !strings.Contains(pathLine, clean) {
		t.Fatalf("target path lost its literal content %q:\n%s", clean, pathLine)
	}
	if !strings.Contains(pathLine, "Team  Work") {
		t.Fatalf("target path collapsed two literal spaces:\n%q", pathLine)
	}
	for _, r := range pathLine {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			t.Fatalf("target path kept invisible control %U:\n%q", r, pathLine)
		}
	}
	t.Logf("\n%s", view)

	long := "/home/fixture/" + strings.Repeat("very-long-segment/", 8) + "soloist"
	model = setupInstallFailure(t, func() (string, error) { return long, nil }, preferences{},
		fmt.Errorf("raw install details: %w", context.DeadlineExceeded))
	model, _ = model.Update(tea.WindowSizeMsg{Width: 30, Height: 10})
	view = plainSetupView(model)
	expectSetupBounds(t, view, 30, 10)
	expectSetupText(t, setupFlat(view), "Soloist download timed out.", "r: retry install", "Quit: Esc")
	if strings.Contains(view, "Target:") || strings.Contains(view, "very-long-segment") {
		t.Fatalf("compact failure clipped a long target instead of omitting it:\n%s", view)
	}
}
