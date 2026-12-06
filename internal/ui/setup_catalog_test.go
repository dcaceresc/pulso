package ui

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/dcaceresc/pulso/internal/spotify"
)

// catalogTestStore aísla el almacén del Client ID que el flujo guarda al
// confirmar un ID, para no escribir en la configuración real del equipo.
func catalogTestStore(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	}
}

// El catálogo es opcional: F4 continúa sin él desde la primera pantalla, sin
// iniciar la autorización ni abrir el navegador (S3).
func TestSetupCatalogSkipFromClientIDScreen(t *testing.T) {
	authorizations := 0
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect: func(context.Context) (SetupState, error) { return SetupReady, nil },
		Authorize: func(context.Context, string, func(string)) (CatalogAPI, error) {
			authorizations++
			return nil, errors.New("must not authorize")
		},
		PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
	}, preferences{}, nil)
	model, _ = runSetupCmd(t, model, model.Init())
	expectSetupText(t, model.View(), "Spotify catalog", "Optional. Playback already works.",
		"F4: continue without the catalog", "Client ID: [_]", spotify.RedirectHint())
	expectSetupAction(t, model.View(), "Connect catalog", "Enter")
	model, cmd := model.Update(tea.KeyMsg{Type: tea.KeyF4})
	if cmd == nil || cmd() != "player initialized" {
		t.Fatalf("F4 did not open the Player: %q", model.View())
	}
	if authorizations != 0 {
		t.Fatalf("skipping started %d authorizations", authorizations)
	}
	if view := model.View(); view != "Now Playing" {
		t.Fatalf("view after skipping = %q", view)
	}
}

// Con un Client ID guardado la pantalla inicial sigue ofreciendo la salida
// inmediata, sin reutilizar el ID por su cuenta (S3).
func TestSetupCatalogSkipWithSavedClientID(t *testing.T) {
	const stored = "0123456789abcdef0123456789abcdef"
	authorizations := 0
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect:  func(context.Context) (SetupState, error) { return SetupReady, nil },
		ClientID: stored,
		Authorize: func(context.Context, string, func(string)) (CatalogAPI, error) {
			authorizations++
			return nil, errors.New("must not authorize")
		},
		PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
	}, preferences{}, nil)
	model, _ = runSetupCmd(t, model, model.Init())
	expectSetupText(t, model.View(), "Saved Client ID: 0123…cdef", "F4: continue without the catalog")
	expectSetupAction(t, model.View(), "Connect catalog", "Enter")
	model, cmd := model.Update(tea.KeyMsg{Type: tea.KeyF4})
	if cmd == nil || cmd() != "player initialized" {
		t.Fatalf("F4 did not open the Player with a saved Client ID: %q", model.View())
	}
	if authorizations != 0 {
		t.Fatalf("a saved Client ID authorized despite skipping %d times", authorizations)
	}
}

// F4 durante la espera cancela el intento en curso y sus mensajes tardíos no
// mueven el asistente: el jugador se abre sin catálogo una sola vez (S3).
func TestSetupCatalogSkipCancelsPendingAuthorization(t *testing.T) {
	catalogTestStore(t)
	const stored = "0123456789abcdef0123456789abcdef"
	cancelled := make(chan struct{})
	authorizations := 0
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect:  func(context.Context) (SetupState, error) { return SetupReady, nil },
		ClientID: stored,
		Authorize: func(ctx context.Context, _ string, _ func(string)) (CatalogAPI, error) {
			authorizations++
			<-ctx.Done()
			close(cancelled)
			return nil, ctx.Err()
		},
		PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
	}, preferences{}, nil)
	model, _ = runSetupCmd(t, model, model.Init())
	model, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("confirming the saved Client ID should start authorization")
	}
	expectSetupText(t, model.View(), "s: skip", "e: edit Client ID")
	expectSetupAction(t, model.View(), "Continue without catalog", "F4")
	// The command only returns once the pending attempt is cancelled.
	results := make(chan tea.Msg, 1)
	go func() { results <- cmd() }()
	model, playerCmd := model.Update(tea.KeyMsg{Type: tea.KeyF4})
	if playerCmd == nil || playerCmd() != "player initialized" {
		t.Fatalf("F4 did not open the Player while pending: %q", model.View())
	}
	select {
	case <-cancelled:
	case <-time.After(5 * time.Second):
		t.Fatal("F4 did not cancel the pending authorization")
	}
	if authorizations != 1 {
		t.Fatalf("authorizations = %d, want one cancelled attempt", authorizations)
	}
	select {
	case msg := <-results:
		model, follow := model.Update(msg)
		if follow != nil || model.View() != "Now Playing" {
			t.Fatalf("a cancelled attempt moved the wizard: %q", model.View())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the cancelled attempt never finished")
	}
}

