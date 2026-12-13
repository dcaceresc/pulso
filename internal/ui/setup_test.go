package ui

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/dcaceresc/pulso/internal/spotify"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/dcaceresc/pulso/internal/soloist"
)

const setupKeyGuide = "Soloist is installed. To create your Soloist key:\n" +
	"1. Open https://developer.spotify.com/dashboard/soloist\n" +
	"2. Sign in with your Spotify Premium account.\n" +
	"3. Create a Soloist key and paste it below.\n\n"

func expectSetupAction(t *testing.T, view, label, key string) {
	t.Helper()
	for _, line := range strings.Split(ansi.Strip(view), "\n") {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "▶  "+label+" ") && strings.HasSuffix(line, " "+key) {
			return
		}
	}
	t.Errorf("view missing body action %q with %q:\n%s", label, key, view)
}

func expectSetupView(t *testing.T, model tea.Model, body, action, key string) {
	t.Helper()
	got := plainSetupView(model)
	expectSetupBounds(t, got, 80, 24)
	expectSetupText(t, got, "Required ", "Quit: Esc")
	if action != "" {
		expectSetupAction(t, got, action, key)
	}
	for _, banned := range []string{"Welcome to Pulso", "[ SETUP ]"} {
		if strings.Contains(got, banned) {
			t.Fatalf("narrow setup duplicated the orientation with %q:\n%s", banned, got)
		}
	}
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "Key: ") {
			found := false
			for _, rendered := range strings.Split(got, "\n") {
				if strings.TrimSpace(rendered) == "Key: ["+strings.TrimPrefix(line, "Key: ")+"]" {
					found = true
				}
			}
			if !found {
				t.Fatalf("missing exact masked input %q in view:\n%s", line, got)
			}
		} else if line != "" {
			expectSetupText(t, got, line)
		}
	}
}

func expectSetupBounds(t *testing.T, view string, width, height int) {
	t.Helper()
	lines := strings.Split(view, "\n")
	if len(lines) > height {
		t.Fatalf("view has %d lines, want at most %d", len(lines), height)
	}
	for _, line := range lines {
		if lipgloss.Width(line) > width {
			t.Fatalf("line exceeds %d columns: %q", width, line)
		}
	}
}

func expectSetupText(t *testing.T, view string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(view, part) {
			t.Errorf("view missing %q:\n%s", part, view)
		}
	}
}

func runSetupCmd(t *testing.T, model tea.Model, cmd tea.Cmd) (tea.Model, tea.Cmd) {
	t.Helper()
	if cmd == nil {
		t.Fatal("expected a command")
	}
	return model.Update(cmd())
}

func setupRunes(s string) tea.KeyPressMsg {
	return textKey(s)
}

type setupTestPlayer struct{}

func (setupTestPlayer) Init() tea.Cmd                         { return func() tea.Msg { return "player initialized" } }
func (p setupTestPlayer) Update(tea.Msg) (tea.Model, tea.Cmd) { return p, nil }
func (setupTestPlayer) View() tea.View                        { return tea.NewView("Now Playing") }

func newEnglishSetupModel(ctx context.Context, service SetupService) tea.Model {
	return NewSetupModelWithPreferences(ctx, service, preferences{Language: "en"}, nil)
}

func TestSetupOpensPlayerWhenReady(t *testing.T) {
	for _, paired := range []bool{true, false} {
		t.Run(fmt.Sprint("already paired=", paired), func(t *testing.T) {
			calls := 0
			setup := newEnglishSetupModel(context.Background(), SetupService{
				Inspect: func(context.Context) (SetupState, error) {
					if paired {
						return SetupReady, nil
					}
					return SetupAwaitPairing, nil
				},
				Player: func(width, height int) tea.Model {
					calls++
					if width != 111 || height != 32 {
						t.Fatalf("player viewport = %dx%d", width, height)
					}
					return setupTestPlayer{}
				},
			})
			setup, _ = setup.Update(tea.WindowSizeMsg{Width: 111, Height: 32})
			model, cmd := runSetupCmd(t, setup, setup.Init())
			if !paired {
				if calls != 0 {
					t.Fatal("player opened before pairing")
				}
				paired = true
				model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
				model, cmd = runSetupCmd(t, model, cmd)
			}
			if calls != 1 || plainSetupView(model) != "Now Playing" || cmd == nil || cmd() != "player initialized" {
				t.Fatalf("player handoff failed: calls=%d view=%q", calls, plainSetupView(model))
			}
		})
	}
}

func TestSetupWelcomeAndConfirmation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var checks, installs int
	model := NewSetupModel(ctx, SetupService{
		Inspect: func(got context.Context) (SetupState, error) {
			if got != ctx {
				t.Fatal("inspect did not receive the setup context")
			}
			checks++
			if installs == 0 {
				return SetupMissing, nil
			}
			return SetupNeedsKey, nil
		},
		Install: func(got context.Context) error {
			if got != ctx {
				t.Fatal("install did not receive the setup context")
			}
			installs++
			return nil
		},
	})
	expectStartupSplash(t, plainSetupView(model))
	model, cmd := runSetupCmd(t, model, model.Init())
	if cmd != nil || checks != 1 || installs != 0 {
		t.Fatal("checking Soloist should not install it")
	}
	expectSetupText(t, plainSetupView(model), "Pulso necesita Soloist", "Instalar Soloist")
	model, _ = changeTestSetting(model, false)
	expectSetupView(t, model, "Pulso needs Soloist", "Install Soloist", "Enter / Y")
	expectSetupText(t, setupFlat(plainSetupView(model)), "Pulso needs Soloist to play audio through the official Spotify client.",
		"No administrator rights are needed and PATH is not modified.")
	for _, key := range []tea.Msg{setupRunes("n"), setupRunes("yes"), tea.PasteMsg{Content: "y"}} {
		model, cmd = model.Update(key)
		if cmd != nil || checks != 1 || installs != 0 {
			t.Fatal("input other than the install action should not install Soloist")
		}
		expectSetupView(t, model, "Pulso needs Soloist", "Install Soloist", "Enter / Y")
	}
	model, cmd = model.Update(setupRunes("y"))
	expectSetupView(t, model, "Installing Soloist", "", "")
	if installs != 0 {
		t.Fatal("install should run via the returned command")
	}
	model, cmd = runSetupCmd(t, model, cmd)
	if checks != 1 || installs != 1 {
		t.Fatal("confirmation should install once before the next check")
	}
	expectSetupView(t, model, "Checking Soloist...", "", "")
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd != nil || checks != 2 || installs != 1 {
		t.Fatal("installation success should recheck once")
	}
	expectSetupView(t, model, setupKeyGuide+"Key: ", "Continue", "Enter")
}

