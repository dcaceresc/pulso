package ui

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// Estas capturas se pueden ejecutar en la base y en el candidato: solo usan
// servicios falsos y los mismos mensajes públicos del modelo del asistente.
func TestSetupPreservedNativeFrames(t *testing.T) {
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
	catalogTestStore(t)
	capture := func(scene string, model tea.Model, width, height int, marker string) {
		t.Helper()
		view := model.View()
		expectSetupBounds(t, view, width, height)
		if !strings.Contains(view, marker) {
			t.Fatalf("%s lost %q", scene, marker)
		}
		t.Logf("native-differential %s=%q", scene, view)
	}
	for _, language := range []string{"en", "es"} {
		localized := func(en, es string) string {
			if language == "es" {
				return es
			}
			return en
		}
		for _, tc := range []struct {
			scene string
			state SetupState
		}{
			{"automatic", SetupReady}, {"offer", SetupMissing}, {"key", SetupNeedsKey},
			{"pairing", SetupAwaitPairing}, {"catalog", SetupReady},
		} {
			service := SetupService{
				Inspect:       func(context.Context) (SetupState, error) { return tc.state, nil },
				Install:       func(context.Context) error { return context.DeadlineExceeded },
				InstallTarget: func() (string, error) { return setupInstallTarget, nil },
				Player:        func(int, int) tea.Model { return setupTestPlayer{} },
			}
			if tc.scene == "catalog" {
				service.ClientID = "0123456789abcdef0123456789abcdef"
				service.Authorize = func(_ context.Context, _ string, fallback func(string)) (CatalogAPI, error) {
					fallback("https://example.invalid/authorize?state=fixture")
					return nil, context.DeadlineExceeded
				}
			}
			if tc.scene == "pairing" {
				service.Diagnose = func(context.Context) (PairingDiagnosis, error) { return setupDiagnosisFixture(), nil }
			}
			model := NewSetupModelWithPreferences(t.Context(), service, preferences{Language: language}, nil)
			scene := language + "/" + tc.scene
			if tc.scene == "automatic" {
				model, _ = model.Update(tea.WindowSizeMsg{Width: 108, Height: 23})
				capture(scene, model, 108, 23, "▂▅█▅▂")
				model, cmd := runSetupCmd(t, model, model.Init())
				capture(scene+"/player", model, 108, 23, "Now Playing")
				if cmd == nil || cmd() != "player initialized" {
					t.Fatal("automatic player handoff did not initialize directly")
				}
				continue
			}
			model, _ = model.Update(tea.WindowSizeMsg{Width: 40, Height: 16})
			model = completeSetup(t, model, model.Init())
			exit := localized("Quit: Esc", "Salir: Esc")
			if tc.scene == "key" {
				model, _ = model.Update(setupRunes("masked-fixture"))
			}
			capture(scene, model, 40, 16, exit)
			enter := tea.KeyMsg{Type: tea.KeyEnter}
			switch tc.scene {
			case "offer":
				model, cmd := model.Update(enter)
				model, _ = runSetupCmd(t, model, cmd)
				capture(scene+"/failed", model, 40, 16, localized("r: retry install", "r: reintentar instalación"))
			case "pairing":
				model, _ = model.Update(setupRunes("d"))
				capture(scene+"/detail", model, 40, 16, localized("Pairing diagnosis", "Diagnóstico del emparejamiento"))
			case "catalog":
				model, cmd := model.Update(enter)
				model, cmd = runSetupCmd(t, model, cmd)
				capture(scene+"/pending", model, 40, 16, exit)
				model, _ = runSetupCmd(t, model, cmd)
				capture(scene+"/failed", model, 40, 16, exit)
			}
		}
	}
}
