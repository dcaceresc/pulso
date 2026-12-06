package ui

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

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

// El catálogo ya no se puede omitir: F4 (con o sin Alt) y `s` no dejan el paso
// del catálogo en ninguno de sus estados, no inician ni cancelan la autorización
// y la pantalla conserva `e` y `Esc` como únicas salidas del paso (S5).
func TestSetupCatalogKeysCannotSkipTheRequiredStep(t *testing.T) {
	catalogTestStore(t)
	const stored = "0123456789abcdef0123456789abcdef"
	for _, state := range []string{"client", "saved", "pending", "failed"} {
		t.Run(state, func(t *testing.T) {
			cancelled := make(chan struct{})
			authorizations := 0
			service := SetupService{
				Inspect: func(context.Context) (SetupState, error) { return SetupReady, nil },
				Authorize: func(ctx context.Context, _ string, _ func(string)) (CatalogAPI, error) {
					authorizations++
					if state == "pending" {
						<-ctx.Done()
						close(cancelled)
						return nil, ctx.Err()
					}
					if state == "failed" {
						return nil, errors.New("offline")
					}
					return &catalogViewFake{}, nil
				},
				PlayerWithPreferences: func(int, int, preferences, CatalogAPI) tea.Model { return setupTestPlayer{} },
			}
			if state != "client" {
				service.ClientID = stored
			}
			model := NewSetupModelWithPreferences(context.Background(), service, preferences{}, nil)
			model, _ = runSetupCmd(t, model, model.Init())
			if state != "client" {
				model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
				if cmd == nil {
					t.Fatal("confirming the saved Client ID should start authorization")
				}
				if state == "pending" {
					attempt := model.(*setupModel).spotifyAttempt
					model, _ = model.Update(setupSpotifyMsg{attempt: attempt, url: "http://127.0.0.1:8899/callback?state=fixture"})
				} else if state == "failed" {
					model, _ = runSetupCmd(t, model, cmd)
				}
			} else {
				expectSetupText(t, plainSetupView(model), "Spotify catalog", "STEP 4 OF 4 · REQUIRED",
					"Without the catalog", "does not finish until", "Client ID: [_]", spotify.RedirectHint())
			}
			// Fuera del campo, la única salida del paso es `e` y `Esc` (S5).
			if state == "pending" || state == "failed" {
				expectSetupText(t, plainSetupView(model), "e: edit Client ID", "Quit: Esc")
			} else {
				expectSetupText(t, plainSetupView(model), "Quit: Esc")
			}
			for _, banned := range []string{"F4", "s: skip", "Continue without catalog", "Optional.", "Playback works without it"} {
				if strings.Contains(plainSetupView(model), banned) {
					t.Fatalf("%s screen offers a skip with %q:\n%s", state, banned, plainSetupView(model))
				}
			}
			attempt := model.(*setupModel).spotifyAttempt
			for _, key := range []tea.KeyPressMsg{
				{Code: tea.KeyF4},
				{Code: tea.KeyF4, Mod: tea.ModAlt},
				setupRunes("s"),
				setupRunes("S"),
			} {
				var cmd tea.Cmd
				model, cmd = model.Update(key)
				if cmd != nil || model.(*setupModel).phase != setupSpotify || plainSetupView(model) == "Now Playing" {
					t.Fatalf("%v left the required catalog step: %q", key, plainSetupView(model))
				}
				if got := model.(*setupModel).spotifyAttempt; got != attempt {
					t.Fatalf("%v restarted the authorization as attempt %d", key, got)
				}
			}
			if authorizations > 1 {
				t.Fatalf("skip keys started %d authorizations", authorizations-1)
			}
			if state == "pending" {
				select {
				case <-cancelled:
					t.Fatal("a skip key cancelled the pending authorization")
				case <-time.After(50 * time.Millisecond):
				}
			}
		})
	}
}

// Las letras del campo son texto: ninguna tecla de texto omite nada dentro del
// Client ID ni un pegado lo hace, y ya no existe ninguna tecla de omisión (S5).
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
	for _, key := range []tea.Msg{setupRunes("s"), setupRunes("e"), tea.PasteMsg{Content: "s"}} {
		if _, cmd := model.Update(key); cmd != nil {
			t.Fatalf("%q left the Client ID field", key)
		}
	}
	expectSetupText(t, plainSetupView(model), "Client ID: [ses_]")
	if strings.Contains(plainSetupView(model), "F4") || strings.Contains(plainSetupView(model), "s: skip") {
		t.Fatalf("the catalog field still offers a skip:\n%s", plainSetupView(model))
	}
	if authorizations != 0 {
		t.Fatalf("typing in the field started %d authorizations", authorizations)
	}
}