func TestSetupExistingBinary(t *testing.T) {
	for _, tc := range []struct {
		name        string
		state       SetupState
		body        string
		action, key string
	}{
		{"needs key", SetupNeedsKey, setupKeyGuide + "Key: ", "Continue", "Enter"},
		{"ready", SetupReady, "Soloist is ready.", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var checks int
			model := newEnglishSetupModel(context.Background(), SetupService{
				Inspect: func(context.Context) (SetupState, error) {
					checks++
					return tc.state, nil
				},
			})
			model, cmd := runSetupCmd(t, model, model.Init())
			if cmd != nil || checks != 1 {
				t.Fatal("an existing binary should be reused, not installed or started")
			}
			expectSetupView(t, model, tc.body, tc.action, tc.key)
		})
	}
}

func TestSetupBackToKeyFromPairing(t *testing.T) {
	for _, stopped := range []bool{false, true} {
		name := "waiting for pairing"
		if stopped {
			name = "daemon stopped"
		}
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			checks, starts, gotKey := 0, 0, ""
			model := newEnglishSetupModel(ctx, SetupService{
				Inspect: func(context.Context) (SetupState, error) {
					checks++
					switch checks {
					case 1:
						return SetupAwaitPairing, nil
					case 2:
						if stopped {
							return SetupNeedsKey, nil
						}
						return SetupReady, nil
					default:
						return SetupReady, nil
					}
				},
				Watch: func(watchCtx context.Context, _ func(string) bool) error {
					<-watchCtx.Done()
					return watchCtx.Err()
				},
				Start: func(_ context.Context, key string) error {
					starts++
					gotKey = key
					return nil
				},
				Player: func(int, int) tea.Model { return setupTestPlayer{} },
			})
			model, _ = runSetupCmd(t, model, model.Init())
			if stopped {
				model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
				model, _ = runSetupCmd(t, model, cmd)
				expectSetupText(t, plainSetupView(model), "Soloist stopped. Start it again", "b: back to the key", "Quit: Esc")
				expectSetupAction(t, plainSetupView(model), "Check again", "Enter")
			} else {
				expectSetupText(t, plainSetupView(model), "Waiting for pairing", "b: back to the key", "Quit: Esc")
				expectSetupAction(t, plainSetupView(model), "Check again", "Enter")
			}
			model, cmd := model.Update(setupRunes("b"))
			if cmd != nil {
				t.Fatal("going back should not run a command")
			}
			expectSetupText(t, plainSetupView(model), "Waiting for key", "Quit: Esc")
			expectSetupAction(t, plainSetupView(model), "Continue", "Enter")
			if strings.Contains(plainSetupView(model), "b: back to the key") {
				t.Fatal("the key step must not offer the back option")
			}
			// El paso recuperado empieza vacío, así que Enter no puede reenviar la
			// clave que Soloist ya rechazó.
			model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			if cmd != nil || starts != 0 {
				t.Fatal("an empty key must not be submitted")
			}
			model, _ = model.Update(setupRunes("spak_second-key"))
			model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			model, cmd = runSetupCmd(t, model, cmd)
			if cmd == nil || starts != 1 || gotKey != "spak_second-key" {
				t.Fatalf("starts=%d key=%q; want one start with the new key", starts, gotKey)
			}
			// El arranque correcto guarda la clave sola y vuelve a inspeccionar.
			model, _ = runSetupCmd(t, model, cmd)
			if plainSetupView(model) != "Now Playing" {
				t.Fatalf("view after the new key = %q", plainSetupView(model))
			}
		})
	}
}

func TestSetupMaskingRetryAndPairing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	const first, second = "spak_fake-key", "spak_another-key"
	var checks, starts int
	model := newEnglishSetupModel(ctx, SetupService{
		Inspect: func(context.Context) (SetupState, error) {
			checks++
			switch checks {
			case 1:
				return SetupNeedsKey, nil
			case 2:
				return SetupAwaitPairing, nil
			default:
				return SetupReady, nil
			}
		},
		Start: func(got context.Context, key string) error {
			starts++
			if got != ctx {
				t.Fatal("start did not receive the setup context")
			}
			if starts == 1 && key == first {
				return errors.New("raw start error with " + key)
			}
			if starts != 2 || key != second {
				t.Fatal("start received an unexpected key or call count")
			}
			return nil
		},
	})
	model, _ = runSetupCmd(t, model, model.Init())
	model, cmd := model.Update(tea.PasteMsg{Content: first + "x"})
	if cmd != nil {
		t.Fatal("pasting a key should not start Soloist")
	}
	expectSetupView(t, model, setupKeyGuide+"Key: "+strings.Repeat("*", len(first)+1), "Continue", "Enter")
	model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if cmd != nil {
		t.Fatal("editing a key should not start Soloist")
	}
	expectSetupView(t, model, setupKeyGuide+"Key: "+strings.Repeat("*", len(first)), "Continue", "Enter")
	model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	expectSetupView(t, model, "Starting Soloist...", "", "")
	if starts != 0 {
		t.Fatal("start should run via the returned command")
	}
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd != nil || checks != 1 || starts != 1 {
		t.Fatal("failed start should require re-entry before retry")
	}
	retryView := setupKeyGuide + "Could not start Soloist. Enter your key to retry.\nKey: "
	expectSetupView(t, model, retryView, "Continue", "Enter")
	if strings.Contains(plainSetupView(model), first) || strings.Contains(plainSetupView(model), "raw start error") {
		t.Fatal("failed start leaked the submitted key or raw error")
	}
	model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd != nil || starts != 1 {
		t.Fatal("an empty retry should not submit the previous key")
	}
	expectSetupView(t, model, retryView, "Continue", "Enter")

	model, _ = model.Update(setupRunes(second))
	model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd == nil || checks != 1 || starts != 2 {
		t.Fatal("successful start should return a recheck, not a consent step")
	}
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd != nil || checks != 2 {
		t.Fatal("successful start should recheck once, without polling")
	}
	expectSetupView(t, model, "Device name: unknown.\nConnect to a device\nb: back to the key", "Check again", "Enter")
	expectSetupText(t, setupFlat(plainSetupView(model)), "Select the Soloist entry Spotify lists; if you started Soloist yourself, use the name you gave it.")
	model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd != nil || checks != 3 || starts != 2 {
		t.Fatal("pairing recheck should not restart Soloist")
	}
	expectSetupView(t, model, "Soloist is ready.", "", "")
}

