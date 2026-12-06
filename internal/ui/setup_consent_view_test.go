package ui

import (
	"context"
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// consentModel entra al detalle del diagnóstico con un ejecutor falso que
// registra cada argv que el asistente decide ejecutar. La indicación de `a` y
// su aceptación deben compartir la misma información de disposición (S2).
func consentModel(t *testing.T, language string) (tea.Model, *[][]string) {
	t.Helper()
	applied := &[][]string{}
	model := NewSetupModelWithPreferences(t.Context(), setupDiagnosisService(
		func(context.Context) (PairingDiagnosis, error) { return setupDiagnosisFixture(), nil },
		func(argv []string) tea.Cmd {
			*applied = append(*applied, append([]string(nil), argv...))
			return func() tea.Msg { return SetupApplyResult{Argv: argv} }
		}), preferences{Language: language}, nil)
	model = completeSetup(t, model, model.Init())
	model, _ = model.Update(setupRunes("d"))
	return model, applied
}

// pressApply pulsa teclas sin ejecutar el comando devuelto e informa si alguna
// programó trabajo.
func pressApply(model tea.Model, keys ...string) (tea.Model, bool) {
	scheduled := false
	for _, key := range keys {
		var cmd tea.Cmd
		model, cmd = model.Update(setupRunes(key))
		if cmd != nil {
			scheduled = true
		}
	}
	return model, scheduled
}

// TestSetupApplyPreviewGatesIncompleteScreens: si el aviso completo —causa,
// todos los argv y la confirmación con su consecuencia— no cabe, la pantalla
// no ofrece `a`, pide ampliar y ninguna pulsación programa trabajo.
func TestSetupApplyPreviewGatesIncompleteScreens(t *testing.T) {
	for _, tc := range []struct {
		name, language            string
		width, height             int
		notice, apply, back, exit string
	}{
		{"english 80x12", "en", 80, 12,
			"Enlarge the window to review and apply the rules.", "a: apply rules", "Enter: back", "Quit: Esc"},
		{"spanish 30x10", "es", 30, 10,
			"Amplía la ventana para revisar y aplicar las reglas.", "a: aplicar reglas", "Enter: volver", "Salir: Esc"},
		{"english 40x10", "en", 40, 10,
			"Enlarge the window to review and apply the rules.", "a: apply rules", "Enter: back", "Quit: Esc"},
		// El aviso de armar cabe, pero el de confirmar con su consecuencia no:
		// `a` se oculta desde el principio en lugar de prometer una confirmación
		// que la pantalla no puede mostrar.
		{"english 45x15", "en", 45, 15,
			"Enlarge the window to review and apply the rules.", "a: apply rules", "Enter: back", "Quit: Esc"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model, applied := consentModel(t, tc.language)
			model, _ = model.Update(tea.WindowSizeMsg{Width: tc.width, Height: tc.height})
			view := model.View().Content
			expectSetupBounds(t, view, tc.width, tc.height)
			expectSetupText(t, setupFlat(view), tc.notice)
			expectSetupText(t, view, tc.back, tc.exit)
			for _, banned := range []string{tc.apply, "a: confirm"} {
				if strings.Contains(view, banned) {
					t.Fatalf("incomplete preview offered %q:\n%s", banned, view)
				}
			}
			// Ni los comandos ni la causa se dibujan a medias: si falta una
			// sección, no aparece su contenido suelto.
			flat := setupFlat(view)
			if strings.Contains(flat, "COMMANDS") != strings.Contains(view, "$ ") {
				t.Fatalf("commands and their section disagree:\n%s", view)
			}
			model, scheduled := pressApply(model, "a", "a")
			if scheduled || len(*applied) != 0 {
				t.Fatalf("a scheduled %d commands without a complete preview", len(*applied))
			}
			if strings.Contains(model.View().Content, "a: confirm") {
				t.Fatalf("confirmation armed without a complete preview:\n%s", model.View().Content)
			}
			model, scheduled = pressApply(model, "A", "A")
			if scheduled || len(*applied) != 0 {
				t.Fatalf("uppercase a scheduled %d commands", len(*applied))
			}
			t.Logf("%dx%d\n%s", tc.width, tc.height, view)
		})
	}
}