func TestSetupCatalogEditsSavedClientIDBeforeAuthorization(t *testing.T) {
	catalogTestStore(t)
	const stored = "0123456789abcdef0123456789abcdef"
	const replacement = "fedcba9876543210fedcba9876543210"
	var authorizedID string
	model := NewSetupModelWithPreferences(t.Context(), SetupService{
		Inspect:  func(context.Context) (SetupState, error) { return SetupReady, nil },
		ClientID: stored,
		Authorize: func(_ context.Context, id string, _ func(string)) (CatalogAPI, error) {
			authorizedID = id
			return &catalogViewFake{}, nil
		},
	}, preferences{Language: "es"}, nil)
	model, _ = runSetupCmd(t, model, model.Init())
	model, _ = model.Update(tea.WindowSizeMsg{Width: 60, Height: 22})
	view := plainSetupView(model)
	expectSetupText(t, view, "Continuar", "e: Editar ID")
	if strings.Index(view, "e: Editar ID") < strings.Index(view, "Continuar") {
		t.Fatalf("edit should be offered below continue:\n%s", view)
	}

	model, cmd := model.Update(setupRunes("e"))
	if cmd != nil || model.(*setupModel).service.ClientID != stored {
		t.Fatal("opening the editor started authorization or changed the saved ID")
	}
	expectSetupText(t, plainSetupView(model), "Client ID: [_]")
	model, _ = model.Update(tea.PasteMsg{Content: replacement})
	model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("confirming the replacement did not request authorization")
	}
	_, _ = runSetupCmd(t, model, cmd)
	if authorizedID != replacement {
		t.Fatal("authorization did not use the replacement ID")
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
	model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("confirming the saved Client ID should start authorization")
	}
	attempt := model.(*setupModel).spotifyAttempt
	results := make(chan tea.Msg, 1)
	go func() { results <- cmd() }()
	model, second := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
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
	model, _ = model.Update(setupRunes("e"))
	select {
	case <-cancelled:
	case <-time.After(5 * time.Second):
		t.Fatal("editing did not cancel the pending attempt")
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
	model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("confirming the saved Client ID should start authorization")
	}
	pending := setupFlat(plainSetupView(model))
	expectSetupText(t, pending, "asking your system to open the approval page", "e: edit Client ID")
	for _, banned := range []string{"Playback works without it", "s: skip", "F4", "Continue without catalog"} {
		if strings.Contains(pending, banned) {
			t.Fatalf("pending screen offers a skip with %q:\n%s", banned, pending)
		}
	}
	for _, unwanted := range []string{"If the browser did not open", "http://127.0.0.1"} {
		if strings.Contains(pending, unwanted) {
			t.Fatalf("pending screen promised %q without evidence:\n%s", unwanted, pending)
		}
	}
	attempt := model.(*setupModel).spotifyAttempt
	model, _ = model.Update(setupSpotifyMsg{attempt: attempt, url: "http://127.0.0.1:8899/callback?state=fixture"})
	expectSetupText(t, plainSetupView(model), "http://127.0.0.1:8899/callback?state=fixture")
	expectSetupText(t, setupFlat(plainSetupView(model)), "If the browser did not open, use this exact link")
	// F4 ya no es una salida: la pantalla del enlace se queda igual.
	before := plainSetupView(model)
	model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyF4})
	if cmd != nil || plainSetupView(model) != before {
		t.Fatalf("F4 left the pending authorization screen:\n%s", plainSetupView(model))
	}
}

// Un fallo del catálogo se queda en el paso: no vuelve a instalar, ni a la
// clave, ni al emparejamiento, no ofrece omisión y conserva `e` y la salida (S5).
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
	model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("confirming the saved Client ID should start authorization")
	}
	model, _ = runSetupCmd(t, model, cmd)
	view := setupFlat(plainSetupView(model))
	expectSetupText(t, view, "did not finish", "e: edit Client ID", "Quit: Esc", "Without the catalog")
	for _, banned := range []string{"F4", "s: skip", "continue without", "Continue without"} {
		if strings.Contains(view, banned) {
			t.Fatalf("a catalog failure offers a skip with %q:\n%s", banned, view)
		}
	}
	expectSetupAction(t, plainSetupView(model), "Retry authorization", "Enter")
	for _, earlier := range []string{"Install Soloist", "Soloist key", "Pair with Spotify"} {
		if strings.Contains(view, earlier) {
			t.Fatalf("a catalog failure showed the earlier step %q:\n%s", earlier, view)
		}
	}
	// Enter vuelve a intentarlo solo después del fallo.
	model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter stopped retrying after a finished failure")
	}
}