func TestSetupManualPairingCheckAfterDaemonStops(t *testing.T) {
	checks, starts, players := 0, 0, 0
	model := newEnglishSetupModel(context.Background(), SetupService{
		Inspect: func(context.Context) (SetupState, error) {
			checks++
			switch checks {
			case 1:
				return SetupAwaitPairing, nil
			case 2:
				return SetupNeedsKey, nil
			default:
				return SetupReady, nil
			}
		},
		Start: func(context.Context, string) error { starts++; return nil },
		Player: func(int, int) tea.Model {
			players++
			return setupTestPlayer{}
		},
	})
	model, _ = runSetupCmd(t, model, model.Init())
	model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd != nil || checks != 2 || starts != 0 || players != 0 {
		t.Fatal("a stopped daemon should not be restarted or open the player")
	}
	expectSetupView(t, model, "Soloist stopped. Start it again, then press Enter to recheck.\nb: back to the key", "Check again", "Enter")
	model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model, _ = runSetupCmd(t, model, cmd)
	if plainSetupView(model) != "Now Playing" || checks != 3 || starts != 0 || players != 1 {
		t.Fatal("manual recheck should recover after the daemon returns")
	}
}

func TestSetupResponsiveWorkspace(t *testing.T) {
	model := newEnglishSetupModel(context.Background(), SetupService{
		Inspect: func(context.Context) (SetupState, error) { return SetupNeedsKey, nil },
	})
	model, _ = runSetupCmd(t, model, model.Init())
	model, _ = model.Update(setupRunes(strings.Repeat("q", 90)))
	for _, tc := range []struct {
		width, height int
		help          bool
	}{
		{110, 30, true}, {95, 27, true}, {94, 27, true}, {95, 26, true}, {40, 16, true}, {25, 8, false},
	} {
		t.Run(fmt.Sprintf("%dx%d", tc.width, tc.height), func(t *testing.T) {
			model, cmd := model.Update(tea.WindowSizeMsg{Width: tc.width, Height: tc.height})
			if cmd != nil {
				t.Fatal("resizing should not perform setup work")
			}
			view := plainSetupView(model)
			expectSetupBounds(t, view, tc.width, tc.height)
			expectSetupText(t, view, "Soloist key", "Key:", "****", "Quit: Esc")
			assistantNoChecklist(t, view)
			split := tc.width >= setupSplitMinWidth && tc.height >= setupSplitMinHeight
			narrow := !split && tc.width >= setupNarrowMinWidth && tc.height >= setupNarrowMinHeight
			if split || narrow {
				expectSetupAction(t, view, "Continue", "Enter")
			} else {
				expectSetupText(t, view, "Enter: start")
			}
			switch {
			case split:
				expectSetupText(t, view, "REQUIRED", "│")
				if strings.Contains(view, "Welcome to Pulso") || strings.Contains(view, "[ SETUP ]") {
					t.Fatalf("split view duplicated the orientation:\n%s", view)
				}
			case narrow:
				expectSetupText(t, view, "Required 1/4 · now: Key")
				for _, banned := range []string{"Welcome to Pulso", "[ SETUP ]", "│"} {
					if strings.Contains(view, banned) {
						t.Fatalf("narrow view kept %q:\n%s", banned, view)
					}
				}
			default:
				expectSetupText(t, view, "Welcome to Pulso", "STATUS", "Waiting for key")
				if tc.width >= 25 && tc.height >= 12 {
					expectSetupText(t, view, "[ SETUP ]")
				}
			}
			if tc.help {
				flat := setupFlat(view)
				if split {
					flat = setupGuidedFlat(view)
				}
				expectSetupText(t, flat, "Soloist is installed. To create your Soloist key:")
			}
			if strings.Contains(view, "qq") {
				t.Fatal("resizing exposed the key")
			}
			t.Logf("\n%s", view)
		})
	}
}

func TestSetupInstallFailureActions(t *testing.T) {
	for _, tc := range []struct {
		name, reason string
		err          error
	}{
		{"generic", "Automatic install failed.", errors.New("raw install details")},
		{"permission", "Cannot write to the install location.", fmt.Errorf("raw install details: %w", fs.ErrPermission)},
		{"timeout", "Soloist download timed out.", fmt.Errorf("raw install details: %w", context.DeadlineExceeded)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var checks, installs int
			model := newEnglishSetupModel(context.Background(), SetupService{
				Inspect: func(context.Context) (SetupState, error) {
					checks++
					if checks > 1 {
						return SetupNeedsKey, nil
					}
					return SetupMissing, nil
				},
				Install: func(context.Context) error {
					installs++
					return tc.err
				},
			})
			model, _ = model.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
			model, _ = runSetupCmd(t, model, model.Init())
			model, cmd := model.Update(setupRunes("Y"))
			expectSetupText(t, plainSetupView(model), "Working", "Installing Soloist")
			if strings.Contains(plainSetupView(model), "retry install") || installs != 0 {
				t.Fatal("installing should not show retry or run synchronously")
			}
			model, cmd = runSetupCmd(t, model, cmd)
			if cmd != nil || checks != 1 || installs != 1 {
				t.Fatal("failed installation should wait for a choice without retrying")
			}
			for _, width := range []int{100, 40} {
				model, _ = model.Update(tea.WindowSizeMsg{Width: width, Height: 30})
				view := plainSetupView(model)
				expectSetupBounds(t, view, width, 30)
				expectSetupText(t, view, "Installation failed", "Retry needed", tc.reason, "Install Soloist manually", "on your PATH", "c: recheck", "Quit: Esc")
				if width == 100 {
					expectSetupAction(t, view, "Retry installation", "r")
				} else {
					expectSetupText(t, view, "r: retry install")
				}
				if strings.Contains(view, "raw install details") || strings.Contains(view, "Working") {
					t.Fatal("failure view exposed a raw error or still showed working")
				}
				// Long links may be wrapped, but must retain the full address.
				if !strings.Contains(setupTaskText(view), soloist.DownloadsURL) {
					t.Errorf("view missing official downloads link: %s", view)
				}
				t.Logf("\n%s", view)
			}
			model, cmd = model.Update(setupRunes("r"))
			expectSetupText(t, plainSetupView(model), "Working", "Installing Soloist")
			model, _ = runSetupCmd(t, model, cmd)
			model, cmd = model.Update(setupRunes("c"))
			if cmd == nil || installs != 2 {
				t.Fatal("c should schedule a check, not another install")
			}
			model, _ = runSetupCmd(t, model, cmd)
			if checks != 2 || installs != 2 {
				t.Fatal("secondary recheck should inspect exactly once")
			}
			expectSetupText(t, plainSetupView(model), "Key:", "Enter: start")
		})
	}
}

