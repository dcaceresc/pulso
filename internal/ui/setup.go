package ui

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"sync"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/dcaceresc/pulso/internal/config"
	"github.com/dcaceresc/pulso/internal/firewall"
	"github.com/dcaceresc/pulso/internal/netcheck"
	"github.com/dcaceresc/pulso/internal/soloist"
	"github.com/dcaceresc/pulso/internal/spotify"
)

type SetupState uint8

const (
	SetupMissing SetupState = iota
	SetupNeedsKey
	SetupAwaitPairing
	SetupReady
)

type setupSpotifyState uint8

const (
	setupSpotifyClientID setupSpotifyState = iota
	setupSpotifySavedID
	setupSpotifyPending
	setupSpotifyFailed
)

// spotifyRestoreTimeout bounds the silent session restore so a slow or missing
// session falls back to the interactive step quickly.
const spotifyRestoreTimeout = 5 * time.Second

type setupSpotifyMsg struct {
	attempt uint64
	url     string
	api     CatalogAPI
	err     error
	done    bool
}

// setupSpotifyRestored reports whether a saved session was usable. It carries
// no error: any failure simply continues with the interactive step.
type setupSpotifyRestored struct {
	clientID string
	api      CatalogAPI
	ok       bool
}

// PairingDiagnosis reúne lo que el asistente sabe del equipo durante el
// emparejamiento: la red local y las reglas que faltan en el cortafuegos.
type PairingDiagnosis struct {
	Network  netcheck.Report
	Firewall firewall.Plan
}

// SetupApplyResult informa el resultado de un comando de reglas ejecutado en la
// terminal real. Es el mensaje que debe devolver el gancho Apply.
type SetupApplyResult struct {
	Argv []string
	Err  error
}

type SetupService struct {
	Inspect func(context.Context) (SetupState, error)
	Watch   func(context.Context, func(string) bool) error
	Install func(context.Context) error
	// InstallTarget devuelve la ruta que usa el instalador para mostrarla en
	// las fases de instalación. Si falla, la pantalla omite la ruta (S1).
	InstallTarget         func() (string, error)
	Start                 func(context.Context, string) error
	Player                func(width, height int) tea.Model
	PlayerWithPreferences func(width, height int, p config.Preferences, api CatalogAPI) tea.Model
	Authorize             func(context.Context, string, func(string)) (CatalogAPI, error)
	Restore               func(context.Context) (CatalogAPI, bool)
	ClientID              string
	LoadClientID          func() string
	// LoadKey devuelve la clave guardada, o "" cuando no hay ninguna. Con una
	// clave guardada y Soloist en SetupNeedsKey, el asistente arranca sin pedirla.
	LoadKey func() string
	// SaveKey guarda la clave automáticamente tras un arranque correcto (S2).
	SaveKey func(string) error
	// Diagnose y Apply son opcionales: sin Diagnose el paso de emparejamiento
	// se muestra exactamente como antes y no aparece ninguna tecla nueva.
	Diagnose func(context.Context) (PairingDiagnosis, error)
	Apply    func(argv []string) tea.Cmd
}
type setupDiagnosisMsg struct {
	attempt   uint64
	diagnosis PairingDiagnosis
	err       error
}

type setupPhase uint8

const (
	setupChecking setupPhase = iota
	setupCheckingKey
	setupRecovering
	setupOpeningPlayer
	setupCheckFailed
	setupConfirmInstall
	setupInstalling
	setupInstallFailed
	setupEnterKey
	setupStarting
	setupStartFailed
	setupPairing
	setupPairingChecking
	setupPairingStopped
	setupPairingDetail
	setupRestoringSpotify
	setupDone
	setupSpotify
	setupQuit
)

type setupInspection struct {
	state SetupState
	err   error
}

type setupInstalled uint8

const (
	setupInstallOK setupInstalled = iota
	setupInstallOtherError
	setupInstallPermission
	setupInstallTimeout
)

func setupInstallResult(err error) setupInstalled {
	switch {
	case err == nil:
		return setupInstallOK
	case errors.Is(err, fs.ErrPermission):
		return setupInstallPermission
	case errors.Is(err, context.DeadlineExceeded):
		return setupInstallTimeout
	default:
		return setupInstallOtherError
	}
}

type setupStarted bool

type setupModel struct {
	ctx          context.Context
	service      SetupService
	phase        setupPhase
	progress     SetupState // Last confirmed inspection, retained while rechecking.
	installIssue setupInstalled
	// installTarget es el destino real del instalador, vacío si no se pudo
	// resolver. Nunca se inventa una ruta (S1).
	installTarget string
	// installFrame es el contador absoluto de fotogramas del pulso de
	// instalación. El índice visible es installFrame % installPulseCycle y un
	// contador vencido invalida el latido pendiente (S7).
	installFrame int
	key          []rune
	pairing      *setupPairingSession
	pairingDone  <-chan struct{}
	pairingState setupPairingStatus
	deviceName   string
	// Diagnóstico del emparejamiento. El detail manda sobre la línea resumen;
	// applyQueue y applyFailed sobreviven a la reinspección posterior.
	diagnosis        PairingDiagnosis
	diagnosisErr     error
	diagnosisAttempt uint64
	diagnosed        bool
	pairingReturn    setupPhase
	confirm          bool
	applying         bool
	applyQueue       [][]string
	applyFailed      [][]string
	lightBackground  bool
	preferences      preferences
	spotify          setupSpotifyState
	spotifyURL       string
	spotifyAPI       CatalogAPI
	spotifyDone      bool
	spotifyEvents    chan setupSpotifyMsg
	spotifyAttempt   uint64
	cancelAuth       context.CancelFunc
	clientID         []rune
	clientIssue      bool
	save             func(preferences) error
	saveFailed       bool
	settings         settingsPanel
	// keyIssue marca una clave pegada que no empieza por spak_ (S7).
	keyIssue bool
	// startedKey conserva la clave recién usada hasta guardarla tras un arranque
	// correcto; keyLoaded distingue una clave cargada del almacén, que no se
	// vuelve a guardar.
	startedKey string
	keyLoaded  bool
	// keySaveFailed avisa en el emparejamiento de que el almacén rechazó la clave
	// recién escrita (S3).
	keySaveFailed bool
	width         int
	height        int
	// entering sigue la entrada automática: comprobar Soloist, arrancarlo con la
	// clave guardada y restaurar la sesión de Spotify se muestran como una sola
	// pantalla hasta el reproductor. Las teclas solo la terminan cuando una fase
	// necesita intervención; desde ahí cada fase recupera su propia pantalla.
	entering         bool
	startupFrame     int
	startupAnimating bool
}

func NewSetupModel(ctx context.Context, service SetupService) tea.Model {
	return NewSetupModelWithPreferences(ctx, service, config.DefaultPreferences(), nil)
}

func NewSetupModelWithPreferences(ctx context.Context, service SetupService, p config.Preferences, save func(config.Preferences) error) tea.Model {
	return &setupModel{ctx: ctx, service: service, phase: setupChecking, entering: true, width: 80, height: 24, preferences: p.Normalized(), save: save}
}

func (m *setupModel) Init() tea.Cmd {
	inspect, ctx := m.service.Inspect, m.ctx
	return func() tea.Msg {
		state, err := inspect(ctx)
		return setupInspection{state, err}
	}
}

