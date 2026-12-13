package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

func expectStartupSplash(t *testing.T, view string) {
	t.Helper()
	expectSetupText(t, view, "▂▅█▅▂", "█▀▀█ █  █ █    █▀▀▀ █▀▀█")
	for _, unwanted := range []string{"SETUP", "Waiting for pairing", "Connect Spotify", "[>]", "[ ]", "Preparing", "Preparando", "Reproductor", "Configuración", "Player", "Settings", "F2:", "F3:"} {
		if strings.Contains(view, unwanted) {
			t.Errorf("startup exposed %q:\n%s", unwanted, view)
		}
	}
}

func TestStartupSplashStableThroughAutomaticEntry(t *testing.T) {
	for _, state := range []SetupState{SetupReady, SetupNeedsKey} {
		t.Run(fmt.Sprint(state), func(t *testing.T) {
			checks, starts, restores := 0, 0, 0
			model := newEnglishSetupModel(context.Background(), SetupService{
				Inspect: func(context.Context) (SetupState, error) {
					checks++
					if checks == 1 {
						return state, nil
					}
					return SetupReady, nil
				},
				LoadKey: func() string { return "spak_fixture" },
				Start:   func(context.Context, string) error { starts++; return nil },
				Restore: func(context.Context) (CatalogAPI, bool) { restores++; return &catalogViewFake{}, true },
				Player:  func(int, int) tea.Model { return setupTestPlayer{} },
			})
			initial := plainSetupView(model)
			expectStartupSplash(t, initial)
			cmd := model.Init()
			for step := 0; step < 6 && plainSetupView(model) != "Now Playing"; step++ {
				for _, key := range []tea.KeyPressMsg{setupRunes("x"), {Code: tea.KeyEnter}, {Code: tea.KeyF2}, {Code: tea.KeyF3}, {Code: tea.KeyF4}} {
					var ignored tea.Cmd
					model, ignored = model.Update(key)
					if ignored != nil {
						t.Fatal("startup key scheduled work")
					}
					expectStartupSplash(t, plainSetupView(model))
				}
				model, cmd = runSetupCmd(t, model, cmd)
				if plainSetupView(model) != "Now Playing" {
					expectStartupSplash(t, plainSetupView(model))
					if strings.Index(plainSetupView(model), "▂▅█▅▂") != strings.Index(initial, "▂▅█▅▂") {
						t.Fatal("automatic entry changed the splash")
					}
				}
			}
			wantStarts, wantChecks := 0, 1
			if state == SetupNeedsKey {
				wantStarts, wantChecks = 1, 2
			}
			if plainSetupView(model) != "Now Playing" || restores != 1 || starts != wantStarts || checks != wantChecks || cmd == nil || cmd() != "player initialized" {
				t.Fatalf("handoff failed: checks=%d starts=%d restores=%d view=%q", checks, starts, restores, plainSetupView(model))
			}
		})
	}
}

func TestStartupSplashBounds(t *testing.T) {
	for _, lang := range []string{"en", "es"} {
		for _, theme := range []string{"standard", "light", "dark"} {
			for _, size := range [][2]int{{180, 50}, {140, 40}, {80, 24}, {30, 10}, {12, 5}, {5, 3}, {1, 1}, {0, 0}} {
				t.Run(fmt.Sprintf("%s/%s/%dx%d", lang, theme, size[0], size[1]), func(t *testing.T) {
					model := NewSetupModelWithPreferences(context.Background(), SetupService{}, preferences{Language: lang, Theme: theme}, nil)
					model, _ = model.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
					view := plainSetupView(model)
					expectSetupBounds(t, view, size[0], max(1, size[1]))
					if !utf8.ValidString(view) {
						t.Fatal("invalid UTF-8")
					}
					if size[0] >= 30 {
						expectStartupSplash(t, view)
					}
					if size[0] == 12 {
						expectSetupText(t, view, "PULSO", "▂▅█▅▂")
					}
				})
			}
		}
	}
}

func TestStartupShowsRequiredInteraction(t *testing.T) {
	for _, tc := range []struct {
		name  string
		state SetupState
		err   error
		want  string
	}{
		{"install", SetupMissing, nil, "Ready to start"},
		{"key", SetupNeedsKey, nil, "Waiting for key"},
		{"pairing", SetupAwaitPairing, nil, "Waiting for pairing"},
		{"inspection error", SetupMissing, errors.New("fixture"), "Could not check Soloist"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := newEnglishSetupModel(context.Background(), SetupService{Inspect: func(context.Context) (SetupState, error) { return tc.state, tc.err }})
			model, _ = runSetupCmd(t, model, model.Init())
			expectSetupText(t, plainSetupView(model), "Required ", tc.want)
			if tc.name == "install" {
				expectSetupAction(t, plainSetupView(model), "Install Soloist", "Enter / Y")
			}
			if strings.Contains(plainSetupView(model), "[ SETUP ]") || strings.Contains(plainSetupView(model), "Welcome to Pulso") {
				t.Fatalf("narrow startup duplicated the orientation:\n%s", plainSetupView(model))
			}
		})
	}
}