func TestSetupBilingualKeyFlowAndHandoff(t *testing.T) {
	const key = "spak_fixture-key"
	checks, starts, handoffs := 0, 0, 0
	var saved []preferences
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect: func(context.Context) (SetupState, error) {
			checks++
			switch checks {
			case 1:
				return SetupNeedsKey, nil
			case 2:
				return SetupAwaitPairing, nil
			default:
				return SetupReady, nil
			}
		},
		Start: func(_ context.Context, got string) error {
			starts++
			if got != key {
				t.Fatal("start did not receive the unchanged key")
			}
			if starts == 1 {
				return errors.New("raw error: " + got)
			}
			return nil
		},
		Player: func(int, int) tea.Model {
			t.Fatal("legacy player used instead of preferences-aware player")
			return nil
		},
		PlayerWithPreferences: func(width, height int, p preferences, api CatalogAPI) tea.Model {
			handoffs++
			if width != 80 || height != 24 || p != (preferences{Language: "es", Theme: "light"}) {
				t.Fatalf("unexpected handoff: %dx%d, %+v", width, height, p)
			}
			return setupTestPlayer{}
		},
	}, preferences{Language: "es", Theme: "light"}, func(p preferences) error {
		saved = append(saved, p)
		return nil
	})
	expectStartupSplash(t, plainSetupView(model))
	model, _ = runSetupCmd(t, model, model.Init())
	model, _ = model.Update(tea.PasteMsg{Content: key + "x"})
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	mask := strings.Repeat("*", len(key))
	expectSetupText(t, plainSetupView(model), "Crea una clave de Soloist", "Esperando la clave", "Clave: ["+mask+"]", "Salir: Esc")
	expectSetupAction(t, plainSetupView(model), "Continuar", "Enter")
	if len(saved) != 0 || starts != 0 {
		t.Fatal("initial inspection or key editing saved preferences or started Soloist")
	}

	model, cmd := changeTestSetting(model, false)
	if cmd != nil {
		t.Fatal("language shortcut scheduled setup work")
	}
	expectSetupText(t, plainSetupView(model), "Required 1/4 · now: Key", "Key: ["+mask+"]", "Quit: Esc", "Settings: ,")
	expectSetupAction(t, plainSetupView(model), "Continue", "Enter")
	model, _ = changeTestSetting(model, false)
	model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	expectSetupText(t, plainSetupView(model), "Iniciando Soloist...")
	model, cmd = runSetupCmd(t, model, cmd)
	expectSetupText(t, plainSetupView(model), "No se pudo iniciar Soloist. Introduce tu clave para reintentar.", "Reintento necesario")
	expectSetupAction(t, plainSetupView(model), "Continuar", "Enter")
	if cmd != nil || starts != 1 || strings.Contains(plainSetupView(model), key) || strings.Contains(plainSetupView(model), "raw error") || strings.Contains(plainSetupView(model), mask) {
		t.Fatal("failed start did not require an empty, sanitized retry")
	}
	model, _ = model.Update(setupRunes(key))
	model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd == nil || handoffs != 0 || checks != 1 || starts != 2 {
		t.Fatal("successful start should save the key and return a recheck")
	}
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd != nil || handoffs != 0 || checks != 2 || starts != 2 {
		t.Fatal("successful start failed to enter pairing without opening the player")
	}
	expectSetupText(t, plainSetupView(model), "Nombre del dispositivo: desconocido.", "En reproducción", "Esperando el emparejamiento", "b: volver a la clave", "Salir: Esc")
	expectSetupAction(t, plainSetupView(model), "Volver a comprobar", "Enter")
	expectSetupText(t, setupFlat(plainSetupView(model)), "Selecciona la entrada de Soloist que muestra Spotify; si lo iniciaste tú, usa el nombre que le diste.")
	model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd == nil || cmd() != "player initialized" || plainSetupView(model) != "Now Playing" || handoffs != 1 || checks != 3 || starts != 2 {
		t.Fatal("pairing did not hand off to the player exactly once")
	}
	if want := []preferences{{Language: "en", Theme: "light"}, {Language: "es", Theme: "light"}}; !slices.Equal(saved, want) {
		t.Fatalf("saved preferences = %+v, want %+v", saved, want)
	}
}

func TestSetupAutoSavesKey(t *testing.T) {
	const key = "spak_fixture-key"
	checks, starts := 0, 0
	var saved string
	model := newEnglishSetupModel(context.Background(), SetupService{
		Inspect: func(context.Context) (SetupState, error) {
			checks++
			switch checks {
			case 1:
				return SetupNeedsKey, nil
			case 2:
				return SetupAwaitPairing, nil
			default:
				return SetupReady, nil
			}
		},
		Start: func(_ context.Context, got string) error {
			starts++
			if got != key {
				t.Fatalf("start key = %q, want %q", got, key)
			}
			return nil
		},
		SaveKey: func(got string) error {
			saved = got
			return nil
		},
	})
	model, _ = runSetupCmd(t, model, model.Init())
	model, _ = model.Update(setupRunes(key))
	model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd == nil || starts != 1 || saved != key {
		t.Fatalf("successful start should save the key immediately: starts=%d saved=%q", starts, saved)
	}
	model, _ = runSetupCmd(t, model, cmd)
	if checks != 2 || starts != 1 {
		t.Fatalf("checks=%d starts=%d", checks, starts)
	}
	expectSetupText(t, plainSetupView(model), "Waiting for pairing")
}