func (m *setupModel) recheck() tea.Cmd {
	m.phase = setupChecking
	return m.Init()
}

func (m *setupModel) beginPairing(recovering bool) tea.Cmd {
	return tea.Batch(m.watchPairing(recovering), m.beginPairingDiagnosis())
}

func (m *setupModel) watchPairing(recovering bool) tea.Cmd {
	m.phase = setupPairing
	m.pairingState, m.deviceName = setupPairingWaiting, ""
	if recovering {
		m.pairingState = setupPairingReconnecting
	}
	if m.service.Watch != nil {
		ctx, cancel := context.WithCancel(m.ctx)
		session := &setupPairingSession{cancel, make(chan setupPairingUpdate), make(chan struct{})}
		go session.run(ctx, m.pairingDone, m.service, recovering)
		m.pairing, m.pairingDone = session, session.done
		return nextSetupPairingUpdate(session)
	}
	return nil
}

// pairingLevel clasifica el diagnóstico en tres niveles. El resumen del paso de
// emparejamiento empieza con el nivel para que se vea de un vistazo si hay algo
// que revisar antes de tocar el teléfono.
type pairingLevel uint8

const (
	pairingClear   pairingLevel = iota // nada que revisar
	pairingReview                      // hay un riesgo, pero el emparejamiento puede funcionar
	pairingBlocked                     // falta una regla y el teléfono no puede conectar
)

// pairingLevelOf clasifica un diagnóstico. El rojo manda sobre el ámbar: una
// regla ausente explica por sí sola que el teléfono no conecte. Un error de
// diagnóstico nunca es verde, porque no hay datos que lo justifiquen.
func pairingLevelOf(d PairingDiagnosis, err error) pairingLevel {
	for _, finding := range d.Firewall.Findings {
		switch finding.Kind {
		case firewall.MDNSMissing, firewall.ServiceMissing:
			return pairingBlocked
		case firewall.Unverifiable:
			if d.Firewall.Backend != firewall.BackendWindows {
				return pairingBlocked
			}
		}
	}
	if err != nil || d.Network.Ambiguous() || len(d.Network.Virtual) > 0 {
		return pairingReview
	}
	for _, finding := range d.Firewall.Findings {
		switch finding.Kind {
		case firewall.Inactive, firewall.Active:
		default:
			// Un hallazgo que Pulso no sabe leer se revisa, nunca se ignora.
			return pairingReview
		}
	}
	return pairingClear
}

// pairingLevelWord nombra el nivel. El glifo es el mismo en los tres: el color
// acompaña a la palabra, nunca la sustituye.
func (m *setupModel) pairingLevelWord(level pairingLevel) string {
	switch level {
	case pairingBlocked:
		return m.text("Blocked", "Bloqueado")
	case pairingReview:
		return m.text("Review", "Revisar")
	default:
		return m.text("OK", "OK")
	}
}

// pairingLevelStyle elige el color del nivel con la paleta del tema. El rojo
// reutiliza el error del tema; el verde y el ámbar no existen en la paleta, así
// que se declaran aquí con los colores ANSI de siempre.
func (m *setupModel) pairingLevelStyle(level pairingLevel) lipgloss.Style {
	switch level {
	case pairingBlocked:
		return lipgloss.NewStyle().Foreground(m.preferences.Palette(!m.lightBackground).Error)
	case pairingReview:
		return lipgloss.NewStyle().Foreground(lipgloss.LightDark(!m.lightBackground)(lipgloss.Color("3"), lipgloss.Color("11")))
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.LightDark(!m.lightBackground)(lipgloss.Color("2"), lipgloss.Color("10")))
	}
}

// pairingLevelIndicator compone el indicador con el glifo de marca del proyecto,
// la palabra localizada y el color del nivel.
func (m *setupModel) pairingLevelIndicator(level pairingLevel) string {
	return m.pairingLevelStyle(level).Render(playerMarked(playerMarkNotice, m.pairingLevelWord(level)))
}

// diagnosisOpenable informa si `d` abre algo útil: solo cuando el nivel no es
// verde hay algo que revisar en el detalle.
func (m *setupModel) diagnosisOpenable() bool {
	return m.diagnosed && m.service.Diagnose != nil &&
		pairingLevelOf(m.diagnosis, m.diagnosisErr) != pairingClear
}

// diagnosisApplicable informa si el plan trae comandos que `a` pueda ejecutar.
// Un plan sin comandos (firewalld, nftables) no ofrece `a`.
func (m *setupModel) diagnosisApplicable() bool {
	return m.service.Apply != nil && len(m.diagnosis.Firewall.Commands) > 0
}

// beginPairingDiagnosis lanza la red y el cortafuegos fuera del bucle de la
// interfaz. Sin gancho devuelve nil y la pantalla no cambia.
func (m *setupModel) beginPairingDiagnosis() tea.Cmd {
	if m.service.Diagnose == nil {
		return nil
	}
	m.diagnosisAttempt++
	attempt, diagnose, ctx := m.diagnosisAttempt, m.service.Diagnose, m.ctx
	return func() tea.Msg {
		diagnosis, err := diagnose(ctx)
		return setupDiagnosisMsg{attempt: attempt, diagnosis: diagnosis, err: err}
	}
}

func nextSetupPairingUpdate(session *setupPairingSession) tea.Cmd {
	return func() tea.Msg {
		if update, ok := <-session.updates; ok {
			return update
		}
		return nil
	}
}

func (m *setupModel) cancelPairing() {
	if m.pairing != nil {
		m.pairing.cancel()
		m.pairing = nil
	}
}

// backToKey vuelve al paso de la clave para reemplazar una clave mal escrita.
// El campo empieza vacío: la clave que Soloist ya rechazó no se conserva. El
// reinicio ocurre cuando se envía la clave nueva.
func (m *setupModel) backToKey() {
	m.cancelPairing()
	m.clearKey()
	m.startedKey, m.keyLoaded, m.keyIssue = "", false, false
	m.keySaveFailed = false
	m.pairingState, m.deviceName = setupPairingWaiting, ""
	m.progress, m.phase = SetupNeedsKey, setupEnterKey
}

// openDiagnosis abre el detalle del diagnóstico sin ejecutar nada. Enter
// vuelve al paso desde el que se abrió.
func (m *setupModel) openDiagnosis() {
	m.pairingReturn = m.phase
	m.phase = setupPairingDetail
	m.confirm = false
}

// beginApply encola los comandos del plan actual. Solo la segunda pulsación de
// `a` llega aquí: la primera únicamente pide confirmación.
func (m *setupModel) beginApply() tea.Cmd {
	m.applyQueue = m.applyQueue[:0]
	for _, command := range m.diagnosis.Firewall.Commands {
		m.applyQueue = append(m.applyQueue, append([]string(nil), command.Argv...))
	}
	m.applyFailed = nil
	if len(m.applyQueue) == 0 {
		return nil
	}
	m.applying = true
	return m.nextApply()
}

