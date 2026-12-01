package ui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

// barModel arma el modelo mínimo que dibuja la barra de estado: idioma, tema,
// reloj fijo y el estado de Soloist que la barra lee.
func barModel(t *testing.T, language, theme string, volumeShownAt time.Time) *playerModel {
	t.Helper()
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
	return &playerModel{
		preferences: preferences{Language: language, Theme: theme},
		clock:       func() time.Time { return at },
		state: playerState{
			Connected: true, Status: "playing", Volume: 85, OptionsKnown: true,
			Shuffle: true, Repeat: "context",
		},
		volumeShownAt: volumeShownAt,
		loaded:        true,
		library:       &libraryState{},
	}
}

// barStyled devuelve la barra estilada y su texto plano, para comparar estilo y
// ancho por separado.
func barStyled(m *playerModel) (styled, plain string) {
	state := m.playerBoxState(120)
	return m.playerBoxStateStyled(state, m.styles()), ansi.Strip(m.playerBoxStateStyled(state, m.styles()))
}

// TestPlayerBarHighlightsActiveModes destaca aleatorio y repetición solo cuando
// están activos, sin tocar el texto que muestran.
func TestPlayerBarHighlightsActiveModes(t *testing.T) {
	bold := lipgloss.NewStyle().Bold(true).Render
	t.Run("shuffle", func(t *testing.T) {
		on, _ := barStyled(barModel(t, "en", "standard", time.Time{}))
		off := barModel(t, "en", "standard", time.Time{})
		off.state.Shuffle = false
		offStyled, _ := barStyled(off)
		if !strings.Contains(on, bold("⇄ on")) {
			t.Fatalf("el aleatorio activo no se destaca: %q", ansi.Strip(on))
		}
		if strings.Contains(offStyled, bold("⇄ off")) {
			t.Fatalf("el aleatorio apagado no debería destacarse: %q", ansi.Strip(offStyled))
		}
	})
	t.Run("repeat", func(t *testing.T) {
		all, _ := barStyled(barModel(t, "en", "standard", time.Time{}))
		off := barModel(t, "en", "standard", time.Time{})
		off.state.Repeat = "off"
		offStyled, _ := barStyled(off)
		if !strings.Contains(all, bold("↻ all")) {
			t.Fatalf("la repetición activa no se destaca: %q", ansi.Strip(all))
		}
		if strings.Contains(offStyled, bold("↻ off")) {
			t.Fatalf("la repetición en off no debería destacarse: %q", ansi.Strip(offStyled))
		}
	})
}

// TestPlayerBarVolumeHighlightExpires verifica que el volumen se destaque solo
// durante unos segundos después del cambio.
func TestPlayerBarVolumeHighlightExpires(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	never := barModel(t, "en", "standard", time.Time{})
	recent := barModel(t, "en", "standard", at.Add(-time.Second))
	stale := barModel(t, "en", "standard", at.Add(-playerFlashFor-time.Second))

	neverStyled, _ := barStyled(never)
	recentStyled, recentPlain := barStyled(recent)
	staleStyled, stalePlain := barStyled(stale)

	if recentStyled == neverStyled {
		t.Fatal("un cambio de volumen reciente no se destaca")
	}
	if staleStyled != neverStyled {
		t.Fatal("el destacado del volumen no vence a los pocos segundos")
	}
	if recentPlain != stalePlain {
		t.Fatalf("el destacado del volumen cambió el texto: %q / %q", recentPlain, stalePlain)
	}
	if !strings.Contains(recentPlain, "85%") {
		t.Fatalf("la barra perdió el valor del volumen: %q", recentPlain)
	}
}

// TestPlayerBarKeepsWidthAcrossThemes fija que los destacados no descuadran la
// barra en ningún tema ni idioma.
func TestPlayerBarKeepsWidthAcrossThemes(t *testing.T) {
	for _, theme := range []string{"standard", "dark", "light"} {
		for _, language := range []string{"en", "es"} {
			for _, width := range []int{120, 80, 40} {
				m := barModel(t, language, theme, time.Time{})
				state := m.playerBoxState(width)
				if got := lipgloss.Width(state); got > width {
					t.Fatalf("%s/%s: la barra mide %d celdas y el hueco es %d", theme, language, got, width)
				}
				styled := m.playerBoxStateStyled(state, m.styles())
				if got, want := lipgloss.Width(ansi.Strip(styled)), lipgloss.Width(state); got != want {
					t.Fatalf("%s/%s: el estilo mide %d celdas y el texto %d", theme, language, got, want)
				}
			}
		}
	}
}

// TestPlayerBarPauseGlyphMatchesTheFamily fija el glifo de pausa junto al de
// reproducción: mismo ancho de celda y sin presentación de emoji.
func TestPlayerBarPauseGlyphMatchesTheFamily(t *testing.T) {
	playing := barModel(t, "en", "standard", time.Time{}).playerBoxState(120)
	paused := barModel(t, "en", "standard", time.Time{})
	paused.state.Status = "paused"
	pausedText := paused.playerBoxState(120)
	if !strings.HasPrefix(playing, "▶ ") {
		t.Fatalf("el estado en reproducción no empieza con ▶: %q", playing)
	}
	if !strings.HasPrefix(pausedText, "❚❚ ") {
		t.Fatalf("el estado en pausa no empieza con ❚❚: %q", pausedText)
	}
	for _, glyph := range []string{"⏸", "\ufe0f"} {
		if strings.Contains(pausedText, glyph) {
			t.Fatalf("la barra conserva el glifo de pausa anterior: %q", pausedText)
		}
	}
	if got := lipgloss.Width("❚❚"); got != 2 {
		t.Fatalf("el glifo de pausa mide %d celdas", got)
	}
}