func TestSetupAutoLoadsStoredKey(t *testing.T) {
	const key = "spak_stored-key"
	checks, starts := 0, 0
	var startedKey string
	model := newEnglishSetupModel(context.Background(), SetupService{
		Inspect: func(context.Context) (SetupState, error) {
			checks++
			if checks == 1 {
				return SetupNeedsKey, nil
			}
			return SetupAwaitPairing, nil
		},
		LoadKey: func() string { return key },
		Start: func(_ context.Context, got string) error {
			starts++
			startedKey = got
			return nil
		},
	})
	model, cmd := runSetupCmd(t, model, model.Init())
	expectSetupText(t, plainSetupView(model), "Checking credentials...")
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd == nil {
		t.Fatal("a stored key should start Soloist without asking")
	}
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd == nil || checks != 1 || starts != 1 || startedKey != key {
		t.Fatalf("auto-start: cmd=%v checks=%d starts=%d key=%q", cmd, checks, starts, startedKey)
	}
	if strings.Contains(plainSetupView(model), "Save this key") {
		t.Fatal("a stored key must not ask for consent again")
	}
	model, _ = runSetupCmd(t, model, cmd)
	if checks != 2 || starts != 1 {
		t.Fatalf("checks=%d starts=%d", checks, starts)
	}
	expectSetupText(t, plainSetupView(model), "Waiting for pairing")
}

// El arranque normal encadenaba cuatro pantallas (comprobar, arrancar, comprobar
// otra vez, restaurar) antes del reproductor. Con todo listo, la entrada debe ser
// una sola pantalla de marca hasta abrir Now Playing.
func TestSetupEntryIsOneScreen(t *testing.T) {
	const key = "spak_stored-key"
	checks, starts, restores := 0, 0, 0
	model := newEnglishSetupModel(context.Background(), SetupService{
		Inspect: func(context.Context) (SetupState, error) {
			checks++
			if checks == 1 {
				return SetupNeedsKey, nil
			}
			return SetupReady, nil
		},
		LoadKey: func() string { return key },
		Start: func(_ context.Context, got string) error {
			starts++
			if got != key {
				t.Fatalf("start received %q; want the stored key", got)
			}
			return nil
		},
		Authorize: func(context.Context, string, func(string)) (CatalogAPI, error) {
			t.Error("a restored session still asked for approval")
			return nil, errors.New("unexpected authorization")
		},
		Restore: func(context.Context) (CatalogAPI, bool) {
			restores++
			return &catalogViewFake{}, true
		},
		PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
	})
	expectStartupSplash(t, plainSetupView(model))
	expectSetupText(t, plainSetupView(model), "Checking Soloist...")
	model, cmd := runSetupCmd(t, model, model.Init())
	expectSetupText(t, plainSetupView(model), "Checking credentials...")
	model, cmd = runSetupCmd(t, model, cmd)
	if checks != 1 || starts != 0 {
		t.Fatalf("unexpected startup calls: checks=%d starts=%d", checks, starts)
	}
	expectStartupSplash(t, plainSetupView(model))
	expectSetupText(t, plainSetupView(model), "Starting Soloist...")
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd == nil || starts != 1 {
		t.Fatalf("the start should launch once and recheck: cmd=%v starts=%d", cmd, starts)
	}
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd == nil || checks != 2 {
		t.Fatalf("a paired Soloist should restore the session: cmd=%v checks=%d", cmd, checks)
	}
	expectStartupSplash(t, plainSetupView(model))
	expectSetupText(t, plainSetupView(model), "Restoring Spotify session...")
	model, cmd = runSetupCmd(t, model, cmd)
	expectSetupText(t, plainSetupView(model), "Starting player...")
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd == nil || restores != 1 || cmd() != "player initialized" {
		t.Fatalf("a restored session should open the player: cmd=%v restores=%d", cmd, restores)
	}
	if view := plainSetupView(model); view != "Now Playing" {
		t.Fatalf("handoff view = %q", view)
	}
}

func TestSetupRejectsKeyWithoutSpakPrefix(t *testing.T) {
	starts := 0
	model := newEnglishSetupModel(context.Background(), SetupService{
		Inspect: func(context.Context) (SetupState, error) { return SetupNeedsKey, nil },
		Start:   func(context.Context, string) error { starts++; return nil },
	})
	model, _ = runSetupCmd(t, model, model.Init())
	model, cmd := model.Update(setupRunes("not-a-soloist-key"))
	if cmd != nil {
		t.Fatal("typing a key should not start Soloist")
	}
	model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd != nil || starts != 0 {
		t.Fatal("a key without spak_ must not start Soloist")
	}
	expectSetupText(t, plainSetupView(model), "A Soloist key starts with spak_.", "Quit: Esc")
	expectSetupAction(t, plainSetupView(model), "Continue", "Enter")
	model, cmd = model.Update(setupRunes("x"))
	if cmd != nil {
		t.Fatal("editing a key should not start Soloist")
	}
	if strings.Contains(plainSetupView(model), "starts with spak_") {
		t.Fatal("editing did not clear the spak_ warning")
	}
}

func TestSetupIgnoresStoredKeyWithoutSpakPrefix(t *testing.T) {
	starts := 0
	model := newEnglishSetupModel(context.Background(), SetupService{
		Inspect: func(context.Context) (SetupState, error) { return SetupNeedsKey, nil },
		LoadKey: func() string { return "legacy-key" },
		Start:   func(context.Context, string) error { starts++; return nil },
	})
	model, cmd := runSetupCmd(t, model, model.Init())
	expectSetupText(t, plainSetupView(model), "Checking credentials...")
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd != nil || starts != 0 {
		t.Fatalf("a stored key without spak_ must not start Soloist: cmd=%v starts=%d", cmd, starts)
	}
	expectSetupText(t, plainSetupView(model), "Waiting for key")
	expectSetupAction(t, plainSetupView(model), "Continue", "Enter")
}

func TestSetupSaveFailureNoticeIsBilingual(t *testing.T) {
	for _, tc := range []struct {
		name, lang, want, status string
	}{
		{"english", "en", "Could not save the Soloist key in the system credential store. Enter it again next time.", "Waiting for pairing"},
		{"spanish", "es", "No se pudo guardar la clave de Soloist en el almacén de credenciales del sistema. La próxima vez vas a tener que escribirla de nuevo.", "Esperando el emparejamiento"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checks := 0
			model := NewSetupModelWithPreferences(context.Background(), SetupService{
				Inspect: func(context.Context) (SetupState, error) {
					checks++
					if checks == 1 {
						return SetupNeedsKey, nil
					}
					return SetupAwaitPairing, nil
				},
				Start:   func(context.Context, string) error { return nil },
				SaveKey: func(string) error { return errors.New("credential store unavailable") },
			}, preferences{Language: tc.lang}, nil)
			model, _ = runSetupCmd(t, model, model.Init())
			model, _ = model.Update(setupRunes("spak_fixture-key"))
			model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			model, cmd = runSetupCmd(t, model, cmd)
			model, _ = runSetupCmd(t, model, cmd)
			expectSetupText(t, plainSetupView(model), tc.status)
			// La nota se dibuja con saltos de línea, así que se compara el texto
			// exacto de S3 en la pantalla sin envolver.
			if got := model.(*setupModel).screen().reason; got != tc.want {
				t.Fatalf("reason = %q, want %q", got, tc.want)
			}
			if strings.Contains(plainSetupView(model), "Key saved.") {
				t.Fatal("a failed save must not claim the key was saved")
			}
		})
	}
}