// Las letras del campo son texto: `s` no omite nada dentro del Client ID y
// tampoco lo hace un pegado. Solo F4 sale del paso desde el campo (S3).
func TestSetupCatalogDoesNotInterceptFieldCharacters(t *testing.T) {
	authorizations := 0
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect: func(context.Context) (SetupState, error) { return SetupReady, nil },
		Authorize: func(context.Context, string, func(string)) (CatalogAPI, error) {
			authorizations++
			return &catalogViewFake{}, nil
		},
		PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
	}, preferences{}, nil)
	model, _ = runSetupCmd(t, model, model.Init())
	for _, key := range []tea.KeyMsg{setupRunes("s"), setupRunes("e"), {Type: tea.KeyRunes, Runes: []rune("s"), Paste: true}} {
		if _, cmd := model.Update(key); cmd != nil {
			t.Fatalf("%q left the Client ID field", key.String())
		}
	}
	expectSetupText(t, model.View(), "Client ID: [ses_]", "F4: continue without the catalog")
	if authorizations != 0 {
		t.Fatalf("typing in the field started %d authorizations", authorizations)
	}
}

// Enter mientras el intento sigue pendiente no abre una segunda autorización ni
// libera el puerto; el reintento con Enter vuelve a existir tras el fallo (S3).
func TestSetupCatalogEnterPendingStartsNoSecondAuthorization(t *testing.T) {
	catalogTestStore(t)
	const stored = "0123456789abcdef0123456789abcdef"
	cancelled := make(chan struct{})
	authorizations := 0
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect:  func(context.Context) (SetupState, error) { return SetupReady, nil },
		ClientID: stored,
		Authorize: func(ctx context.Context, _ string, _ func(string)) (CatalogAPI, error) {
			authorizations++
			<-ctx.Done()
			close(cancelled)
			return nil, ctx.Err()
		},
		PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
	}, preferences{}, nil)
	model, _ = runSetupCmd(t, model, model.Init())
	model, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("confirming the saved Client ID should start authorization")
	}
	attempt := model.(*setupModel).spotifyAttempt
	results := make(chan tea.Msg, 1)
	go func() { results <- cmd() }()
	model, second := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if second != nil {
		t.Fatal("Enter while pending opened a second authorization")
	}
	if got := model.(*setupModel).spotifyAttempt; got != attempt {
		t.Fatalf("Enter while pending restarted attempt %d as %d", attempt, got)
	}
	select {
	case <-cancelled:
		t.Fatal("Enter while pending cancelled the attempt in flight")
	case <-time.After(50 * time.Millisecond):
	}
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyF4})
	select {
	case <-cancelled:
	case <-time.After(5 * time.Second):
		t.Fatal("skipping did not cancel the pending attempt")
	}
	select {
	case <-results:
	case <-time.After(5 * time.Second):
		t.Fatal("the cancelled attempt never finished")
	}
	// La cancelación sincroniza la lectura con la goroutine de Authorize.
	if authorizations != 1 {
		t.Fatalf("authorizations = %d, want one", authorizations)
	}
}

