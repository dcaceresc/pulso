package ui

import (
	"context"
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestSetupGuidedArtboard(t *testing.T) {
	catalogTestStore(t)
	const link = "https://example.invalid/authorize?fixture=one%20two&state=a%2Bb"
	for _, size := range []tea.WindowSizeMsg{{Width: 108, Height: 23}, {Width: 64, Height: 22}} {
		for _, scene := range []string{"install", "failure", "key", "pairing", "diagnosis", "catalog", "catalog-saved", "pending"} {
			t.Run(fmt.Sprintf("%dx%d/%s", size.Width, size.Height, scene), func(t *testing.T) {
				state := map[string]SetupState{"key": SetupNeedsKey, "pairing": SetupAwaitPairing, "diagnosis": SetupAwaitPairing, "catalog": SetupReady, "catalog-saved": SetupReady, "pending": SetupReady}[scene]
				service := SetupService{
					Inspect:       func(context.Context) (SetupState, error) { return state, nil },
					InstallTarget: func() (string, error) { return setupInstallTarget, nil },
					Install:       func(context.Context) error { return context.DeadlineExceeded },
					Watch: func(ctx context.Context, watch func(string) bool) error {
						watch("fixture-device")
						<-ctx.Done()
						return ctx.Err()
					},
					Authorize: func(_ context.Context, _ string, fallback func(string)) (CatalogAPI, error) {
						fallback(link)
						return nil, context.DeadlineExceeded
					},
					Player: func(int, int) tea.Model { return setupTestPlayer{} },
				}
				if scene == "catalog-saved" || scene == "pending" {
					service.ClientID = "0123456789abcdef0123456789abcdef"
				}
				if scene == "diagnosis" {
					service.Diagnose = func(context.Context) (PairingDiagnosis, error) { return setupDiagnosisFixture(), nil }
					service.Apply = func([]string) tea.Cmd { t.Error("preview executed a command"); return nil }
				}
				model := NewSetupModelWithPreferences(t.Context(), service, preferences{Language: "es"}, nil)
				model, _ = model.Update(size)
				model = completeSetup(t, model, model.Init())
				enter := tea.KeyPressMsg{Code: tea.KeyEnter}
				switch scene {
				case "failure":
					var cmd tea.Cmd
					model, cmd = model.Update(enter)
					model = completeSetup(t, model, cmd)
					model, cmd = model.Update(enter)
					if cmd != nil {
						t.Fatal("Enter retried an installation")
					}
				case "key":
					model, _ = model.Update(setupRunes("masked-fixture"))
				case "diagnosis":
					model, _ = model.Update(setupRunes("d"))
				case "pending":
					var cmd tea.Cmd
					model, cmd = model.Update(enter)
					model, _ = runSetupCmd(t, model, cmd)
					model, cmd = model.Update(enter)
					if cmd != nil {
						t.Fatal("Enter restarted a pending authorization")
					}
				}
				view := model.View().Content
				clean := ansi.Strip(view)
				t.Logf("ANSI frame:\n%s", view)
				expectSetupBounds(t, view, size.Width, size.Height)
				rows, raw := strings.Split(clean, "\n"), strings.Split(view, "\n")
				if lipgloss.Width(rows[0]) != size.Width || !strings.HasPrefix(strings.TrimLeft(rows[0], " "), "Pulso") || !strings.HasSuffix(strings.TrimRight(rows[0], " "), "configuración") || !strings.Contains(raw[0], "48;2;98;214;238") {
					t.Errorf("top bar does not match the artboard: %q", raw[0])
				}
				if footer := strings.TrimRight(rows[len(rows)-1], " "); footer != " Salir: Esc | Idioma (Español): F2 | Tema (Estándar): F3" {
					t.Errorf("guided footer %q", footer)
				}
				expectSetupText(t, view, "38;2;231;238;248;48;2;17;23;32", "38;2;123;138;159", "38;2;52;64;82")
				if size.Width == 64 {
					expectSetupText(t, raw[1], "38;2;98;214;238", "38;2;152;165;184")
				} else {
					expectSetupText(t, clean, "Ruta de esta sesión")
				}
				var action, binding string
				switch scene {
				case "install":
					expectSetupText(t, clean, "Paso 1 de 4", "Listo para empezar", "Origen", "Destino", setupInstallTarget, "Permisos", "PATH")
					expectSetupText(t, setupGuidedRawLine(t, view, "Listo para empezar"), "38;2;126;217;160")
					action, binding = "Instalar Soloist", "Enter / Y"
				case "failure":
					expectSetupText(t, view, "38;2;239;143;143")
					expectSetupText(t, clean, "Se agotó el tiempo", "c: volver a comprobar")
					action, binding = "Reintentar instalación", "r"
				case "key":
					expectSetupText(t, clean, "Paso 2 de 4", "[**************]", "oculta en pantalla")
					if strings.Contains(clean, "masked-fixture") {
						t.Error("key was visible")
					}
					action, binding = "Continuar", "Enter"
				case "pairing":
					expectSetupText(t, clean, "Paso 3 de 4", "┌─ DISPOSITIVO", "│ fixture-device")
					action, binding = "Volver a comprobar", "Enter"
				case "diagnosis":
					expectSetupText(t, view, "38;2;232;197;111")
					expectSetupText(t, clean, "No es un paso", "Red local", "Interfaz", "Cambios", "CAUSA", "COMANDOS", "a: aplicar reglas")
					action, binding = "Volver al emparejamiento", "Enter"
				case "catalog":
					expectSetupText(t, clean, "PASO 4 DE 4 · REQUERIDO", "Sin catálogo", "no termina hasta conectar el catálogo", "Client ID: [_]", "Solo se guarda el Client ID público.")
					for _, banned := range []string{"Opcional", "F4", "omitir"} {
						if strings.Contains(clean, banned) {
							t.Errorf("la escena del catálogo mantiene %q", banned)
						}
					}
					action, binding = "Conectar catálogo", "Enter"
				case "catalog-saved":
					expectSetupText(t, clean, "PASO 4 DE 4 · REQUERIDO", "Client ID guardado: 0123…cdef", "e: Editar ID")
					action, binding = "Continuar", "Enter"
				case "pending":
					expectSetupText(t, clean, "Aprobación en el navegador", "PASO 4 DE 4 · REQUERIDO", "e: cambiar Client ID")
					expectSetupText(t, strings.Join(strings.Fields(clean), ""), link)
					for _, banned := range []string{"Opcional", "F4", "Continuar sin catálogo"} {
						if strings.Contains(clean, banned) {
							t.Errorf("la escena pendiente mantiene %q", banned)
						}
					}
				}
				if action != "" {
					actionRow := -1
					for i := 1; i < len(rows)-2; i++ {
						if strings.Contains(rows[i], "▶  "+action) && strings.HasSuffix(strings.TrimSpace(rows[i]), binding) && strings.Contains(raw[i], "38;2;4;23;31;48;2;98;214;238") {
							actionRow = i
							break
						}
					}
					if actionRow < 0 {
						t.Fatalf("missing inverse body action %q with %q", action, binding)
					}
				}
				if scene == "catalog" || scene == "catalog-saved" || scene == "pending" {
					// F4 ya no existe: ninguna tecla abandona el paso requerido.
					before := model.View().Content
					kept, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyF4})
					if kept.View().Content == "Now Playing" || cmd != nil || model.View().Content != before {
						t.Fatal("F4 dejó el paso requerido del catálogo")
					}
				}
			})
		}
	}
}