func TestSetupThemeCyclesAndPersists(t *testing.T) {

	var saved []preferences
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect: func(context.Context) (SetupState, error) { return SetupReady, nil },
	}, preferences{Language: "en", Theme: "unknown"}, func(p preferences) error {
		saved = append(saved, p)
		if p.Theme == "dark" {
			return errors.New("raw save error")
		}
		return nil
	})
	model, _ = runSetupCmd(t, model, model.Init())
	model, _ = model.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	if len(saved) != 0 {
		t.Fatal("initial inspection or resizing saved preferences")
	}
	var previousBanner string
	for i, theme := range []struct{ value, label string }{{"standard", "Standard"}, {"dark", "Dark"}, {"light", "Light"}, {"standard", "Standard"}} {
		if i > 0 {
			var cmd tea.Cmd
			model, cmd = changeTestSetting(model, true)
			if cmd != nil || len(saved) != i || saved[i-1] != (preferences{Language: "en", Theme: theme.value}) {
				t.Fatalf("theme shortcut did not save exactly the new preferences: %+v", saved)
			}
		}
		view := model.View().Content
		expectSetupBounds(t, view, 100, 30)
		expectSetupText(t, view, "Soloist is ready.", "Settings: ,")
		accent := map[string]string{"standard": "98;214;238", "dark": "96;165;250", "light": "29;78;216"}[theme.value]
		banner, _, _ := strings.Cut(view, "\n")
		if !strings.Contains(banner, "48;2;"+accent) || !strings.HasPrefix(strings.TrimSpace(ansi.Strip(banner)), "Pulso") || banner == previousBanner {
			t.Fatalf("banner did not use the %s palette: %q", theme.value, banner)
		}
		previousBanner = banner
		if (theme.value == "dark") != strings.Contains(view, "Could not save preferences.") || strings.Contains(view, "raw save error") {
			t.Fatal("preferences save failure was not shown safely or not cleared on success")
		}
	}
}

func TestSetupSpanishErrorsAndBounds(t *testing.T) {
	for _, tc := range []struct {
		name, reason string
		err          error
	}{
		{"generic", "Error en la instalación automática.", errors.New("raw install details")},
		{"permission", "No se puede escribir en la ubicación de instalación.", fs.ErrPermission},
		{"timeout", "Se agotó el tiempo de descarga de Soloist.", context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := NewSetupModelWithPreferences(context.Background(), SetupService{
				Inspect: func(context.Context) (SetupState, error) { return SetupMissing, nil },
				Install: func(context.Context) error { return tc.err },
			}, preferences{Language: "es", Theme: "dark"}, nil)
			model, _ = runSetupCmd(t, model, model.Init())
			expectSetupText(t, setupFlat(plainSetupView(model)), "Pulso necesita Soloist para reproducir audio con el cliente oficial de Spotify.", "Salir: Esc")
			expectSetupAction(t, plainSetupView(model), "Instalar Soloist", "Enter / Y")
			model, cmd := model.Update(setupRunes("Y"))
			expectSetupText(t, plainSetupView(model), "Instalando Soloist")
			model, cmd = runSetupCmd(t, model, cmd)
			if cmd != nil || strings.Contains(plainSetupView(model), "raw install details") {
				t.Fatal("install failure scheduled work or exposed the raw error")
			}
			expectSetupText(t, plainSetupView(model), "La instalación falló", "Instala Soloist manualmente", tc.reason, "c: volver a comprobar")
			for _, size := range []tea.WindowSizeMsg{{Width: 100, Height: 30}, {Width: 40, Height: 16}, {Width: 25, Height: 12}, {Width: 5, Height: 3}, {Width: 1, Height: 1}} {
				model, _ = model.Update(size)
				view := plainSetupView(model)
				expectSetupBounds(t, view, size.Width, size.Height)
				if !utf8.ValidString(view) {
					t.Fatalf("render split a UTF-8 character at %dx%d", size.Width, size.Height)
				}
				if size.Width == 100 {
					expectSetupText(t, view, "La instalación falló", "Reintento necesario", "Configuración: ,")
				}
			}
		})
	}
}

func TestSetupQuitWithUnsubmittedKey(t *testing.T) {
	for _, key := range []tea.KeyPressMsg{{Code: tea.KeyEsc}, {Code: 'c', Mod: tea.ModCtrl}} {
		t.Run(key.String(), func(t *testing.T) {
			model := newEnglishSetupModel(context.Background(), SetupService{
				Inspect: func(context.Context) (SetupState, error) { return SetupNeedsKey, nil },
			})
			model, _ = runSetupCmd(t, model, model.Init())
			model, _ = model.Update(setupRunes("fake-key"))
			model, cmd := model.Update(key)
			if cmd == nil {
				t.Fatal("expected a quit command")
			}
			if _, ok := cmd().(tea.QuitMsg); !ok || plainSetupView(model) != "" {
				t.Fatal("quit should leave no key prompt and perform no start")
			}
		})
	}
}