// TestSetupApplyPreviewKeepsTwoStepAtFullSize fija el caso completo: el aviso
// entero se ve y `a` sigue exigiendo dos pulsaciones antes de ejecutar.
func TestSetupApplyPreviewKeepsTwoStepAtFullSize(t *testing.T) {
	model, applied := consentModel(t, "en")
	view := model.View().Content
	expectSetupBounds(t, view, 80, 24)
	expectSetupText(t, view, "CAUSE", "COMMANDS",
		"$ sudo ufw allow from 192.168.1.0/24 to any port 5353 proto udp",
		"$ sudo ufw allow from 192.168.1.0/24", "a: apply rules", "Quit: Esc")
	expectSetupAction(t, view, "Back to pairing", "Enter")
	model, scheduled := pressApply(model, "a")
	if scheduled || len(*applied) != 0 {
		t.Fatalf("first a executed %d commands", len(*applied))
	}
	view = model.View().Content
	expectSetupBounds(t, view, 80, 24)
	expectSetupText(t, view, "a: confirm · any other key cancels", "CAUSE", "COMMANDS",
		"$ sudo ufw allow from 192.168.1.0/24 to any port 5353 proto udp")
	want := [][]string{
		{"sudo", "ufw", "allow", "from", "192.168.1.0/24", "to", "any", "port", "5353", "proto", "udp"},
		{"sudo", "ufw", "allow", "from", "192.168.1.0/24"},
	}
	model, cmd := model.Update(setupRunes("a"))
	if cmd == nil || len(*applied) != 1 {
		t.Fatalf("second a scheduled=%v executed=%d", cmd != nil, len(*applied))
	}
	if got := *applied; !reflect.DeepEqual(got[0], want[0]) {
		t.Fatalf("first command = %q, want %q", got[0], want[0])
	}
	model = completeSetup(t, model, cmd)
	if got := *applied; !reflect.DeepEqual(got, want) {
		t.Fatalf("applied = %q, want the unchanged plan %q", got, want)
	}
	t.Logf("\n%s", view)
}

// TestSetupApplyConfirmationInvalidatedByResize: un cambio de tamaño que oculta
// parte del aviso cancela la confirmación pendiente y `a` deja de armar y
// ejecutar; al recuperar el tamaño vuelven los dos pasos.
func TestSetupApplyConfirmationInvalidatedByResize(t *testing.T) {
	model, applied := consentModel(t, "en")
	model, _ = model.Update(setupRunes("a"))
	expectSetupText(t, model.View().Content, "a: confirm · any other key cancels")

	model, _ = model.Update(tea.WindowSizeMsg{Width: 80, Height: 12})
	view := model.View().Content
	expectSetupBounds(t, view, 80, 12)
	expectSetupText(t, setupFlat(view), "Enlarge the window to review and apply the rules.")
	for _, banned := range []string{"a: apply rules", "a: confirm"} {
		if strings.Contains(view, banned) {
			t.Fatalf("resize kept %q on an incomplete preview:\n%s", banned, view)
		}
	}
	model, scheduled := pressApply(model, "a", "a")
	if scheduled || len(*applied) != 0 {
		t.Fatalf("a executed %d commands after the preview was incomplete", len(*applied))
	}

	model, _ = model.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	expectSetupText(t, model.View().Content, "a: apply rules", "CAUSE", "COMMANDS")
	model, scheduled = pressApply(model, "a")
	if scheduled || len(*applied) != 0 {
		t.Fatalf("a after resizing back executed without confirmation: %d", len(*applied))
	}
	expectSetupText(t, model.View().Content, "a: confirm · any other key cancels")
	model, scheduled = pressApply(model, "a")
	if !scheduled || len(*applied) != 1 {
		t.Fatalf("second a after resizing back scheduled=%v executed=%d", scheduled, len(*applied))
	}
	t.Logf("\n%s", view)
}