// El intento de abrir el navegador se explica sin afirmar que ocurrió, y el
// enlace real aparece como respaldo solo cuando existe (S3).
func TestSetupCatalogExplainsBrowserAttemptOnlyWhenLinkExists(t *testing.T) {
	catalogTestStore(t)
	const stored = "0123456789abcdef0123456789abcdef"
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect:               func(context.Context) (SetupState, error) { return SetupReady, nil },
		ClientID:              stored,
		Authorize:             func(context.Context, string, func(string)) (CatalogAPI, error) { return &catalogViewFake{}, nil },
		PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
	}, preferences{}, nil)
	model, _ = runSetupCmd(t, model, model.Init())
	model, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("confirming the saved Client ID should start authorization")
	}
	pending := setupFlat(model.View())
	expectSetupText(t, pending, "asking your system to open the approval page", "Playback works without it", "s: skip")
	expectSetupAction(t, model.View(), "Continue without catalog", "F4")
	for _, unwanted := range []string{"If the browser did not open", "http://127.0.0.1"} {
		if strings.Contains(pending, unwanted) {
			t.Fatalf("pending screen promised %q without evidence:\n%s", unwanted, pending)
		}
	}
	attempt := model.(*setupModel).spotifyAttempt
	model, _ = model.Update(setupSpotifyMsg{attempt: attempt, url: "http://127.0.0.1:8899/callback?state=fixture"})
	expectSetupText(t, model.View(), "http://127.0.0.1:8899/callback?state=fixture")
	expectSetupText(t, setupFlat(model.View()), "If the browser did not open, use this exact link")
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyF4})
}

// Un fallo del catálogo se queda en el paso: no vuelve a instalar, ni a la
// clave, ni al emparejamiento, y conserva las tres salidas (S3).
func TestSetupCatalogFailureStaysInItsStep(t *testing.T) {
	catalogTestStore(t)
	const stored = "0123456789abcdef0123456789abcdef"
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect:  func(context.Context) (SetupState, error) { return SetupReady, nil },
		ClientID: stored,
		Authorize: func(context.Context, string, func(string)) (CatalogAPI, error) {
			return nil, errors.New("offline")
		},
		PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
	}, preferences{}, nil)
	model, _ = runSetupCmd(t, model, model.Init())
	model, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("confirming the saved Client ID should start authorization")
	}
	model, _ = runSetupCmd(t, model, cmd)
	view := setupFlat(model.View())
	expectSetupText(t, view, "did not finish", "e: edit Client ID", "F4: continue without the catalog", "s: skip", "Esc: quit")
	expectSetupAction(t, model.View(), "Retry authorization", "Enter")
	for _, earlier := range []string{"Install Soloist", "Soloist key", "Pair with Spotify"} {
		if strings.Contains(view, earlier) {
			t.Fatalf("a catalog failure showed the earlier step %q:\n%s", earlier, view)
		}
	}
	// Enter vuelve a intentarlo solo después del fallo.
	model, cmd = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter stopped retrying after a finished failure")
	}
}

// La columna única conserva el campo, la marca de opcional y las salidas en
// terminales normales y compactos, en ambos idiomas (S2, S3).
func TestSetupCatalogLayoutFitsTerminalSizes(t *testing.T) {
	catalogTestStore(t)
	const stored = "0123456789abcdef0123456789abcdef"
	cases := []struct {
		name, language, state string
		width, height         int
	}{
		{"client-en", "en", "client", 80, 24},
		{"client-es", "es", "client", 30, 10},
		{"saved-en", "en", "saved", 60, 12},
		{"saved-es", "es", "saved", 80, 24},
		{"pending-en", "en", "pending", 30, 10},
		{"pending-es", "es", "pending", 60, 12},
		{"failed-en", "en", "failed", 80, 24},
		{"failed-es", "es", "failed", 30, 10},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			service := SetupService{
				Inspect: func(context.Context) (SetupState, error) { return SetupReady, nil },
				Authorize: func(context.Context, string, func(string)) (CatalogAPI, error) {
					return nil, errors.New("offline")
				},
				PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
			}
			if tc.state != "client" {
				service.ClientID = stored
			}
			model := NewSetupModelWithPreferences(context.Background(), service, preferences{Language: tc.language}, nil)
			model, _ = runSetupCmd(t, model, model.Init())
			if tc.state == "pending" || tc.state == "failed" {
				var cmd tea.Cmd
				model, cmd = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
				if cmd == nil {
					t.Fatal("confirming the saved Client ID should start authorization")
				}
				if tc.state == "pending" {
					attempt := model.(*setupModel).spotifyAttempt
					model, _ = model.Update(setupSpotifyMsg{attempt: attempt, url: "http://127.0.0.1:8899/callback?state=fixture"})
				} else {
					model, _ = runSetupCmd(t, model, cmd)
				}
			}
			model, _ = model.Update(tea.WindowSizeMsg{Width: tc.width, Height: tc.height})
			view := model.View()
			t.Logf("%s %dx%d:\n%s", tc.name, tc.width, tc.height, view)
			expectSetupBounds(t, view, tc.width, tc.height)
			skip := map[string]string{"en": "F4 / s: skip", "es": "F4 / s: omitir"}[tc.language]
			if tc.state == "client" || tc.state == "saved" || tc.name == "failed-en" {
				skip = map[string]string{"en": "F4: continue without the catalog", "es": "F4: continuar sin el catálogo"}[tc.language]
			}
			exit := map[string]string{"en": "Esc: quit", "es": "Esc: salir"}[tc.language]
			expectSetupText(t, setupFlat(view), skip, exit)
			if tc.state == "client" || tc.state == "saved" {
				expectSetupText(t, setupFlat(view), "Client ID:")
				optional := map[string]string{"en": "Optional. Playback already works.", "es": "Opcional. La reproducción ya funciona."}[tc.language]
				expectSetupText(t, setupFlat(view), optional)
			}
			if tc.state == "pending" {
				const link = "http://127.0.0.1:8899/callback?state=fixture"
				// Un terminal muy estrecho reparte la URL; solo se exige
				// completa cuando cabe entera.
				if tc.width-2 >= len(link) {
					expectSetupText(t, setupFlat(view), link)
				} else {
					expectSetupText(t, setupFlat(view), "8899")
				}
			}
		})
	}
}