func TestSetupSpotifySignInAfterKey(t *testing.T) {
	var gotID string
	api := catalogViewFake{search: func(context.Context, string, int) ([]catalogItem, bool, error) { return nil, false, nil }}
	service := SetupService{
		Inspect: func(context.Context) (SetupState, error) { return SetupReady, nil },
		Authorize: func(_ context.Context, clientID string, showURL func(string)) (CatalogAPI, error) {
			gotID = clientID
			showURL("http://127.0.0.1:1234/callback")
			return api, nil
		},
		PlayerWithPreferences: func(width, height int, p preferences, got CatalogAPI) tea.Model {
			if got == nil {
				t.Fatal("player received no catalog authorization")
			}
			return setupTestPlayer{}
		},
	}
	model := NewSetupModelWithPreferences(context.Background(), service, preferences{Language: "en"}, nil)
	model, _ = runSetupCmd(t, model, model.Init())
	expectSetupText(t, plainSetupView(model), "Connect Spotify", "Client ID: [_]", "Waiting for the Client ID")
	model, _ = model.Update(setupRunes("0123456789abcdef0123456789abcdef"))
	model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("entering a Client ID should start authorization")
	}
	model, cmd = runSetupCmd(t, model, cmd)
	expectSetupText(t, plainSetupView(model), "http://127.0.0.1:1234/callback", "Waiting for Spotify authorization")
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd == nil || cmd() != "player initialized" || gotID != "0123456789abcdef0123456789abcdef" {
		t.Fatalf("handoff failed: id=%q view=%q", gotID, plainSetupView(model))
	}
}

// El catálogo es un paso requerido: sin autorización no hay traspaso al
// reproductor, así que un fallo deja al asistente en el paso (S5). La cobertura
// de F4 y `s` vive en setup_catalog_test.go.

func TestSetupRejectsNonSpotifyClientID(t *testing.T) {
	authorized := false
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect:   func(context.Context) (SetupState, error) { return SetupReady, nil },
		Authorize: func(context.Context, string, func(string)) (CatalogAPI, error) { authorized = true; return nil, nil },
	}, preferences{Language: "en"}, nil)
	model, _ = runSetupCmd(t, model, model.Init())
	model, _ = model.Update(setupRunes("soloist-key-not-a-client-id"))
	model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd != nil || authorized {
		t.Fatal("an invalid Client ID started authorization")
	}
	expectSetupText(t, plainSetupView(model), "32 hex characters")
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	expectSetupText(t, plainSetupView(model), "32 hex characters")
}

func TestSetupSpotifyStoredClientIDSkipsInstructions(t *testing.T) {
	const stored = "0123456789abcdef0123456789abcdef"
	var gotID string
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect:  func(context.Context) (SetupState, error) { return SetupReady, nil },
		ClientID: stored,
		Authorize: func(_ context.Context, id string, showURL func(string)) (CatalogAPI, error) {
			gotID = id
			showURL("http://127.0.0.1:8888/callback?state=x")
			return catalogViewFake{}, nil
		},
		PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
	}, preferences{Language: "en"}, nil)
	model, cmd := runSetupCmd(t, model, model.Init())
	if cmd != nil {
		t.Fatal("a stored Client ID must not authorize before the human confirms it")
	}
	if view := plainSetupView(model); strings.Contains(view, stored) {
		t.Fatalf("the stored Client ID was shown as editable content:\n%s", view)
	}
	expectSetupText(t, plainSetupView(model), "Saved Client ID: 0123…cdef", "Continue", "e: Edit ID")
	if view := plainSetupView(model); strings.Contains(view, "Client ID: [_]") || strings.Contains(view, spotify.RedirectHint()) {
		t.Fatalf("the saved ID should show the choice before opening the editor:\n%s", view)
	}
	model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("confirming the saved Client ID should start authorization")
	}
	model, cmd = runSetupCmd(t, model, cmd)
	expectSetupText(t, plainSetupView(model), "Waiting for Spotify authorization")
	// e still replaces the remembered Client ID, with the instructions to retry.
	model, _ = model.Update(setupRunes("e"))
	expectSetupText(t, plainSetupView(model), "Connect Spotify", "Saved Client ID: 0123…cdef")
	model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("confirming the shown Client ID should start authorization")
	}
	model, cmd = runSetupCmd(t, model, cmd)
	expectSetupText(t, plainSetupView(model), "http://127.0.0.1:8888/callback", "e: edit Client ID")
	model, cmd = runSetupCmd(t, model, cmd)
	if gotID != stored || cmd == nil || cmd() != "player initialized" {
		t.Fatalf("handoff failed: id=%q", gotID)
	}
}

func TestSetupRestoresSpotifySession(t *testing.T) {
	api := &catalogViewFake{}
	restores, restoresDeadline := 0, false
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect: func(context.Context) (SetupState, error) { return SetupReady, nil },
		Restore: func(ctx context.Context) (CatalogAPI, bool) {
			restores++
			if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) <= spotifyRestoreTimeout {
				restoresDeadline = true
			}
			return api, true
		},
		Authorize: func(context.Context, string, func(string)) (CatalogAPI, error) {
			t.Error("a restored session still asked for approval")
			return nil, errors.New("unexpected authorization")
		},
		PlayerWithPreferences: func(_ int, _ int, _ preferences, got CatalogAPI) tea.Model {
			if got != CatalogAPI(api) {
				t.Errorf("player received %v, want the restored session", got)
			}
			return setupTestPlayer{}
		},
	}, preferences{}, nil)
	model, cmd := runSetupCmd(t, model, model.Init())
	if cmd == nil {
		t.Fatal("a configured session hook should be asked for a saved session")
	}
	if view := plainSetupView(model); strings.Contains(view, "Connect Spotify") {
		t.Fatalf("the Spotify step was shown while restoring:\n%s", view)
	}
	model, cmd = runSetupCmd(t, model, cmd)
	if restores != 1 || !restoresDeadline {
		t.Fatalf("restore calls = %d, bounded deadline = %v", restores, restoresDeadline)
	}
	expectSetupText(t, plainSetupView(model), "Iniciando reproductor...")
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd == nil || cmd() != "player initialized" {
		t.Fatalf("a restored session should open the Player: %q", plainSetupView(model))
	}
	if view := plainSetupView(model); view != "Now Playing" {
		t.Fatalf("restored handoff view = %q", view)
	}
}