// nextApply ejecuta el siguiente comando de la cola y vuelve a diagnosticar al
// terminarla, para mostrar lo que sigue faltando.
func (m *setupModel) nextApply() tea.Cmd {
	if len(m.applyQueue) == 0 {
		m.applying = false
		return m.beginPairingDiagnosis()
	}
	argv := m.applyQueue[0]
	m.applyQueue = m.applyQueue[1:]
	apply := m.service.Apply
	if apply == nil {
		m.applyFailed = append(m.applyFailed, argv)
		return m.nextApply()
	}
	if cmd := apply(argv); cmd != nil {
		return cmd
	}
	m.applyFailed = append(m.applyFailed, argv)
	return m.nextApply()
}

func (m *setupModel) openPlayer() (tea.Model, tea.Cmd) {
	m.cancelPairing()
	m.progress, m.phase = SetupReady, setupDone
	var player tea.Model
	switch {
	case m.service.PlayerWithPreferences != nil:
		player = m.service.PlayerWithPreferences(m.width, m.height, m.preferences, m.spotifyAPI)
	case m.service.Player != nil:
		player = m.service.Player(m.width, m.height)
	default:
		return m, nil
	}
	return m.attachPlayer(player)
}

func (m *setupModel) attachPlayer(player tea.Model) (tea.Model, tea.Cmd) {
	m.phase = setupDone
	if model, ok := player.(*playerModel); ok {
		model.lightBackground = m.lightBackground
		model.settings = m.settings
	}
	return player, player.Init()
}

// afterSoloist offers the Spotify catalog sign-in once Soloist is ready. A
// saved session restores silently; search and playlists need their own
// authorization, and playback does not.
func (m *setupModel) afterSoloist() (tea.Model, tea.Cmd) {
	m.progress = SetupReady
	// spotifyDone only means the catalog was authorized: the skip path is gone
	// and every writer pairs it with a real CatalogAPI (S5).
	if m.spotifyDone {
		return m.openPlayer()
	}
	if m.service.Restore != nil {
		return m.restoreSpotify()
	}
	return m.beginSpotify()
}

// restoreSpotify asks the service for a saved session behind a short deadline
// so a slow or missing file never holds the wizard.
func (m *setupModel) restoreSpotify() (tea.Model, tea.Cmd) {
	m.phase = setupRestoringSpotify
	restore, ctx := m.service.Restore, m.ctx
	loadID := m.service.LoadClientID
	return m, func() tea.Msg {
		ctx, cancel := context.WithTimeout(ctx, spotifyRestoreTimeout)
		defer cancel()
		api, ok := restore(ctx)
		result := setupSpotifyRestored{api: api, ok: ok}
		if (!ok || api == nil) && loadID != nil {
			result.clientID = loadID()
		}
		return result
	}
}

// beginSpotify ofrece continuar con el ID guardado o abrir el campo de edición.
func (m *setupModel) beginSpotify() (tea.Model, tea.Cmd) {
	// Internal path unreachable in production: the app always injects an
	// authorizer (internal/app/setup_service.go), so no key or phase can leave
	// the required catalog step unconfigured. It exists only so the focused
	// tests without the hook keep their meaning.
	if m.service.Authorize == nil {
		return m.openPlayer()
	}
	m.phase = setupSpotify
	m.spotify = setupSpotifyClientID
	m.clientID = nil
	if id, valid := spotify.NormalizeClientID(m.service.ClientID); valid {
		m.service.ClientID = id
		m.spotify = setupSpotifySavedID
	}
	return m, nil
}

func (m *setupModel) startSpotify() tea.Cmd {
	m.cancelSpotify()
	m.spotify, m.spotifyURL = setupSpotifyPending, ""
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancelAuth, m.spotifyAttempt = cancel, m.spotifyAttempt+1
	authorize, clientID, attempt := m.service.Authorize, strings.TrimSpace(m.service.ClientID), m.spotifyAttempt
	events := make(chan setupSpotifyMsg, 2)
	m.spotifyEvents = events
	return func() tea.Msg {
		go func() {
			var once sync.Once
			api, err := authorize(ctx, clientID, func(url string) {
				once.Do(func() { events <- setupSpotifyMsg{attempt: attempt, url: url} })
			})
			if err != nil {
				api = nil
			}
			events <- setupSpotifyMsg{attempt: attempt, api: api, err: err, done: true}
		}()
		return <-events
	}
}

// cancelSpotify ends an in-flight authorization attempt and fences off its
// late messages, so editing the Client ID releases the loopback port.
func (m *setupModel) cancelSpotify() {
	if m.cancelAuth != nil {
		m.cancelAuth()
		m.cancelAuth = nil
		m.spotifyAttempt++
	}
	m.spotifyEvents = nil
}

func awaitSpotify(events <-chan setupSpotifyMsg) tea.Cmd {
	return func() tea.Msg {
		if msg, ok := <-events; ok {
			return msg
		}
		return nil
	}
}

func (m *setupModel) applyPreferences(next preferences) {
	m.preferences = next
	m.saveFailed = m.save != nil && m.save(m.preferences) != nil
	m.settings.failed = m.saveFailed
}

func (m *setupModel) clearKey() {
	clear(m.key)
	m.key = nil
}

