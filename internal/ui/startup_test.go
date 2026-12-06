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
	for _, unwanted := range []string{"SETUP", "Soloist", "Spotify", "[>]", "[ ]", "Preparing", "Preparando", "Reproductor", "Configuración", "Player", "Settings", "F2:", "F3:"} {
		if strings.Contains(view, unwanted) {
			t.Errorf("startup exposed %q:\n%s", unwanted, view)
		}
	}
}

func TestStartupSplashStableThroughAutomaticEntry(t *testing.T) {
	for _, state := range []SetupState{SetupReady, SetupNeedsKey} {
		t.Run(fmt.Sprint(state), func(t *testing.T) {
			checks, starts, restores := 0, 0, 0
			model := NewSetupModel(context.Background(), SetupService{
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
			for step := 0; step < 4 && plainSetupView(model) != "Now Playing"; step++ {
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
					if plainSetupView(model) != initial {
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
			model := NewSetupModel(context.Background(), SetupService{Inspect: func(context.Context) (SetupState, error) { return tc.state, tc.err }})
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

func TestStartupSplashPreferencesStillPersist(t *testing.T) {
	var saved []preferences
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect: func(context.Context) (SetupState, error) { return SetupNeedsKey, nil },
	}, preferences{Language: "en", Theme: "standard"}, func(p preferences) error {
		saved = append(saved, p)
		return nil
	})
	for _, key := range []rune{tea.KeyF2, tea.KeyF3} {
		var cmd tea.Cmd
		model, cmd = model.Update(tea.KeyPressMsg{Code: key})
		if cmd != nil {
			t.Fatal("preferences scheduled startup work")
		}
		expectStartupSplash(t, plainSetupView(model))
	}
	if len(saved) != 2 || saved[0].Language != "es" || saved[0].Theme != "standard" || saved[1].Language != "es" || saved[1].Theme != "dark" {
		t.Fatalf("preferences not preserved: %+v", saved)
	}
	model, _ = runSetupCmd(t, model, model.Init())
	expectSetupText(t, plainSetupView(model), "Esperando la clave", "Idioma (Español): F2", "Tema (Oscuro): F3")
}

func TestStartupSplashQuit(t *testing.T) {
	for _, key := range []tea.KeyPressMsg{{Code: tea.KeyEsc}, {Code: 'c', Mod: tea.ModCtrl}} {
		model := NewSetupModel(context.Background(), SetupService{})
		model, cmd := model.Update(key)
		if cmd == nil {
			t.Fatal("quit command missing")
		}
		if _, ok := cmd().(tea.QuitMsg); !ok || plainSetupView(model) != "" {
			t.Fatal("startup did not quit")
		}
	}
}