// F2 y F3 siguen cambiando idioma y tema dentro del paso, sin autorizar ni
// salir de él (comportamiento anterior conservado).
func TestSetupCatalogPreferencesKeepTheStep(t *testing.T) {
	catalogTestStore(t)
	const stored = "0123456789abcdef0123456789abcdef"
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect:               func(context.Context) (SetupState, error) { return SetupReady, nil },
		ClientID:              stored,
		Authorize:             func(context.Context, string, func(string)) (CatalogAPI, error) { return &catalogViewFake{}, nil },
		PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
	}, preferences{}, nil)
	model, _ = runSetupCmd(t, model, model.Init())
	model, cmd := model.Update(tea.KeyMsg{Type: tea.KeyF2})
	if cmd != nil {
		t.Fatal("changing the language scheduled work")
	}
	expectSetupText(t, setupFlat(model.View()), "Catálogo de Spotify", "Opcional.", "F4: continuar sin el catálogo")
	model, cmd = model.Update(tea.KeyMsg{Type: tea.KeyF3})
	if cmd != nil {
		t.Fatal("changing the theme scheduled work")
	}
	expectSetupText(t, setupFlat(model.View()), "F4: continuar sin el catálogo")
}

// catalogLongLink imita el tamaño real del enlace de aprobación de Spotify
// (393 bytes) sin tocar la red ni abrir el navegador.
func catalogLongLink() string {
	const base = "https://accounts.spotify.com/authorize?client_id=0123456789abcdef0123456789abcdef" +
		"&response_type=code&redirect_uri=http%3A%2F%2F127.0.0.1%3A8888%2Fcallback&state="
	return base + strings.Repeat("x", 393-len(base))
}

// catalogPendingModel llega a la espera de autorización y entrega el enlace
// como si el intento ya lo hubiera informado.
func catalogPendingModel(t *testing.T, link string, p preferences) tea.Model {
	t.Helper()
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect:               func(context.Context) (SetupState, error) { return SetupReady, nil },
		ClientID:              "0123456789abcdef0123456789abcdef",
		Authorize:             func(context.Context, string, func(string)) (CatalogAPI, error) { return &catalogViewFake{}, nil },
		PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
	}, p, nil)
	model, _ = runSetupCmd(t, model, model.Init())
	model, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("confirming the saved Client ID should start authorization")
	}
	attempt := model.(*setupModel).spotifyAttempt
	model, _ = model.Update(setupSpotifyMsg{attempt: attempt, url: link})
	return model
}