func (m *setupModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case startupTick:
		if m.entering && entryPhase(m.phase) {
			m.startupFrame++
			return m, startupPulse()
		}
		m.startupAnimating = false
	case startupPlayer:
		if m.phase == setupOpeningPlayer {
			player, cmd := m.attachPlayer(msg.player)
			if msg.width != m.width || msg.height != m.height {
				resized, resize := player.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
				return resized, tea.Batch(cmd, resize)
			}
			return player, cmd
		}
	case startupKey:
		if m.phase != setupCheckingKey {
			return m, nil
		}
		if m.progress == SetupAwaitPairing {
			if msg.valid {
				return m, m.recoverPairing()
			}
			return m, m.beginPairing(false)
		}
		if !msg.valid {
			m.phase = setupEnterKey
			return m, nil
		}
		m.keyLoaded = true
		m.phase = setupStarting
		return m, msg.start
	case recoveryExpired:
		if m.phase == setupRecovering && m.pairing == msg.session {
			m.phase = setupPairing
			m.entering = false
			return m, m.beginPairingDiagnosis()
		}
	case tea.EnvMsg:
		return m, tea.RequestBackgroundColor
	case tea.BackgroundColorMsg:
		m.lightBackground = !msg.IsDark()
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		if m.entering && entryPhase(m.phase) && !m.startupAnimating {
			m.startupAnimating = true
			return m, startupPulse()
		}
		// Un tamaño que oculta parte del aviso invalida la confirmación
		// pendiente: no se puede aceptar lo que ya no se ve (S2).
		if m.confirm && m.phase == setupPairingDetail && !m.applyPreviewVisible() {
			m.confirm = false
		}
		if m.phase == setupInstalling {
			// Un redimensionado reinicia el pulso desde el principio: el latido
			// pendiente queda vencido porque su fotograma ya no coincide (S7).
			m.installFrame = 0
			return m, m.installPulseArm()
		}
	case installPulseTick:
		// El latido solo rearma la cadena mientras la instalación sigue en curso
		// y el fotograma pertenece a la cadena viva: cancelar, fallar, completar,
		// cambiar de fase o redimensionar la dejan de alimentar (S7).
		if m.phase != setupInstalling || msg.frame != m.installFrame {
			return m, nil
		}
		m.installFrame++
		return m, m.installPulseArm()
	case tea.BatchMsg:
		// Los lotes entregan los mensajes de sus órdenes en orden. El bucle de
		// Bubble Tea los reparte fuera de Update; procesarlos aquí mantiene
		// deterministas las pruebas que alimentan el modelo a mano (S7).
		var armed []tea.Cmd
		var next tea.Model = m
		for _, sub := range msg {
			if sub == nil {
				continue
			}
			var cmd tea.Cmd
			next, cmd = next.Update(sub())
			if cmd != nil {
				armed = append(armed, cmd)
			}
		}
		return next, tea.Batch(armed...)
	case setupInspection:
		switch m.phase {
		case setupPairingChecking:
			switch {
			case setupDaemonStopped(msg.state, msg.err):
				m.phase = setupPairingStopped
				return m, m.beginPairingDiagnosis()
			case msg.err == nil && msg.state == SetupReady:
				return m.afterSoloist()
			default:
				return m, m.beginPairing(msg.err != nil)
			}
		case setupChecking:
			m.phase = setupCheckFailed
			if msg.err == nil {
				m.progress = msg.state
				switch msg.state {
				case SetupMissing:
					m.phase = setupConfirmInstall
					m.resolveInstallTarget()
				case SetupNeedsKey:
					// Con una clave guardada y válida, arranca sin volver a pedirla (S5, S7).
					if m.service.LoadKey != nil && m.service.Start != nil {
						return m, m.checkKey()
					}
					m.phase = setupEnterKey
				case SetupAwaitPairing:
					if m.entering && m.service.Watch != nil {
						if m.keyLoaded {
							return m, m.recoverPairing()
						}
						if m.service.LoadKey != nil {
							return m, m.checkKey()
						}
					}
					return m, m.beginPairing(false)
				case SetupReady:
					return m.afterSoloist()
				}
			}
		}
	case setupPairingUpdate:
		// El detalle y la aplicación de reglas no cancelan el vigilante: el
		// emparejamiento sigue funcionando igual que antes.
		if (m.phase == setupRecovering || m.phase == setupPairing || m.phase == setupPairingDetail) && m.pairing == msg.session {
			switch msg.status {
			case setupPairingReady:
				m.cancelPairing()
				return m.afterSoloist()
			case setupPairingDaemonStopped:
				m.cancelPairing()
				m.phase = setupPairingStopped
				return m, m.beginPairingDiagnosis()
			default:
				m.pairingState, m.deviceName = msg.status, msg.device
				return m, nextSetupPairingUpdate(msg.session)
			}
		}
	case setupDiagnosisMsg:
		if msg.attempt == m.diagnosisAttempt {
			m.diagnosis, m.diagnosisErr, m.diagnosed = msg.diagnosis, msg.err, true
		}
	case SetupApplyResult:
		if m.phase == setupPairingDetail && m.applying {
			if msg.Err != nil {
				m.applyFailed = append(m.applyFailed, append([]string(nil), msg.Argv...))
			}
			return m, m.nextApply()
		}
	case setupInstalled:
		if m.phase == setupInstalling {
			if msg == setupInstallOK {
				return m, m.recheck()
			}
			m.installIssue = msg
			m.phase = setupInstallFailed
		}
	case setupStarted:
		if m.phase == setupStarting {
			if msg {
				// Tras un arranque correcto la clave recién escrita se guarda sola
				// (S2). Un fallo se avisa en el emparejamiento sin bloquearlo (S3);
				// la clave cargada del almacén no se vuelve a guardar (S5).
				if !m.keyLoaded && m.startedKey != "" && m.service.SaveKey != nil {
					if err := m.service.SaveKey(m.startedKey); err != nil {
						m.keySaveFailed = true
					}
				}
				m.startedKey = ""
				return m, m.recheck()
			}
			m.startedKey, m.keyLoaded = "", false
			m.phase = setupStartFailed
		}
	case setupSpotifyRestored:
		if m.phase != setupRestoringSpotify {
			break
		}
		if msg.ok && msg.api != nil {
			m.spotifyAPI, m.spotifyDone = msg.api, true
			if create := m.service.PlayerWithPreferences; create != nil && m.entering {
				m.phase = setupOpeningPlayer
				width, height, prefs := m.width, m.height, m.preferences
				return m, func() tea.Msg {
					return startupPlayer{create(width, height, prefs, msg.api), width, height}
				}
			}
			return m.openPlayer()
		}
		if msg.clientID != "" {
			m.service.ClientID = msg.clientID
		}
		return m.beginSpotify()
	case setupSpotifyMsg:
		if m.phase != setupSpotify || msg.attempt != m.spotifyAttempt {
			break
		}
		if !msg.done {
			m.spotifyURL = msg.url
			return m, awaitSpotify(m.spotifyEvents)
		}
		m.cancelSpotify()
		if msg.api != nil {
			m.spotifyAPI, m.spotifyDone = msg.api, true
			return m.openPlayer()
		}
		if errors.Is(msg.err, spotify.ErrClientIDRejected) {
			// A rejected ID must not be retried from the stored copy.
			m.service.ClientID = ""
			m.clientID = nil
			_ = spotify.ClearClientID()
			m.spotify = setupSpotifyClientID
			m.clientIssue = true
			return m, nil
		}
		m.spotify = setupSpotifyFailed
	case tea.PasteMsg:
		if m.settings.open {
			return m, nil
		}
		if m.phase == setupPairingDetail && !m.applying {
			m.confirm = false
		}
		m.editSetupField(msg.Content)
	case tea.KeyPressMsg:
		if m.settings.open && msg.Keystroke() != "ctrl+c" {
			if next, apply := m.settings.update(msg, m.preferences); apply {
				m.applyPreferences(next)
			}
			return m, nil
		}
		if msg.Keystroke() == settingsKey && (!m.entering || !entryPhase(m.phase)) {
			m.confirm = false
			m.settings = openSettings(m.preferences)
			m.settings.failed = m.saveFailed
			return m, nil
		}
		// Las teclas ignoradas y los cambios de preferencias no descubren etapas
		// mientras continúa el arranque automático.
		if !entryPhase(m.phase) {
			m.entering = false
		}
		if m.phase == setupSpotify {
			// El catálogo ya no se omite con ninguna tecla (S5): F4 y las letras
			// no dejan el paso. `e` solo es atajo fuera de la entrada: los
			// caracteres escritos o pegados en el Client ID nunca se interceptan.
			if m.spotify != setupSpotifyClientID && len(msg.Text) == 1 {
				switch msg.Text[0] {
				case 'e', 'E':
					m.cancelSpotify()
					m.spotify, m.clientIssue, m.spotifyURL = setupSpotifyClientID, false, ""
					// Editing starts from an empty field; the saved ID stays a hint.
					m.clientID = nil
					return m, nil
				}
			}
		}
		return m, m.handleKey(msg)
	}
	return m, nil
}

func (m *setupModel) editSetupField(text string) {
	if text == "" {
		return
	}
	switch {
	case m.phase == setupSpotify && m.spotify == setupSpotifyClientID:
		m.clientID = appendSetupText(m.clientID, text)
		m.clientIssue = false
	case m.phase == setupEnterKey || m.phase == setupStartFailed:
		m.key = appendSetupText(m.key, text)
		m.keyIssue = false
	}
}