// TestPlayerBarVolumeFlashKeepsTickingWhilePaused fija que, con la reproducción
// en pausa, el latido siga vivo mientras el volumen está destacado: sin él el
// destacado no vencería hasta la próxima tecla.
func TestPlayerBarVolumeFlashKeepsTickingWhilePaused(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	m := barModel(t, "en", "standard", time.Time{})
	m.ctx = context.Background()
	m.state.Status = "paused"

	if m.tickWanted() {
		t.Fatal("sin cambio de volumen y en pausa, el latido no corre")
	}
	m.volumeShownAt = at.Add(-time.Second)
	if !m.tickWanted() {
		t.Fatal("el destacado del volumen debe mantener el latido mientras dura")
	}
	m.volumeShownAt = at.Add(-playerFlashFor - time.Second)
	if m.tickWanted() {
		t.Fatal("vencido el destacado, el latido vuelve a depender de la reproducción")
	}
}

// TestPlayerPreferencesNoticeExpires fija que el aviso de preferencias guardadas
// aparezca al cambiar un ajuste y se apague solo a los pocos segundos.
func TestPlayerPreferencesNoticeExpires(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	now := at
	m := barModel(t, "en", "standard", time.Time{})
	m.ctx = context.Background()
	m.state.Status = "paused"
	m.clock = func() time.Time { return now }
	m.save = func(preferences) error { return nil }

	if notice := m.playerNoticeText(); strings.Contains(notice, "Preferences saved") {
		t.Fatal("el aviso aparece antes de cambiar un ajuste")
	}
	m.changePreferences(false)
	if notice := m.playerNoticeText(); !strings.Contains(notice, "Preferences saved.") {
		t.Fatalf("el aviso no aparece tras guardar: %q", notice)
	}
	if !m.tickWanted() {
		t.Fatal("con el aviso vigente y en pausa, el latido debe seguir para apagarlo")
	}
	now = at.Add(playerFlashFor + time.Second)
	if notice := m.playerNoticeText(); strings.Contains(notice, "Preferences saved") {
		t.Fatalf("el aviso no se apagó a los pocos segundos: %q", notice)
	}
	if m.tickWanted() {
		t.Fatal("vencido el aviso, el latido vuelve a depender de la reproducción")
	}
}

// TestPlayerPreferencesNoticeReachesTheView fija que el aviso llegue a la vista y
// no solo al texto del aviso: es lo que el usuario mira.
func TestPlayerPreferencesNoticeReachesTheView(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	m := e6DeclaredWorkspace(t).(*playerModel)
	m.width, m.height = 120, 34
	m.preferences.Language = "en"
	m.clock = func() time.Time { return at }
	m.save = func(preferences) error { return nil }
	m.changePreferences(true)
	if view := ansi.Strip(m.View()); !strings.Contains(view, "Preferences saved.") && !strings.Contains(view, "Preferencias guardadas.") {
		t.Fatalf("la vista no muestra el aviso de preferencias guardadas:\n%s", view)
	}
}

// TestPlayerActionNoticesExpire fija los avisos de aleatorio, repetición y
// escritura de lista: aparecen con la acción y se apagan solos a los segundos.
func TestPlayerActionNoticesExpire(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	now := at
	m := barModel(t, "en", "standard", time.Time{})
	m.ctx = context.Background()
	m.state.Status = "paused"
	m.clock = func() time.Time { return now }

	if got := m.shuffleNotice(true); got != "Shuffle on." {
		t.Fatalf("aviso de aleatorio activo = %q", got)
	}
	if got := m.shuffleNotice(false); got != "Shuffle off." {
		t.Fatalf("aviso de aleatorio apagado = %q", got)
	}
	m.state.Repeat = "context"
	if got := m.repeatNotice(); got != "Repeat: all." {
		t.Fatalf("aviso de repetición = %q", got)
	}

	m.setActionNotice(m.shuffleNotice(true))
	if notice := m.playerNoticeText(); notice != "Shuffle on." {
		t.Fatalf("el aviso de la acción no se muestra: %q", notice)
	}
	if !m.tickWanted() {
		t.Fatal("con el aviso vigente y en pausa, el latido debe seguir para apagarlo")
	}
	now = at.Add(playerFlashFor + time.Second)
	if notice := m.playerNoticeText(); strings.Contains(notice, "Shuffle on") {
		t.Fatalf("el aviso de la acción no se apagó: %q", notice)
	}

	m.saveTo.notice, m.saveTo.noticeName, m.saveTo.noticeAt = saveNoticeSaved, "Mi lista", now
	m.saveTo.notice, m.saveTo.noticeName, m.saveTo.noticeAt = saveNoticeSaved, "Mi lista", now
	if notice := m.playerNoticeText(); !strings.Contains(notice, "Saved to Mi lista.") {
		t.Fatalf("el aviso de la lista no se muestra: %q", notice)
	}
	now = now.Add(playerFlashFor + time.Second)
	if notice := m.playerNoticeText(); strings.Contains(notice, "Saved to") {
		t.Fatalf("el aviso de la lista no se apagó: %q", notice)
	}
}