// expectCatalogExactLink exige que las filas del enlace, unidas sin separador,
// reproduzcan la URL byte a byte: nada inventado, recortado ni perdido.
func expectCatalogExactLink(t *testing.T, view, want string) {
	t.Helper()
	lines := strings.Split(view, "\n")
	for i := range lines {
		joined := ""
		for j := i; j < len(lines); j++ {
			piece := lines[j]
			if index := strings.Index(piece, "│ "); index >= 0 {
				piece = piece[index+len("│ "):]
			}
			piece = strings.TrimSpace(piece)
			if joined == "" && !strings.HasPrefix(piece, "https://") {
				break
			}
			if !strings.HasPrefix(want, joined+piece) {
				break
			}
			joined += piece
			if joined == want {
				return
			}
		}
	}
	t.Fatalf("the complete authorization link is not rendered byte for byte:\n%s", view)
}

// Con una URL de tamaño real que no cabe, la pantalla pide ampliar la terminal
// en lugar de prometer un enlace que no dibuja; nunca deja un enlace partido
// (S3). Al ampliar aparece el enlace exacto.
func TestSetupCatalogLongApprovalLink(t *testing.T) {
	catalogTestStore(t)
	link := catalogLongLink()
	if len(link) != 393 {
		t.Fatalf("fixture link = %d bytes, want 393", len(link))
	}
	cases := []struct{ language, notice, skip, guidance, wrapped string }{
		{"en", "Enlarge the terminal to see the authorization link.", "F4 / s: skip",
			"use this exact link", "Join the rows without spaces or line breaks:"},
		{"es", "Amplía la terminal para ver el enlace de autorización.", "F4 / s: omitir",
			"usa este enlace exacto", "Une las filas sin espacios ni saltos de línea:"},
	}
	for _, tc := range cases {
		t.Run(tc.language, func(t *testing.T) {
			model := catalogPendingModel(t, link, preferences{Language: tc.language})
			for _, size := range [][2]int{{30, 10}, {60, 12}} {
				model, _ = model.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				view := model.View()
				t.Logf("%s %dx%d:\n%s", tc.language, size[0], size[1], view)
				expectSetupBounds(t, view, size[0], size[1])
				flat := setupFlat(view)
				expectSetupText(t, flat, tc.notice, tc.skip, "Esc:")
				for _, unwanted := range []string{"exact link", "enlace exacto", "https://", "accounts.spotify.com"} {
					if strings.Contains(flat, unwanted) {
						t.Fatalf("%dx%d promised or clipped %q without showing the link:\n%s", size[0], size[1], unwanted, view)
					}
				}
			}
			model, _ = model.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
			view := model.View()
			t.Logf("%s 100x30:\n%s", tc.language, view)
			expectSetupBounds(t, view, 100, 30)
			flat := setupFlat(view)
			if strings.Contains(view, "│") {
				flat = setupGuidedFlat(view)
			}
			expectSetupText(t, flat, tc.guidance, tc.wrapped)
			expectCatalogExactLink(t, view, link)
		})
	}
}

// Alt+F4 no es la tecla F4: no omite el catálogo ni cancela el intento
// pendiente. Solo F4 sin Alt sale del paso (S3).
func TestSetupCatalogAltF4DoesNotSkip(t *testing.T) {
	catalogTestStore(t)
	authorizations := 0
	model := NewSetupModelWithPreferences(context.Background(), SetupService{
		Inspect:  func(context.Context) (SetupState, error) { return SetupReady, nil },
		ClientID: "0123456789abcdef0123456789abcdef",
		Authorize: func(context.Context, string, func(string)) (CatalogAPI, error) {
			authorizations++
			return &catalogViewFake{}, nil
		},
		PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
	}, preferences{}, nil)
	model, _ = runSetupCmd(t, model, model.Init())
	model, cmd := model.Update(tea.KeyMsg{Type: tea.KeyF4, Alt: true})
	if cmd != nil {
		t.Fatalf("Alt+F4 left the catalog step: %q", model.View())
	}
	expectSetupText(t, setupFlat(model.View()), "Spotify catalog", "F4: continue without the catalog")
	if authorizations != 0 {
		t.Fatalf("Alt+F4 started %d authorizations", authorizations)
	}
	model, cmd = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("confirming the saved Client ID should start authorization")
	}
	attempt := model.(*setupModel).spotifyAttempt
	model, cmd = model.Update(tea.KeyMsg{Type: tea.KeyF4, Alt: true})
	if cmd != nil {
		t.Fatal("Alt+F4 cancelled the pending authorization")
	}
	if got := model.(*setupModel).spotifyAttempt; got != attempt {
		t.Fatalf("Alt+F4 restarted attempt %d as %d", attempt, got)
	}
	model, cmd = model.Update(tea.KeyMsg{Type: tea.KeyF4})
	if cmd == nil || cmd() != "player initialized" {
		t.Fatalf("plain F4 did not open the Player: %q", model.View())
	}
}