func appendSetupText(field []rune, text string) []rune {
	for _, r := range text {
		if unicode.IsPrint(r) && !unicode.IsSpace(r) {
			field = append(field, r)
		}
	}
	return field
}

func (m *setupModel) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	if msg.Keystroke() == "esc" || msg.Keystroke() == "ctrl+c" {
		m.clearKey()
		m.startedKey = ""
		m.cancelPairing()
		m.phase = setupQuit
		return tea.Quit
	}

	switch m.phase {
	case setupCheckFailed:
		if msg.Keystroke() == "enter" {
			return m.recheck()
		}
	case setupSpotify:
		if m.spotify == setupSpotifyClientID {
			switch msg.Keystroke() {
			default:
				m.editSetupField(msg.Text)
			case "backspace":
				if n := len(m.clientID); n != 0 {
					m.clientID = m.clientID[:n-1]
				}
			case "enter":
				typed := strings.TrimSpace(string(m.clientID))
				if typed == "" {
					// Reuse a stored ID only on an explicit Enter, never silently.
					typed = strings.TrimSpace(m.service.ClientID)
				}
				id, ok := spotify.NormalizeClientID(typed)
				if !ok {
					m.clientIssue = true
					return nil
				}
				m.clientIssue = false
				m.clientID, m.service.ClientID = nil, id
				_ = spotify.SaveClientID(id)
				return m.startSpotify()
			}
			return nil
		}
		// Enter confirma el ID guardado o reintenta una autorización terminada.
		if msg.Keystroke() == "enter" && (m.spotify == setupSpotifySavedID || m.spotify == setupSpotifyFailed) {
			return m.startSpotify()
		}
	case setupPairing, setupPairingStopped:
		if msg.Keystroke() == "enter" {
			m.cancelPairing()
			m.phase = setupPairingChecking
			return m.Init()
		}
		if msg.Text == "b" || msg.Text == "B" {
			m.backToKey()
			return nil
		}
		if (msg.Text == "d" || msg.Text == "D") && m.diagnosisOpenable() {
			m.openDiagnosis()
			return nil
		}
	case setupPairingDetail:
		if m.applying {
			// Mientras un comando ocupa la terminal, las teclas no encolan otro.
			return nil
		}
		if msg.Keystroke() == "enter" {
			m.confirm = false
			m.phase = m.pairingReturn
			if m.phase != setupPairing && m.phase != setupPairingStopped {
				m.phase = setupPairing
			}
			return m.beginPairingDiagnosis()
		}
		apply := (msg.Text == "a" || msg.Text == "A")
		// Sin el aviso completo a la vista no hay confirmación posible: `a` no
		// arma ni ejecuta nada y cualquier otra tecla cancela (S2).
		if !apply || !m.applyPreviewVisible() {
			m.confirm = false
			return nil
		}
		if !m.confirm {
			m.confirm = true
			return nil
		}
		m.confirm = false
		return m.beginApply()
	case setupConfirmInstall:
		// La oferta conserva Enter y Y. Pegar o pulsar otras teclas no descarga.
		if msg.Keystroke() == "enter" {
			return m.beginInstall()
		}
		if msg.Text == "y" || msg.Text == "Y" {
			return m.beginInstall()
		}
	case setupInstallFailed:
		// Tras un fallo la descarga no se repite con Enter ni con Y: la
		// recuperación es explícita, r para reintentar y c para comprobar.
		if len(msg.Text) == 1 {
			switch msg.Text[0] {
			case 'r', 'R':
				return m.beginInstall()
			case 'c', 'C':
				return m.recheck()
			}
		}
	case setupEnterKey, setupStartFailed:
		switch msg.Keystroke() {
		default:
			m.editSetupField(msg.Text)
		case "backspace":
			if n := len(m.key); n != 0 {
				m.key[n-1] = 0
				m.key = m.key[:n-1]
			}
		case "enter":
			if len(m.key) == 0 {
				return nil
			}
			key := string(m.key)
			// Una clave de Soloist siempre empieza por spak_; antes de arrancar
			// el daemon se avisa y no se guarda nada (S7).
			if !strings.HasPrefix(key, "spak_") {
				m.keyIssue = true
				return nil
			}
			m.keyIssue = false
			m.clearKey()
			m.startedKey, m.keyLoaded = key, false
			m.phase = setupStarting
			start, ctx := m.service.Start, m.ctx
			// Only the command receives the submitted key; its result is sanitized.
			return func() tea.Msg { return setupStarted(start(ctx, key) == nil) }
		}
	}
	return nil
}

type setupScreen struct {
	// heading nombra la tarea de la etapa en la columna única (S2).
	heading                              string
	action, link, status, reason, device string
	// advice acompaña a un fallo de instalación; solo se dibuja si cabe entero.
	advice    string
	summary   string
	hints     []string
	keyPrompt bool
}

// entryPhase marca el trabajo que la entrada automática hace sola: comprobar
// Soloist, arrancarlo y restaurar la sesión. Las demás fases piden algo al
// usuario, así que conservan su propia pantalla.
func entryPhase(phase setupPhase) bool {
	switch phase {
	case setupChecking, setupCheckingKey, setupStarting, setupRecovering, setupRestoringSpotify, setupOpeningPlayer:
		return true
	}
	return false
}