// La columna única conserva el campo, la marca de requerido y las salidas en
// terminales normales y compactos, en ambos idiomas, sin ninguna omisión (S5).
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
				model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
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
			view := plainSetupView(model)
			t.Logf("%s %dx%d:\n%s", tc.name, tc.width, tc.height, view)
			expectSetupBounds(t, view, tc.width, tc.height)
			exit := map[string]string{"en": "Quit: Esc", "es": "Salir: Esc"}[tc.language]
			expectSetupText(t, setupFlat(view), exit)
			for _, banned := range []string{"F4", "s: skip", "s: omitir", "Opcional.", "Optional.", "omitir"} {
				if strings.Contains(view, banned) {
					t.Fatalf("%dx%d offers a skip with %q:\n%s", tc.width, tc.height, banned, view)
				}
			}
			if tc.state == "client" {
				expectSetupText(t, setupFlat(view), "Client ID:")
			}
			if tc.state == "saved" {
				choice := map[string][]string{"en": {"Continue", "e: Edit ID"}, "es": {"Continuar", "e: Editar ID"}}[tc.language]
				expectSetupText(t, setupFlat(view), choice...)
			}
			if tc.state == "client" || tc.state == "saved" {
				required := map[string]string{"en": "STEP 4 OF 4 · REQUIRED", "es": "PASO 4 DE 4 · REQUERIDO"}[tc.language]
				expectSetupText(t, setupFlat(view), required)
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
	model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyF2})
	if cmd != nil {
		t.Fatal("changing the language scheduled work")
	}
	expectSetupText(t, setupFlat(plainSetupView(model)), "Catálogo de Spotify", "PASO 4 DE 4 · REQUERIDO",
		"no termina hasta conectar el catálogo")
	model, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyF3})
	if cmd != nil {
		t.Fatal("changing the theme scheduled work")
	}
	expectSetupText(t, setupFlat(plainSetupView(model)), "PASO 4 DE 4 · REQUERIDO")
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
	model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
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
	cases := []struct{ language, notice, guidance, wrapped string }{
		{"en", "Enlarge the terminal to see the authorization link.",
			"use this exact link", "Join the rows without spaces or line breaks:"},
		{"es", "Amplía la terminal para ver el enlace de autorización.",
			"usa este enlace exacto", "Une las filas sin espacios ni saltos de línea:"},
	}
	for _, tc := range cases {
		t.Run(tc.language, func(t *testing.T) {
			model := catalogPendingModel(t, link, preferences{Language: tc.language})
			for _, size := range [][2]int{{30, 10}, {60, 12}} {
				model, _ = model.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				view := plainSetupView(model)
				t.Logf("%s %dx%d:\n%s", tc.language, size[0], size[1], view)
				expectSetupBounds(t, view, size[0], size[1])
				flat := setupFlat(view)
				expectSetupText(t, flat, tc.notice, ": Esc")
				for _, unwanted := range []string{"exact link", "enlace exacto", "https://", "accounts.spotify.com"} {
					if strings.Contains(flat, unwanted) {
						t.Fatalf("%dx%d promised or clipped %q without showing the link:\n%s", size[0], size[1], unwanted, view)
					}
				}
			}
			model, _ = model.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
			view := plainSetupView(model)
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

// En un terminal mínimo las acciones y la marca de requerido mandan sobre
// los detalles del Client ID guardado (S2, S5).
func TestSetupCatalogCompactKeepsRequiredTagBeforeSavedID(t *testing.T) {
	catalogTestStore(t)
	cases := []struct{ language, tag, exit, proceed, edit string }{
		{"en", "STEP 4 OF 4 · REQUIRED", "Quit: Esc", "Enter: Continue", "e: Edit ID"},
		{"es", "PASO 4 DE 4 · REQUERIDO", "Salir: Esc", "Enter: Continuar", "e: Editar ID"},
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
			view := plainSetupView(model)
			t.Logf("%s 24x8:\n%s", tc.language, view)
			expectSetupBounds(t, view, 24, 8)
			flat := setupFlat(view)
			expectSetupText(t, flat, tc.tag, tc.exit, tc.proceed, tc.edit)
			for _, banned := range []string{"Saved Client ID", "Client ID guardado", "F4", "Opcional", "Optional"} {
				if strings.Contains(flat, banned) {
					t.Fatalf("saved-ID details or a skip displaced the required tag:\n%s", view)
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
				model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyF2})
				if saves != 1 {
					t.Fatalf("preference saves = %d, want one", saves)
				}
				model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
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
				view := plainSetupView(model)
				t.Logf("%s %s 80x24:\n%s", state, tc.language, view)
				expectSetupBounds(t, view, 80, 24)
				expectSetupText(t, setupFlat(view), tc.warning)
			})
		}
	}
}