// En un terminal mínimo la marca de opcional, el campo y las salidas mandan
// sobre los detalles del Client ID guardado (S2, S3).
func TestSetupCatalogCompactKeepsOptionalBeforeSavedID(t *testing.T) {
	catalogTestStore(t)
	cases := []struct{ language, optional, skip, exit string }{
		{"en", "Optional. Playback already works.", "F4: continue without the catalog", "Esc: quit"},
		{"es", "Opcional. La reproducción ya funciona.", "F4: continuar sin el catálogo", "Esc: salir"},
	}
	for _, tc := range cases {
		t.Run(tc.language, func(t *testing.T) {
			model := NewSetupModelWithPreferences(context.Background(), SetupService{
				Inspect:               func(context.Context) (SetupState, error) { return SetupReady, nil },
				ClientID:              "0123456789abcdef0123456789abcdef",
				Authorize:             func(context.Context, string, func(string)) (CatalogAPI, error) { return &catalogViewFake{}, nil },
				PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
			}, preferences{Language: tc.language}, nil)
			model, _ = runSetupCmd(t, model, model.Init())
			model, _ = model.Update(tea.WindowSizeMsg{Width: 24, Height: 8})
			view := model.View()
			t.Logf("%s 24x8:\n%s", tc.language, view)
			expectSetupBounds(t, view, 24, 8)
			flat := setupFlat(view)
			expectSetupText(t, flat, tc.optional, tc.skip, tc.exit, "Client ID:")
			for _, saved := range []string{"Saved Client ID", "Client ID guardado"} {
				if strings.Contains(flat, saved) {
					t.Fatalf("saved-ID details displaced the optional notice:\n%s", view)
				}
			}
		})
	}
}

// Un fallo al guardar las preferencias se sigue viendo en la espera y en el
// fallo del catálogo, en ambos idiomas y en un terminal normal (S3).
func TestSetupCatalogSaveFailureStaysVisible(t *testing.T) {
	catalogTestStore(t)
	cases := []struct{ start, language, warning string }{
		{"es", "en", "Could not save preferences."},
		{"en", "es", "No se pudieron guardar las preferencias."},
	}
	for _, state := range []string{"pending", "failed"} {
		for _, tc := range cases {
			t.Run(state+"-"+tc.language, func(t *testing.T) {
				saves := 0
				service := SetupService{
					Inspect:  func(context.Context) (SetupState, error) { return SetupReady, nil },
					ClientID: "0123456789abcdef0123456789abcdef",
					Authorize: func(context.Context, string, func(string)) (CatalogAPI, error) {
						if state == "failed" {
							return nil, errors.New("offline")
						}
						return &catalogViewFake{}, nil
					},
					PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
				}
				model := NewSetupModelWithPreferences(context.Background(), service, preferences{Language: tc.start},
					func(preferences) error { saves++; return errors.New("preferences are read-only") })
				model, _ = runSetupCmd(t, model, model.Init())
				model, _ = model.Update(tea.KeyMsg{Type: tea.KeyF2})
				if saves != 1 {
					t.Fatalf("preference saves = %d, want one", saves)
				}
				model, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
				if cmd == nil {
					t.Fatal("confirming the saved Client ID should start authorization")
				}
				if state == "failed" {
					model, _ = runSetupCmd(t, model, cmd)
				} else {
					attempt := model.(*setupModel).spotifyAttempt
					model, _ = model.Update(setupSpotifyMsg{attempt: attempt, url: "http://127.0.0.1:8888/callback?state=fixture"})
				}
				model, _ = model.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
				view := model.View()
				t.Logf("%s %s 80x24:\n%s", state, tc.language, view)
				expectSetupBounds(t, view, 80, 24)
				expectSetupText(t, setupFlat(view), tc.warning)
			})
		}
	}
}