func (m *setupModel) screen() setupScreen {
	var screen setupScreen
	switch m.phase {
	case setupCheckingKey:
		screen.heading = m.text("Soloist key", "Clave de Soloist")
		screen.action, screen.status = m.startupStatus(), m.text("Working", "Trabajando")
	case setupChecking:
		screen.action, screen.status = m.text("Checking Soloist...", "Comprobando Soloist..."), m.text("Working", "Trabajando")
	case setupPairingChecking:
		screen.heading = m.text("Pair with Spotify", "Emparejar con Spotify")
		screen.action, screen.status = m.text("Checking Soloist...", "Comprobando Soloist..."), m.text("Working", "Trabajando")
	case setupRestoringSpotify:
		screen.action, screen.status = m.text("Restoring your Spotify session...", "Restaurando tu sesión de Spotify..."), m.text("Working", "Trabajando")
	case setupCheckFailed:
		screen.action, screen.status = m.text("Could not check Soloist. Try again.", "No se pudo comprobar Soloist. Inténtalo de nuevo."), m.text("Retry needed", "Reintento necesario")
		screen.hints = []string{m.text("Enter: recheck", "Enter: volver a comprobar")}
	case setupConfirmInstall:
		// La acción explícita ya se anuncia en la ayuda; no se repite como
		// pregunta ni como estado de espera (S1).
		screen.action = m.text("Pulso needs Soloist to play audio through the official Spotify client.\n"+
			"Enter downloads the official Spotify build into your user folder. No administrator rights are needed and PATH is not modified.",
			"Pulso necesita Soloist para reproducir audio con el cliente oficial de Spotify.\n"+
				"Enter descarga la compilación oficial de Spotify en tu carpeta de usuario. No necesita permisos de administrador y no modifica el PATH.")
		screen.hints = []string{m.text("Enter: download and install Soloist", "Enter: descargar e instalar Soloist")}
	case setupInstalling:
		screen.action = m.text("Downloading the official Spotify build and installing it in your user folder. This can take a moment depending on your connection.",
			"Descargando la compilación oficial de Spotify e instalándola en tu carpeta de usuario. Puede tardar un poco según tu conexión.")
		screen.status = m.text("Working", "Trabajando")
	case setupInstallFailed:
		screen.action = m.text("Install Soloist manually from the official Spotify downloads.\nPut the executable on your PATH, then recheck.",
			"Instala Soloist manualmente desde las descargas oficiales de Spotify.\nColoca el ejecutable en tu PATH y vuelve a comprobar.")
		screen.link, screen.status = soloist.DownloadsURL, m.text("Retry needed", "Reintento necesario")
		screen.hints = []string{m.text("r: retry install", "r: reintentar instalación"), m.text("c: recheck", "c: volver a comprobar")}
		switch m.installIssue {
		case setupInstallPermission:
			screen.reason = m.text("Cannot write to the install location.", "No se puede escribir en la ubicación de instalación.")
			screen.advice = m.text("Fix write access to that folder.", "Corrige el acceso de escritura a esa carpeta.")
		case setupInstallTimeout:
			screen.reason = m.text("Soloist download timed out.", "Se agotó el tiempo de descarga de Soloist.")
			screen.advice = m.text("Check your connection and retry.", "Revisa tu conexión y reintenta.")
		default:
			screen.reason = m.text("Automatic install failed.", "Error en la instalación automática.")
		}
	case setupEnterKey, setupStartFailed:
		screen.heading = m.text("Soloist key", "Clave de Soloist")
		screen.action = m.text("Soloist is installed. To create your Soloist key:\n"+
			"1. Open https://developer.spotify.com/dashboard/soloist\n"+
			"2. Sign in with your Spotify Premium account.\n"+
			"3. Create a Soloist key and paste it below.",
			"Soloist está instalado. Para crear tu clave de Soloist:\n"+
				"1. Abre https://developer.spotify.com/dashboard/soloist\n"+
				"2. Inicia sesión con tu cuenta de Spotify Premium.\n"+
				"3. Crea una clave de Soloist y pégala aquí.")
		screen.status = m.text("Waiting for key", "Esperando la clave")
		if m.phase == setupStartFailed {
			screen.status = m.text("Retry needed", "Reintento necesario")
		}
		screen.keyPrompt = true
		// El motivo se lee justo encima del campo: el reintento no depende de
		// que quepa toda la guía en un terminal bajo (S2).
		var reasons []string
		if m.phase == setupStartFailed {
			reasons = append(reasons, m.text("Could not start Soloist. Enter your key to retry.",
				"No se pudo iniciar Soloist. Introduce tu clave para reintentar."))
		}
		if m.keyIssue {
			reasons = append(reasons, m.text("A Soloist key starts with spak_. Check the value you pasted.",
				"Una clave de Soloist empieza por spak_. Revisa el valor que pegaste."))
		}
		screen.reason = strings.Join(reasons, "\n")
		screen.hints = []string{m.text("Enter: start", "Enter: iniciar")}
	case setupStarting:
		screen.action, screen.status = m.text("Starting Soloist...", "Iniciando Soloist..."), m.text("Working", "Trabajando")
	case setupPairing:
		screen.heading = m.text("Pair with Spotify", "Emparejar con Spotify")
		// Sin nombre descubierto no se inventa un dispositivo: se indica cómo
		// reconocerlo en Spotify y qué hacer si Soloist ya estaba iniciado (S2).
		deviceStep := m.text("4. Select the Soloist entry Spotify lists; if you started Soloist yourself, use the name you gave it.\n",
			"4. Selecciona la entrada de Soloist que muestra Spotify; si iniciaste Soloist tú mismo, usa el nombre que le diste.\n")
		screen.device = m.text("Device name: unknown.", "Nombre del dispositivo: desconocido.")
		if m.deviceName != "" {
			deviceStep = m.text("4. Select the device shown above.\n", "4. Selecciona el dispositivo que aparece arriba.\n")
			screen.device = m.text("Device: ", "Dispositivo: ") + m.deviceName
		}
		screen.action = m.text("1. Leave Pulso open. On your phone, open Spotify with the same account.\n"+
			"2. Connect both devices to the same local network.\n"+
			"3. Play a song and tap Connect to a device.\n"+deviceStep+
			"5. Pulso opens Now Playing when Spotify connects.\n"+
			"Device missing? Check Wi-Fi, guest network isolation, and VPN settings.",
			"1. Deja Pulso abierto. En tu teléfono, abre Spotify con la misma cuenta.\n"+
				"2. Conecta ambos dispositivos a la misma red local.\n"+
				"3. En reproducción, toca Conectar a un dispositivo.\n"+deviceStep+
				"5. Pulso abre Ahora suena cuando Spotify se conecte.\n"+
				"¿No aparece el dispositivo? Revisa el Wi-Fi, el aislamiento de invitados y la VPN.")
		screen.status = m.text("Waiting for pairing", "Esperando el emparejamiento")
		if m.pairingState == setupPairingReconnecting {
			screen.status = m.text("Reconnecting to Soloist", "Reconectando con Soloist")
			if !m.keySaveFailed {
				screen.reason = m.text("Run pulso doctor if it does not reconnect.", "Ejecuta pulso doctor si no se reconecta.")
			}
		}
		if m.keySaveFailed {
			screen.reason = m.text("Could not save the Soloist key in the system credential store. Enter it again next time.",
				"No se pudo guardar la clave de Soloist en el almacén de credenciales del sistema. La próxima vez vas a tener que escribirla de nuevo.")
		}
		screen.hints, _ = m.pairingHints()
		if m.service.Diagnose != nil {
			screen.summary = m.diagnosisSummary()
		}
	case setupPairingStopped:
		screen.heading = m.text("Pair with Spotify", "Emparejar con Spotify")
		screen.action = m.text("Soloist stopped. Start it again, then press Enter to recheck.",
			"Soloist se detuvo. Inícialo de nuevo y pulsa Enter para volver a comprobar.")
		screen.status = m.text("Soloist stopped", "Soloist detenido")
		screen.hints, _ = m.pairingHints()
		if m.service.Diagnose != nil {
			screen.summary = m.diagnosisSummary()
		}
	case setupPairingDetail:
		screen.heading = m.text("Pairing diagnosis", "Diagnóstico del emparejamiento")
		if m.applying {
			screen.status = m.text("Applying firewall rules...", "Aplicando las reglas del cortafuegos...")
		}
	case setupDone:
		screen.action, screen.status = m.text("Soloist is ready.", "Soloist está listo."), m.text("Setup complete", "Configuración completa")
	}
	if m.saveFailed {
		screen.reason = m.text("Could not save preferences.", "No se pudieron guardar las preferencias.")
	}
	// La salida se anuncia una sola vez: las etapas que ya la incluyen en su
	// pie no la repiten.
	if exit := m.text("Quit: Esc", "Salir: Esc"); len(screen.hints) == 0 || screen.hints[len(screen.hints)-1] != exit {
		screen.hints = append(screen.hints, exit)
	}
	return screen
}

var (
	setupBanner = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("0")).Background(lipgloss.Color("14"))
	setupLabel  = lipgloss.NewStyle().Bold(true)
)

// setupBannerRow pinta el encabezado con el acento del tema y lo recorta al ancho.
func (m *setupModel) setupBannerRow(title string, width int) string {
	palette := m.preferences.Palette(!m.lightBackground)
	banner := lipgloss.NewStyle().Bold(true).Foreground(palette.AccentText).Background(palette.Accent)
	return banner.Width(width).Render(playerFit(title, width))
}