func TestStartupSettingsWaitForUserInteraction(t *testing.T) {
	var saved []preferences
	model := NewSetupModelWithPreferences(t.Context(), SetupService{
		Inspect: func(context.Context) (SetupState, error) { return SetupNeedsKey, nil },
	}, preferences{Language: "en"}, func(p preferences) error {
		saved = append(saved, p)
		return nil
	})
	model, cmd := model.Update(setupRunes(","))
	if cmd != nil {
		t.Fatal("settings scheduled startup work")
	}
	expectStartupSplash(t, plainSetupView(model))
	model, _ = runSetupCmd(t, model, model.Init())
	model, _ = changeTestSetting(model, false)
	model, _ = changeTestSetting(model, true)
	if len(saved) != 2 || saved[0].Language != "es" || saved[0].Theme != "standard" || saved[1].Language != "es" || saved[1].Theme != "dark" {
		t.Fatalf("preferences not preserved: %+v", saved)
	}
	expectSetupText(t, plainSetupView(model), "Esperando la clave", "Configuración: ,")
}

func TestStartupSplashQuit(t *testing.T) {
	for _, key := range []tea.KeyPressMsg{{Code: tea.KeyEsc}, {Code: 'c', Mod: tea.ModCtrl}} {
		model := newEnglishSetupModel(context.Background(), SetupService{})
		model, cmd := model.Update(key)
		if cmd == nil {
			t.Fatal("quit command missing")
		}
		if _, ok := cmd().(tea.QuitMsg); !ok || plainSetupView(model) != "" {
			t.Fatal("startup did not quit")
		}
	}
}

func TestStartupAnimation(t *testing.T) {
	model := NewSetupModel(t.Context(), SetupService{})
	model, tick := model.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	before := plainSetupView(model)
	expectSetupText(t, before, "⠋ Comprobando Soloist...")
	model, next := runSetupCmd(t, model, tick)
	if next == nil || plainSetupView(model) != strings.Replace(before, "⠋", "⠙", 1) {
		t.Fatal("only the spinner should advance")
	}
	model, _ = model.Update(setupInspection{state: SetupMissing})
	model, next = runSetupCmd(t, model, next)
	if next != nil || strings.Contains(plainSetupView(model), "⠹") {
		t.Fatal("animation continued during installation prompt")
	}
}

func TestStartupPairingRecovery(t *testing.T) {
	for _, tc := range []struct {
		name                            string
		restart, timeout, quit, missing bool
	}{
		{name: "already running"},
		{name: "restart", restart: true},
		{name: "timeout", timeout: true},
		{name: "quit", quit: true},
		{name: "missing key", missing: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checks, loads, starts, diagnoses := 0, 0, 0, 0
			model := newEnglishSetupModel(t.Context(), SetupService{
				Inspect: func(context.Context) (SetupState, error) {
					checks++
					if tc.restart && checks == 1 {
						return SetupNeedsKey, nil
					}
					return SetupAwaitPairing, nil
				},
				LoadKey: func() string {
					loads++
					if tc.missing {
						return ""
					}
					return "spak_fixture"
				},
				Start: func(context.Context, string) error { starts++; return nil },
				Watch: func(ctx context.Context, report func(string) bool) error {
					if !report("device") {
						return ctx.Err()
					}
					return nil
				},
				Diagnose: func(context.Context) (PairingDiagnosis, error) { diagnoses++; return PairingDiagnosis{}, nil },
				Restore:  func(context.Context) (CatalogAPI, bool) { return &catalogViewFake{}, true },
				Player:   func(int, int) tea.Model { return setupTestPlayer{} },
			})
			model, cmd := runSetupCmd(t, model, model.Init())
			expectSetupText(t, plainSetupView(model), "Checking credentials...")
			model, cmd = runSetupCmd(t, model, cmd)
			if tc.restart {
				model, cmd = runSetupCmd(t, model, cmd)
				model, cmd = runSetupCmd(t, model, cmd)
			}
			if loads != 1 || starts != checks-1 {
				t.Fatalf("loads=%d starts=%d checks=%d", loads, starts, checks)
			}
			setup := model.(*setupModel)
			session := setup.pairing
			if tc.missing {
				expectSetupText(t, plainSetupView(model), "Waiting for pairing")
				setup.cancelPairing()
				return
			}
			expectStartupSplash(t, plainSetupView(model))
			expectSetupText(t, plainSetupView(model), "Restoring Soloist session...")
			if _, ignored := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter}); ignored != nil {
				t.Fatal("unexpected input during recovery")
			}
			if tc.quit {
				model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
				if cmd == nil || setup.pairing != nil || plainSetupView(model) != "" {
					t.Fatal("recovery did not stop")
				}
				return
			}
			batch := cmd().(tea.BatchMsg)
			if len(batch) != 2 {
				t.Fatal("expected watcher and deadline")
			}
			model, cmd = runSetupCmd(t, model, batch[0])
			expectStartupSplash(t, plainSetupView(model))
			if tc.timeout {
				var diagnostic tea.Cmd
				model, diagnostic = model.Update(recoveryExpired{session})
				expectSetupText(t, plainSetupView(model), "Waiting for pairing")
				model, _ = runSetupCmd(t, model, diagnostic)
				if diagnoses != 1 || setup.pairing != session {
					t.Fatal("timeout must keep the watcher")
				}
			}
			model, cmd = runSetupCmd(t, model, cmd)
			model, _ = model.Update(recoveryExpired{session})
			if !tc.timeout {
				expectStartupSplash(t, plainSetupView(model))
				expectSetupText(t, plainSetupView(model), "Restoring Spotify session...")
				if setup.diagnosisAttempt != 0 {
					t.Fatal("unexpected diagnostics")
				}
			}
			model, _ = runSetupCmd(t, model, cmd)
			if plainSetupView(model) != "Now Playing" {
				t.Fatal("player did not open")
			}
		})
	}
}
