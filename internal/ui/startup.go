package ui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const startupFrames = "⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏"

type startupTick struct{}
type startupKey struct {
	valid bool
	start tea.Cmd
}
type recoveryExpired struct{ session *setupPairingSession }
type startupPlayer struct {
	player        tea.Model
	width, height int
}

func startupPulse() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg { return startupTick{} })
}

func (m *setupModel) startupStatus() string {
	switch m.phase {
	case setupCheckingKey:
		return m.text("Checking credentials...", "Comprobando credenciales...")
	case setupStarting:
		return m.text("Starting Soloist...", "Arrancando Soloist...")
	case setupRecovering:
		return m.text("Restoring Soloist session...", "Recuperando sesión de Soloist...")
	case setupRestoringSpotify:
		return m.text("Restoring Spotify session...", "Recuperando sesión de Spotify...")
	case setupOpeningPlayer:
		return m.text("Starting player...", "Iniciando reproductor...")
	default:
		return m.text("Checking Soloist...", "Comprobando Soloist...")
	}
}

func (m *setupModel) checkKey() tea.Cmd {
	m.phase = setupCheckingKey
	load, start, ctx := m.service.LoadKey, m.service.Start, m.ctx
	needsStart := m.progress == SetupNeedsKey
	return func() tea.Msg {
		key := load()
		if !strings.HasPrefix(key, "spak_") {
			return startupKey{}
		}
		result := startupKey{valid: true}
		if needsStart {
			result.start = func() tea.Msg { return setupStarted(start(ctx, key) == nil) }
		}
		return result
	}
}

// El mismo observador sigue activo si se agota el plazo y aparece el asistente.
func (m *setupModel) recoverPairing() tea.Cmd {
	watch := m.watchPairing(false)
	m.phase = setupRecovering
	session := m.pairing
	return tea.Batch(watch, tea.Tick(5*time.Second, func(time.Time) tea.Msg {
		return recoveryExpired{session}
	}))
}

func (m *setupModel) startupView() string {
	const icon = "▂▅█▅▂"
	const logo = "█▀▀█ █  █ █    █▀▀▀ █▀▀█\n█  █ █  █ █    █    █  █\n█▀▀▀ █  █ █    ▀▀▀█ █  █\n█    ▀▄▄▀ █▄▄▄ ▄▄▄█ █▄▄█"
	rows := []string{icon, "", "PULSO"}
	if m.width >= lipgloss.Width(logo) && m.height >= 8 {
		rows = append([]string{icon, ""}, strings.Split(logo, "\n")...)
	} else if m.height < 5 {
		rows = []string{"PULSO"}
	}
	palette := m.preferences.Palette(!m.lightBackground)
	accent := lipgloss.NewStyle().Foreground(palette.Accent)
	muted := lipgloss.NewStyle().Foreground(palette.Muted)
	spacing := min(2, m.height-len(rows))
	view := make([]string, m.height)
	top := (m.height - len(rows) - spacing) / 2
	for i, row := range rows {
		row = playerFit(row, m.width)
		left := (m.width - lipgloss.Width(row)) / 2
		view[top+i] = strings.Repeat(" ", left) + accent.Render(row)
	}
	if spacing > 0 {
		frames := []rune(startupFrames)
		status := accent.Render(string(frames[m.startupFrame%len(frames)]))
		if m.width > 2 {
			status += " " + muted.Render(playerFit(m.startupStatus(), m.width-2))
		}
		view[top+len(rows)+spacing-1] = strings.Repeat(" ", (m.width-lipgloss.Width(status))/2) + status
	}
	return strings.Join(view, "\n")
}