// hintsWithPreferences agrega el acceso a configuración cuando la terminal
// tiene ancho suficiente para mostrarlos en la misma fila.
func (m *setupModel) hintsWithPreferences(hints []string, width int) []string {
	return append(append([]string{}, hints...), m.preferenceHints(width)...)
}

// preferenceHints ofrece la configuración cuando cabe junto a las acciones del paso.
func (m *setupModel) preferenceHints(width int) []string {
	if width < 60 {
		return nil
	}
	return []string{settingsHint(m.preferences)}
}

// pairingHints devuelve las teclas del emparejamiento y el subconjunto que se
// conserva en un terminal bajo: primero el diagnóstico y la salida (S2).
func (m *setupModel) pairingHints() (core, compact []string) {
	core = []string{m.text("Enter: recheck", "Enter: volver a comprobar"), m.text("b: back to the key", "b: volver a la clave")}
	exit := m.text("Quit: Esc", "Salir: Esc")
	compact = []string{exit}
	if m.diagnosisOpenable() {
		diagnostics := m.text("d: diagnostics", "d: diagnóstico")
		core = append(core, diagnostics)
		compact = []string{diagnostics, exit}
	}
	return append(core, exit), compact
}

func (m *setupModel) text(english, spanish string) string {
	return m.preferences.Text(english, spanish)
}

// diagnosisSummary resume el diagnóstico en una sola línea compacta que empieza
// con el nivel. Los datos deciden el texto; los paquetes no traen prosa propia.
func (m *setupModel) diagnosisSummary() string {
	if !m.diagnosed {
		return ""
	}
	indicator := m.pairingLevelIndicator(pairingLevelOf(m.diagnosis, m.diagnosisErr))
	if m.diagnosisErr != nil {
		return indicator + " · " + m.text("Network diagnosis unavailable", "Diagnóstico de red no disponible")
	}
	parts := []string{m.text("Net unknown", "Red desconocida")}
	if lan := m.diagnosis.Network.LAN; lan.IsValid() {
		parts = []string{m.text("Net ", "Red ") + lan.String()}
	}
	switch n := len(m.diagnosis.Network.Virtual); n {
	case 0:
	case 1:
		parts = append(parts, "1 "+m.text("virtual interface", "interfaz virtual"))
	default:
		parts = append(parts, fmt.Sprintf("%d %s", n, m.text("virtual interfaces", "interfaces virtuales")))
	}
	return indicator + " · " + strings.Join(append(parts, m.firewallSummary()), " · ")
}

// firewallSummary elige el hallazgo del cortafuegos que más explica que el
// teléfono no vea el equipo. El detalle muestra todos los hallazgos.
func (m *setupModel) firewallSummary() string {
	blocked := make(map[firewall.Kind]bool, len(m.diagnosis.Firewall.Findings))
	for _, finding := range m.diagnosis.Firewall.Findings {
		blocked[finding.Kind] = true
	}
	if m.diagnosis.Firewall.Backend == firewall.BackendWindows {
		switch {
		case blocked[firewall.MDNSMissing] || blocked[firewall.ServiceMissing]:
			return m.text("inbound blocked by policy", "entrada bloqueada por la política")
		case blocked[firewall.Inactive]:
			return m.text("firewall off on LAN", "cortafuegos inactivo en la LAN")
		default:
			return m.text("firewall check inconclusive", "cortafuegos sin verificar")
		}
	}
	switch {
	case blocked[firewall.ServiceMissing]:
		return m.text("LAN blocked", "LAN bloqueada")
	case blocked[firewall.MDNSMissing]:
		return m.text("discovery blocked", "descubrimiento bloqueado")
	case blocked[firewall.Unverifiable]:
		return m.text("firewall unreadable", "cortafuegos ilegible")
	case m.diagnosis.Firewall.Backend == firewall.BackendNone:
		return m.text("no firewall", "sin cortafuegos")
	default:
		return m.text("LAN allowed", "LAN permitida")
	}
}

// diagnosisCauseLines enumera lo que explica el diagnóstico: la red, las
// interfaces que compiten por el anuncio y cada hallazgo del cortafuegos.
func (m *setupModel) diagnosisCauseLines() []string {
	var lines []string
	if m.diagnosisErr != nil {
		lines = append(lines, m.text("The diagnosis failed. Check the connection and try again.",
			"El diagnóstico falló. Revisa la conexión e inténtalo de nuevo."))
	}
	network := m.diagnosis.Network
	if network.LAN.IsValid() {
		lines = append(lines, m.text("Network: ", "Red: ")+network.LAN.String())
	} else {
		lines = append(lines, m.text("Network: unknown", "Red: desconocida"))
	}
	for _, iface := range network.Virtual {
		lines = append(lines, m.text("Virtual interface: ", "Interfaz virtual: ")+iface.Name+" "+iface.Address.String())
	}
	for _, finding := range m.diagnosis.Firewall.Findings {
		lines = append(lines, m.findingLine(finding))
	}
	// Un detalle sin problemas ni comandos lo dice en lugar de mostrar una lista
	// vacía. Un diagnóstico fallido no promete que no haya nada que corregir.
	if m.diagnosisErr == nil && !m.diagnosisProblems() {
		lines = append(lines, m.text("Nothing to fix. Pairing can still work.",
			"No hay nada que corregir. El emparejamiento puede funcionar."))
	}
	return lines
}

// diagnosisCommandLines separa lo que falló de lo que el plan propone ejecutar.
func (m *setupModel) diagnosisCommandLines() []string {
	var lines []string
	for _, argv := range m.applyFailed {
		lines = append(lines, m.text("Could not apply: ", "No se pudo aplicar: ")+strings.Join(argv, " "))
	}
	for _, command := range m.diagnosis.Firewall.Commands {
		lines = append(lines, "$ "+strings.Join(command.Argv, " "))
	}
	return lines
}

// diagnosisProblems informa si hay algo que corregir: un comando propuesto o un
// hallazgo que no sea solo el estado del cortafuegos.
func (m *setupModel) diagnosisProblems() bool {
	if len(m.diagnosis.Firewall.Commands) > 0 {
		return true
	}
	for _, finding := range m.diagnosis.Firewall.Findings {
		switch finding.Kind {
		case firewall.Inactive, firewall.Active:
		default:
			return true
		}
	}
	return false
}