func TestSetupRestoreFailureFallsBackToStoredClientID(t *testing.T) {
	const stored = "0123456789abcdef0123456789abcdef"
	started := false
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect:      func(context.Context) (SetupState, error) { return SetupReady, nil },
		LoadClientID: func() string { return stored },
		Restore:      func(context.Context) (CatalogAPI, bool) { return nil, false },
		Authorize: func(_ context.Context, id string, showURL func(string)) (CatalogAPI, error) {
			started = true
			showURL("http://127.0.0.1:8888/callback?state=x")
			return &catalogViewFake{}, nil
		},
		PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
	}, preferences{Language: "en"}, nil)
	model, cmd := runSetupCmd(t, model, model.Init())
	if cmd == nil {
		t.Fatal("the restore hook was never consulted")
	}
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd != nil {
		t.Fatal("a failed restore must wait for the human to confirm the saved Client ID")
	}
	expectSetupText(t, plainSetupView(model), "Saved Client ID: 0123…cdef")
	model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("a failed restore with a stored Client ID should authorize on Enter")
	}
	expectSetupText(t, plainSetupView(model), "Waiting for Spotify authorization")
	model, cmd = runSetupCmd(t, model, cmd)
	if !started {
		t.Fatal("authorization never started after a failed restore")
	}
	expectSetupText(t, plainSetupView(model), "http://127.0.0.1:8888/callback", "e: edit Client ID")
	model, _ = model.Update(setupRunes("e"))
	expectSetupText(t, plainSetupView(model), "Connect Spotify", "Saved Client ID: 0123…cdef")
}

func TestSetupRestoreFailureWithoutClientIDShowsInstructions(t *testing.T) {
	authorized := false
	player := &catalogViewFake{}
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect: func(context.Context) (SetupState, error) { return SetupReady, nil },
		Restore: func(context.Context) (CatalogAPI, bool) { return player, false },
		Authorize: func(context.Context, string, func(string)) (CatalogAPI, error) {
			authorized = true
			return nil, errors.New("unexpected authorization")
		},
		PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
	}, preferences{Language: "en"}, nil)
	model, cmd := runSetupCmd(t, model, model.Init())
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd != nil || authorized {
		t.Fatal("authorization started without a stored Client ID")
	}
	expectSetupText(t, plainSetupView(model), "Connect Spotify", "Client ID: [_]", "Waiting for the Client ID")
}

func TestSetupRestoreIgnoresIncompleteResult(t *testing.T) {
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect:               func(context.Context) (SetupState, error) { return SetupReady, nil },
		ClientID:              "0123456789abcdef0123456789abcdef",
		Restore:               func(context.Context) (CatalogAPI, bool) { return nil, true },
		Authorize:             func(context.Context, string, func(string)) (CatalogAPI, error) { return &catalogViewFake{}, nil },
		PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
	}, preferences{}, nil)
	model, cmd := runSetupCmd(t, model, model.Init())
	model, cmd = runSetupCmd(t, model, cmd)
	if cmd != nil {
		t.Fatal("an incomplete restore must wait for confirmation")
	}
	model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("an incomplete restore should fall through to authorization on Enter")
	}
}

func TestSetupSpotifyEditCancelsPendingAuthorization(t *testing.T) {
	const stored = "0123456789abcdef0123456789abcdef"
	cancelled := make(chan struct{})
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect:  func(context.Context) (SetupState, error) { return SetupReady, nil },
		ClientID: stored,
		Authorize: func(ctx context.Context, _ string, _ func(string)) (CatalogAPI, error) {
			<-ctx.Done()
			close(cancelled)
			return nil, ctx.Err()
		},
		PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
	}, preferences{Language: "en"}, nil)
	model, cmd := runSetupCmd(t, model, model.Init())
	if cmd != nil {
		t.Fatal("authorization must wait for confirmation")
	}
	model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("confirming the saved Client ID should start authorization")
	}
	// The command only returns once the pending attempt is cancelled.
	results := make(chan tea.Msg, 1)
	go func() { results <- cmd() }()
	model, _ = model.Update(setupRunes("e"))
	select {
	case <-cancelled:
	case <-time.After(5 * time.Second):
		t.Fatal("editing the Client ID did not cancel the pending authorization")
	}
	expectSetupText(t, plainSetupView(model), "Connect Spotify", "Saved Client ID: 0123…cdef")
	select {
	case msg := <-results:
		model, cmd = model.Update(msg)
		if cmd != nil {
			t.Fatal("a cancelled attempt moved the wizard")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the cancelled attempt never finished")
	}
	expectSetupText(t, plainSetupView(model), "Saved Client ID: 0123…cdef")
}

func TestSetupRejectedClientIDIsForgotten(t *testing.T) {
	const stored = "0123456789abcdef0123456789abcdef"
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect:  func(context.Context) (SetupState, error) { return SetupReady, nil },
		ClientID: stored,
		Authorize: func(context.Context, string, func(string)) (CatalogAPI, error) {
			return nil, spotify.ErrClientIDRejected
		},
		PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
	}, preferences{Language: "en"}, nil)
	model, _ = runSetupCmd(t, model, model.Init())
	model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model, _ = runSetupCmd(t, model, cmd)
	if view := plainSetupView(model); strings.Contains(view, "0123…cdef") {
		t.Fatalf("a rejected Client ID was offered again:\n%s", view)
	}
	expectSetupText(t, plainSetupView(model), "32 hex characters")
}

// TestSetupClassicFooterKeepsActionFirst fija el pie clásico y pequeño
// (T5, S6): la salida se lee con la acción primero, unida a las demás teclas
// por « | », y los avisos de idioma y tema se retiran enteros bajo 60 columnas.
func TestSetupClassicFooterKeepsActionFirst(t *testing.T) {
	for _, probe := range []struct {
		name, language, want, gone string
	}{
		{"english", "en", "Enter: start | Quit: Esc", "Esc:"},
		{"spanish", "es", "Enter: iniciar | Salir: Esc", "Esc:"},
	} {
		t.Run(probe.name, func(t *testing.T) {
			model := NewSetupModelWithPreferences(context.Background(), SetupService{
				Inspect: func(context.Context) (SetupState, error) { return SetupNeedsKey, nil },
			}, preferences{Language: probe.language}, nil)
			model, _ = runSetupCmd(t, model, model.Init())
			model, _ = model.Update(tea.WindowSizeMsg{Width: 40, Height: 12})
			clean := plainSetupView(model)
			if !strings.Contains(clean, probe.want) {
				t.Errorf("classic footer misses %q:\n%s", probe.want, clean)
			}
			if strings.Contains(clean, probe.gone) {
				t.Errorf("classic footer still uses the key-first exit %q:\n%s", probe.gone, clean)
			}
		})
	}
}

func textKey(text string) tea.KeyPressMsg {
	var code rune
	if r, size := utf8.DecodeRuneInString(text); size == len(text) && size > 0 {
		code = r
	}
	return tea.KeyPressMsg{Code: code, Text: text}
}

func plainSetupView(model tea.Model) string { return ansi.Strip(model.View().Content) }
