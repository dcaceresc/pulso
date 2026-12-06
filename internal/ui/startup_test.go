package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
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
			initial := model.View()
			expectStartupSplash(t, initial)
			cmd := model.Init()
			for step := 0; step < 4 && model.View() != "Now Playing"; step++ {
				for _, key := range []tea.KeyMsg{setupRunes("x"), {Type: tea.KeyEnter}, {Type: tea.KeyF2}, {Type: tea.KeyF3}, {Type: tea.KeyF4}} {
					var ignored tea.Cmd
					model, ignored = model.Update(key)
					if ignored != nil {
						t.Fatal("startup key scheduled work")
					}
					expectStartupSplash(t, model.View())
				}
				model, cmd = runSetupCmd(t, model, cmd)
				if model.View() != "Now Playing" {
					expectStartupSplash(t, model.View())
					if model.View() != initial {
						t.Fatal("automatic entry changed the splash")
					}
				}
			}
			wantStarts, wantChecks := 0, 1
			if state == SetupNeedsKey {
				wantStarts, wantChecks = 1, 2
			}
			if model.View() != "Now Playing" || restores != 1 || starts != wantStarts || checks != wantChecks || cmd == nil || cmd() != "player initialized" {
				t.Fatalf("handoff failed: checks=%d starts=%d restores=%d view=%q", checks, starts, restores, model.View())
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
					view := model.View()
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
			expectSetupText(t, model.View(), "Required ", tc.want)
			if tc.name == "install" {
				expectSetupAction(t, model.View(), "Install Soloist", "Enter / Y")
			}
			if strings.Contains(model.View(), "[ SETUP ]") || strings.Contains(model.View(), "Welcome to Pulso") {
				t.Fatalf("narrow startup duplicated the orientation:\n%s", model.View())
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
	for _, key := range []tea.KeyType{tea.KeyF2, tea.KeyF3} {
		var cmd tea.Cmd
		model, cmd = model.Update(tea.KeyMsg{Type: key})
		if cmd != nil {
			t.Fatal("preferences scheduled startup work")
		}
		expectStartupSplash(t, model.View())
	}
	if len(saved) != 2 || saved[0].Language != "es" || saved[0].Theme != "standard" || saved[1].Language != "es" || saved[1].Theme != "dark" {
		t.Fatalf("preferences not preserved: %+v", saved)
	}
	model, _ = runSetupCmd(t, model, model.Init())
	expectSetupText(t, model.View(), "Esperando la clave", "Idioma (Español): F2", "Tema (Oscuro): F3")
}

func TestStartupSplashQuit(t *testing.T) {
	for _, key := range []tea.KeyType{tea.KeyEsc, tea.KeyCtrlC} {
		model := NewSetupModel(context.Background(), SetupService{})
		model, cmd := model.Update(tea.KeyMsg{Type: key})
		if cmd == nil {
			t.Fatal("quit command missing")
		}
		if _, ok := cmd().(tea.QuitMsg); !ok || model.View() != "" {
			t.Fatal("startup did not quit")
		}
	}
}