func (m *setupModel) findingLine(f firewall.Finding) string {
	if f.Backend == firewall.BackendWindows {
		switch f.Kind {
		case firewall.Active:
			return m.text("Firewall active on the LAN interface.", "Cortafuegos activo en la interfaz LAN.")
		case firewall.Inactive:
			return m.text("Firewall inactive on the LAN interface.", "Cortafuegos inactivo en la interfaz LAN.")
		case firewall.Unverifiable:
			return m.text("LAN firewall policy could not be determined.", "No se pudo determinar la política del cortafuegos en la LAN.")
		case firewall.MDNSMissing:
			return m.text("Policy blocks inbound discovery (UDP 5353).", "La política bloquea el descubrimiento entrante (UDP 5353).")
		case firewall.ServiceMissing:
			return fmt.Sprintf(m.text("Policy blocks inbound TCP %d.", "La política bloquea el tráfico entrante TCP %d."), f.Port)
		case firewall.MDNSUnverified:
			return m.text("Discovery (UDP 5353): not verified.", "Descubrimiento (UDP 5353): no verificado.")
		case firewall.ServiceUnverified:
			if f.Port == 0 {
				return m.text("TCP: not verified (Connect port unknown).", "TCP: no verificado (puerto de Connect desconocido).")
			}
			return fmt.Sprintf(m.text("TCP %d: not verified.", "TCP %d: no verificado."), f.Port)
		}
	}
	switch f.Kind {
	case firewall.MDNSMissing:
		return m.text("Discovery (UDP 5353) is blocked.", "El descubrimiento (UDP 5353) está bloqueado.")
	case firewall.ServiceMissing:
		if f.Port != 0 {
			return fmt.Sprintf(m.text("The LAN cannot reach TCP port %d.", "La LAN no puede alcanzar el puerto TCP %d."), f.Port)
		}
		return m.text("The LAN cannot reach this device.", "La LAN no puede alcanzar este dispositivo.")
	case firewall.Unverifiable:
		return m.text("Firewall rules cannot be read.", "No se pueden leer las reglas del cortafuegos.")
	case firewall.Inactive:
		return m.text("No firewall is active.", "No hay un cortafuegos activo.")
	default:
		return m.text("The firewall is active.", "El cortafuegos está activo.")
	}
}

func (m *setupModel) checklist() []string {
	progress := m.progress
	steps := []string{"Soloist", m.text("Key", "Clave"), m.text("Pairing", "Emparejamiento")}
	if m.service.Authorize != nil {
		steps = append(steps, "Spotify")
	}
	for i, step := range steps {
		mark := "[ ] "
		switch {
		case i < int(progress):
			mark = "[x] "
		case i == int(progress):
			mark = "[>] "
		}
		steps[i] = mark + step
	}
	return steps
}

// setupRows lays out static ASCII copy. Keep whole groups together when they fit;
// split long words (usually URLs) rather than clipping them at the right edge.
func setupRows(groups []string, separator string, width int) []string {
	var rows []string
	line := ""
	for _, group := range groups {
		if line != "" && len(line)+len(separator)+len(group) > width {
			rows = append(rows, line)
			line = ""
		}
		for len(group) > width {
			rows = append(rows, group[:width])
			group = group[width:]
		}
		if line != "" {
			line += separator
		}
		line += group
	}
	if line != "" {
		rows = append(rows, line)
	}
	return rows
}

func setupActionRows(label, action string, width int) []string {
	rows := []string{setupLabel.Render(label[:min(width, len(label))])}
	for _, paragraph := range strings.Split(action, "\n") {
		rows = append(rows, setupRows(strings.Fields(paragraph), " ", width)...)
	}
	return rows
}

func (m *setupModel) View() tea.View {
	view := tea.NewView(m.viewText())
	view.AltScreen = true
	return view
}

func (m *setupModel) viewText() string {
	if m.phase == setupQuit || m.width < 1 || m.height < 1 {
		return ""
	}
	if m.settings.open {
		return m.settings.view(m.preferences, m.width, m.height)
	}
	if m.entering && entryPhase(m.phase) {
		return m.startupView()
	}
	// Con espacio suficiente, el navegador de 27 columnas y la tarea comparten
	// el cuerpo; en el preset estrecho los sustituye una línea de orientación.
	if m.setupLayout() != setupLayoutTiny {
		return m.guidedView()
	}
	// La instalación usa una sola columna y no cambia el resto del asistente (S1).
	if installPhase(m.phase) {
		return m.installView()
	}
	// La clave, el emparejamiento y el diagnóstico comparten la columna única (S2).
	if assistantPhase(m.phase) {
		return m.assistantView()
	}
	// El catálogo requerido usa la misma columna única (S5).
	if catalogPhase(m.phase) {
		return m.catalogView()
	}
	inset := 0
	if m.width >= 20 {
		inset = 1
	}
	width := m.width - 2*inset
	indent := strings.Repeat(" ", inset)
	screen, steps := m.screen(), m.checklist()

	title := m.text("Welcome to Pulso", "Bienvenido a Pulso")
	header := []string{m.setupBannerRow(indent+title, m.width)}
	if m.height >= 12 && width >= 25 {
		header = append(header, indent+setupLabel.Render("[ SETUP ]")+"  /  Soloist")
		if m.height >= 18 {
			header = append(header, "")
		}
	}

	status := []string{m.text("STATUS  ", "ESTADO  ") + screen.status}
	if screen.reason != "" {
		status = append(status, screen.reason)
	}
	footer := setupRows(status, "  /  ", width)
	for i, row := range footer {
		footer[i] = setupLabel.Render(row)
	}
	if screen.device != "" {
		footer = append([]string{playerFit(screen.device, width)}, footer...)
	}
	if screen.summary != "" {
		footer = append(footer, playerFit(screen.summary, width))
	}
	hints := m.hintsWithPreferences(screen.hints, width)
	footer = append(footer, setupRows(hints, " | ", width)...)
	footer = footer[max(0, len(footer)-(m.height-1)):]
	room := m.height - len(header) - len(footer)

	var body []string
	if m.width >= 95 && m.height >= 27 {
		const sidebarWidth = 25
		actionWidth := width - sidebarWidth - 3
		actionRows := setupActionRows(m.text("ACTION", "ACCIÓN"), screen.action, actionWidth)
		checklist := append([]string{setupLabel.Render(m.text("PROGRESS", "PROGRESO"))}, steps...)
		for i := 0; i < max(len(actionRows), len(checklist)); i++ {
			left, right := "", ""
			if i < len(actionRows) {
				left = actionRows[i]
			}
			if i < len(checklist) {
				right = checklist[i]
			}
			body = append(body, left+strings.Repeat(" ", actionWidth-lipgloss.Width(left))+" │ "+right)
		}
	} else {
		body = setupRows(steps, "  ", width)
		if m.height >= 18 {
			body = append(body, "")
		}
		body = append(body, setupActionRows(m.text("ACTION", "ACCIÓN"), screen.action, width)...)
	}

	var essential []string
	if screen.link != "" {
		essential = setupRows([]string{screen.link}, "", width)
	}
	if screen.keyPrompt {
		prompt := m.text("Key: ", "Clave: ")
		essential = append(essential, prompt[:min(width, len(prompt))]+strings.Repeat("*", min(len(m.key), 64, max(0, width-len(prompt)))))
	}
	if room > 0 {
		// Give the key field and the official fallback link priority over copy
		// when the terminal is short. Use spare space to pin the footer.
		essential = essential[:min(len(essential), room)]
		actionRoom := room - len(essential)
		const resizeHint = "Resize for details."
		if len(body) > actionRoom && actionRoom > 0 && width >= len(resizeHint) {
			body = append(body[:actionRoom-1], resizeHint)
		} else {
			body = body[:min(len(body), actionRoom)]
		}
		body = append(body, essential...)
		for _, row := range body {
			header = append(header, indent+row)
		}
		for len(header)+len(footer) < m.height {
			header = append(header, "")
		}
	}
	for _, row := range footer {
		header = append(header, indent+row)
	}
	return strings.Join(header, "\n")
}
