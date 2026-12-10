package ui

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/dcaceresc/pulso/internal/config"
	"github.com/dcaceresc/pulso/internal/soloist"
	"github.com/dcaceresc/pulso/internal/spotify"
)

// playerPanel es una zona enfocable del espacio de trabajo. Cada zona tiene su
// propia letra —`l` biblioteca, `/` búsqueda, `c` cola— y `Esc` vuelve a la
// tabla: no hay ciclo de foco. La caja del reproductor no es una zona, así que
// sus teclas de transporte valen desde cualquier zona.
type playerPanel uint8

const (
	playerFocusSidebar playerPanel = iota
	playerFocusTable
	playerFocusSearch
	playerFocusCollection
	playerFocusPlayback
)

const (
	playerWideWidth   = 100 // La caja del reproductor usa su banda alta desde este ancho.
	playerNarrowWidth = 60  // Below this the table and bar keep only their essential columns.
	playerShortTable  = 20  // Below this the table keeps only its title column.
	playerSwitcherKey = 40  // Below this the library switcher uses the short key label.
	playerMinBodyRoom = 4   // Content wins over separator rules in short windows.
	playerSeekStepMS  = 10_000
	playerTickEvery   = time.Second
	// playerFlashFor es lo que duran los avisos y destacados que se apagan solos.
	playerFlashFor = 3 * time.Second
)

// Las bandas de la matriz de tamaños. La primera que cumple manda: la mínima
// recoge además las ventanas cuyo alto no alcanza para la banda de su ancho.
const (
	playerBandInsufficient = iota // Solo el mensaje de tamaño.
	playerBandMinimum             // Fila de contexto y reproductor.
	playerBandCompact             // Selector de biblioteca y tabla.
	playerBandMedium              // Biblioteca y tabla.
	playerBandWide                // Biblioteca, tabla y cola con su contexto.
)

// Las condiciones de la matriz, con un umbral de ancho acumulativo: un alto
// que no llega a la banda de su ancho cae en la siguiente forma más rica que
// quepa, nunca en la más pobre.
const (
	playerMinWidth      = 40 // Por debajo de este ancho solo cabe el mensaje.
	playerMinHeight     = 12
	playerCompactWidth  = 80
	playerCompactHeight = 20
	playerMediumWidth   = 100
	playerMediumHeight  = 26
	playerFullWidth     = 120
	playerFullHeight    = 30
	// La banda mínima conserva la tabla cuando el cuerpo tiene la fila de
	// contexto, el encabezado de la tabla y su regla.
	playerMinimumTableBody = 3
	// El preset panorámico del artboard mide 108 columnas: desde ahí la escena
	// guiada compone biblioteca, tabla y cola en columnas. Por debajo, y siempre
	// sobre el piso compartido con Configuración, la composición es apilada. El
	// piso de filas es el mismo del asistente (S1).
)

// Las zonas con cajas: la biblioteca y la cola tienen ancho fijo y la tabla se
// queda el resto del ancho de la ventana.
const (
	playerLibraryZone  = 25 // Ancho de la caja de la biblioteca en la banda amplia.
	playerLibraryMid   = 24 // Ancho de la caja de la biblioteca en la banda media.
	playerQueueZone    = 30 // Ancho de la caja A CONTINUACIÓN.
	playerZoneGap      = 1  // Columna de separación entre dos cajas.
	playerZoneMinTable = 4  // Por debajo de este ancho la composición no cabe.
	// La biblioteca y la cola guiadas conservan las proporciones del artboard.
)

// La caja del reproductor ocupa el borde inferior: su línea superior lleva el
// estado y dentro van la carátula —o sus iniciales cuando no hay imagen—, el
// título, el artista y el álbum a su lado, y el tiempo con la barra debajo de
// la carátula, hasta el borde. La altura interior
// depende del ancho, para que la tabla sea siempre la que cede filas.
const (
	// Las bandas con carátula reservan su altura y una fila inferior de progreso.
	playerBoxWide    = 8 // Filas interiores desde 100 columnas.
	playerBoxCompact = 5 // Filas interiores desde 80 columnas.
	playerBoxMinimum = 6 // Filas interiores por debajo de 80 columnas.
	// Las ranuras de interfaz no cambian la resolución de origen de Spotify.
	playerArtFirstRow       = 0 // Primera fila interior compartida por todos los modos.
	playerArtWideColumns    = 12
	playerArtWideRows       = 6
	playerArtCompactColumns = 7
	playerArtCompactRows    = 4
	// playerBarMinCells es el ancho mínimo de la línea de la barra: por debajo
	// no se dibuja y la fila queda vacía, con el tiempo igual de completo.
	playerBarMinCells = 4
	playerBoxGutter   = 80 // Por debajo de este ancho la caja no gasta carátula.
	playerBoxMinRoom  = 8  // Por debajo de este ancho no hay caja que dibujar.
)

// artSlot es la ranura de la carátula: las celdas que ocupa en la caja. La
// ranura vacía —cero columnas— es la de una caja que no gasta carátula.
type artSlot struct{ columns, rows int }

// ok distingue la ranura de una caja con sitio de la de una que no lo tiene.
func (s artSlot) ok() bool { return s.columns > 0 && s.rows > 0 }

// pixelWidth y pixelHeight son los píxeles que la ranura dibuja: uno por celda a
// lo ancho y dos por celda a lo alto, porque cada celda lleva un medio bloque.
func (s artSlot) pixelWidth() int  { return s.columns }
func (s artSlot) pixelHeight() int { return s.rows * coverPixelRows }

var (
	playerArtWide    = artSlot{columns: playerArtWideColumns, rows: playerArtWideRows}
	playerArtCompact = artSlot{columns: playerArtCompactColumns, rows: playerArtCompactRows}
	// playerArtSlots son las ranuras de la caja, de la mayor a la menor: la regla
	// elige la primera que cabe en las filas interiores de la banda.
	playerArtSlots = []artSlot{playerArtWide, playerArtCompact}
)

type playerViewState struct {
	state playerState
	ok    bool
}

// savePhase is the step of the playlist edit flow the panel is showing. The
// panel owns the keyboard while it is not idle.
type savePhase uint8

const (
	saveIdle savePhase = iota
	saveChoosing
	// saveConfirming waits for the explicit confirmation a removal needs.
	saveConfirming
	// saveScopeOffered waits for the explicit approval an older read-only session
	// needs before it can change a playlist, and for the same single approval when
	// Spotify rejected the change without naming a playlist this account cannot
	// edit.
	saveScopeOffered
	saveAuthorization
	saveSaving
)

// saveAction is the edit the panel does on the chosen playlist: add the playing
// track or remove one occurrence of a browsed row. The confirmation, the retry
// and the notice wording follow it.
type saveAction uint8

const (
	saveActionAdd saveAction = iota
	saveActionRemove
)

// saveNotice is the outcome of the last attempt: one quiet row that never
// carries a message Spotify sent.
type saveNotice uint8

const (
	saveNoticeNone saveNotice = iota
	saveNoticeSaved
	saveNoticeFailed
	saveNoticeNotEditable
	saveNoticeDeclined
	// saveNoticeNeedsPlaylist explica por qué `x` no tiene nada que quitar.
	saveNoticeNeedsPlaylist
)

// savePanel is the playlist edit panel: the writer the catalog handed over, the
// edit it is doing, the chooser cursor, the playlist already chosen and the last
// notice.
type savePanel struct {
	writer spotify.PlaylistWriter
	phase  savePhase
	action saveAction
	cursor int
	target libraryPlaylist

	authURL string
	// generation fences the answers of one attempt, so a late reply never
	// overwrites a newer one.
	generation uint64
	// retried records that the single retry after an approval was already used.
	retried bool
	// trackURI es la pista confirmada con Enter: el reintento la conserva.
	trackURI string
	// removeTrackURI, removeTrackName y removeSnapshot son la fila confirmada
	// para quitar: la pista, su nombre visible y el snapshot de la lectura donde
	// se eligió. Sin snapshot no hay retirada.
	removeTrackURI, removeTrackName, removeSnapshot string
	// reloading marca que un snapshot viejo obligó a releer la lista: mientras
	// tanto la retirada espera el snapshot nuevo en vez de adivinar.
	reloading bool
	// noticeAt marca cuándo se completó la escritura: el aviso de «guardada» o
	// «quitada» se apaga solo, mientras que los fallos quedan hasta la próxima.
	noticeAt time.Time
	work     context.Context
	cancel   context.CancelFunc
	events   <-chan saveAuthMsg

	notice      saveNotice
	noticeName  string
	noticeTrack string
}

// saveResultMsg carries the answer to one save request, fenced by generation.
type saveResultMsg struct {
	generation uint64
	name       string
	err        error
}

// saveAuthMsg reports the approval link and its eventual result, like the
// wizard's own login-link presentation.
type saveAuthMsg struct {
	generation uint64
	url        string
	writer     spotify.PlaylistWriter
	done       bool
}

// profileSource is the catalog read the top bar needs: the name of the account
// that owns the session. It stays optional so a catalog that cannot answer
// keeps the muted placeholder.
type profileSource interface {
	Profile(context.Context) (string, error)
}

// profileSourceOf accepts a catalog only when it can answer the account name; a
// typed nil catalog stays absent.
func profileSourceOf(api CatalogAPI) profileSource {
	if api == nil {
		return nil
	}
	source, ok := api.(profileSource)
	if !ok {
		return nil
	}
	if value := reflect.ValueOf(source); value.Kind() == reflect.Pointer && value.IsNil() {
		return nil
	}
	return source
}

// playerProfileMsg carries the once-per-catalog account name answer.
type playerProfileMsg struct {
	generation uint64
	name       string
	err        error
}

// discoverNotice es el resultado de la tecla `d`: el aviso que explica por
// qué no hubo reproducción, nunca con un texto de Spotify.
type discoverNotice uint8

const (
	discoverNoticeNone discoverNotice = iota
	// discoverNoticeNoSource significa que esta sesión no tiene un catálogo que
	// sepa pedir recomendaciones.
	discoverNoticeNoSource
	// discoverNoticeNoSeed significa que no hay una pista de Spotify sonando.
	discoverNoticeNoSeed
	// discoverNoticeUnavailable significa que la aplicación de Spotify no conserva
	// acceso a /v1/recommendations.
	discoverNoticeUnavailable
	// discoverNoticeFailed informa de un fallo sin inventar un motivo.
	discoverNoticeFailed
	// discoverNoticeEmpty significa que Spotify no devolvió ninguna pista.
	discoverNoticeEmpty
)

// recommendationSource es la lectura del catálogo que `d` necesita: pistas
// parecidas a la que suena. Es opcional, como el resto de lecturas, así que un
// catálogo que no sabe responder deja la tecla con su explicación.
type recommendationSource interface {
	Recommendations(context.Context, string) ([]libraryTrack, error)
}

// recommendationSourceOf acepta el catálogo solo cuando sabe pedir
// recomendaciones; un catálogo nulo tipado queda ausente.
func recommendationSourceOf(api CatalogAPI) recommendationSource {
	if api == nil {
		return nil
	}
	source, ok := api.(recommendationSource)
	if !ok {
		return nil
	}
	if value := reflect.ValueOf(source); value.Kind() == reflect.Pointer && value.IsNil() {
		return nil
	}
	return source
}

// discoverResultMsg carries the recommendations one `d` asked for, fenced by the
// generation of the request.
type discoverResultMsg struct {
	generation uint64
	tracks     []libraryTrack
	err        error
}

// discoverState es la tecla `d`: el catálogo que sabe pedir recomendaciones, la
// generación que descarta una respuesta vieja, el aviso del último intento y la
// elección de la pista con la que empieza lo que Spotify continúe.
type discoverState struct {
	source     recommendationSource
	notice     discoverNotice
	generation uint64
	// pick elige una pista del resultado: empezar por una elegida al azar es lo
	// que mezcla el descubrimiento. Las pruebas lo reemplazan.
	pick func(int) int
}

type playerModel struct {
	collection       playerCollection
	collectionCursor int
	ctx              context.Context
	cancel           context.CancelFunc
	states           <-chan playerState
	commands         chan<- playerCommand
	state            playerState
	width, height    int
	lightBackground  bool
	preferences      preferences
	save             func(preferences) error
	saved            bool
	pending, loaded  bool
	ended, quit      bool
	busy             bool
	ticking          bool
	wantShuffle      *bool
	wantRepeat       string
	modeSession      uint64

	// The top bar's account name is read once per installed catalog, so a
	// failed read never repeats on every event or keystroke. profileKnown marks
	// that an answer arrived; an empty name then leaves no label at all.
	profile           profileSource
	profileName       string
	profileKnown      bool
	profileAsked      bool
	profileGeneration uint64

	// Workspace focus and the Soloist queue cursor. The library keeps its own
	// per-panel cursors for playlists and their tracks; the search state keeps
	// the cursor of the result table.
	focus         playerPanel
	tableSelected int
	query         string
	library       *libraryState
	search        *searchState
	// help reports whether the full-screen help view owns the keyboard.
	help bool
	// clock is the source of the interpolated playhead; tests replace it.
	clock func() time.Time
	// volumeShownAt marca cuándo se cambió el volumen: la barra lo destaca unos
	// segundos y vuelve al estilo normal sin que quede brillando para siempre.
	volumeShownAt time.Time
	settings      settingsPanel
	// savedAt marca cuándo se guardaron las preferencias, para que el aviso se
	// apague solo en lugar de quedar fijo bajo la caja del reproductor.
	savedAt time.Time
	// actionNotice es el aviso de una acción reciente (aleatorio, repetición): se
	// muestra unos segundos y se apaga solo, igual que el volumen.
	actionNotice   string
	actionNoticeAt time.Time
	// save guarda la pista en reproducción en una lista elegida. Solo tiene
	// sentido con un catálogo que puede escribir; el resto del tiempo la acción
	// no se anuncia ni responde.
	saveTo savePanel
	// discover es la tecla global `d`: pistas parecidas a la que suena, con su
	// propio aviso de una línea.
	discover discoverState
	// covers guarda el mapa URI → URL que anuncian las páginas ya cargadas, la
	// consulta de respaldo y la imagen decodificada: la caja dibuja la carátula
	// cuando llega y, mientras tanto, sus iniciales.
	covers *coverArt
	// graphics decide el protocolo al arrancar y conserva la codificación.
	graphics coverGraphics
	// openBrowser presenta el enlace de aprobación; las pruebas lo reemplazan.
	openBrowser func(string) error
}

func NewPlayerModel(ctx context.Context, states <-chan soloist.State, commands chan<- soloist.Command, width, height int) tea.Model {
	return NewPlayerModelWithPreferences(ctx, states, commands, width, height, config.DefaultPreferences(), nil, "", nil)
}

// NewPlayerModelWithPreferences construye el espacio de reproducción. El
// catálogo de Spotify es obligatorio: mientras no está conectado, la biblioteca
// explica la conexión y la reproducción sigue funcionando (S5, S6).
func NewPlayerModelWithPreferences(ctx context.Context, states <-chan soloist.State, commands chan<- soloist.Command, width, height int, p config.Preferences, save func(config.Preferences) error, clientID string, authorize func(context.Context, string, func(string)) (CatalogAPI, error)) tea.Model {
	return NewPlayerModelWithCatalog(ctx, states, commands, width, height, p, save, nil, authorize, clientID)
}

func NewPlayerModelWithCatalog(ctx context.Context, states <-chan soloist.State, commands chan<- soloist.Command, width, height int, p config.Preferences, save func(config.Preferences) error, api CatalogAPI, authorize func(context.Context, string, func(string)) (CatalogAPI, error), knownClientID string) tea.Model {
	ctx, cancel := context.WithCancel(ctx)
	m := &playerModel{
		ctx: ctx, cancel: cancel, states: states, commands: commands,
		width: width, height: height, preferences: p.Normalized(), save: save,
		focus: playerFocusTable, clock: time.Now,
	}
	clientID := ""
	if authorize != nil {
		clientID = knownClientID
		if clientID == "" {
			clientID = spotify.LoadClientID()
		}
	}
	// The setup handoff passes the authorized catalog; when it can serve
	// library pages the sidebar, the table and the search all read it directly.
	m.library = newLibraryState(ctx, librarySourceOf(api), authorize, clientID)
	m.search = newSearchState(ctx, m.library.source)
	m.collection.source, _ = api.(collectionSource)
	m.profile = profileSourceOf(api)
	m.saveTo.writer = playlistWriterOf(api)
	m.discover = discoverState{source: recommendationSourceOf(api), pick: rand.IntN}
	m.covers = newCoverArt(coverSourceOf(api))
	m.graphics = newCoverGraphics()
	m.openBrowser = spotify.OpenBrowser
	return m
}

// playURI sends a catalog selection to the session currently on screen.
func (m *playerModel) playURI(uri string) {
	// Elegir otra cosa para reproducir reemplaza al `d` que quedó en vuelo.
	m.invalidateDiscover()
	if m.commands == nil || m.ctx.Err() != nil || !m.state.Connected || uri == "" {
		return
	}
	command := playerCommand{Name: "play", URI: uri, SessionID: m.state.SessionID}
	select {
	case <-m.ctx.Done():
	case m.commands <- command:
	default:
		m.busy = true
	}
}

func (m *playerModel) Init() tea.Cmd {
	state := m.awaitState()
	// A handoff that already carries a library loads its first page at once.
	library := m.library.init()
	// The account name is asked once, as soon as an authorized catalog exists.
	return playerCommands(state, library, m.fetchProfile(), m.graphics.start())
}

// playerCommands joins the scheduled requests: no command stays a single
// command, so a view that only awaits state never sees an empty batch.
func playerCommands(commands ...tea.Cmd) tea.Cmd {
	kept := make([]tea.Cmd, 0, len(commands))
	for _, command := range commands {
		if command != nil {
			kept = append(kept, command)
		}
	}
	switch len(kept) {
	case 0:
		return nil
	case 1:
		return kept[0]
	}
	return tea.Batch(kept...)
}

// fetchProfile asks the catalog for the account name at most once per installed
// catalog, so a failure leaves the placeholder without repeating the request.
func (m *playerModel) fetchProfile() tea.Cmd {
	if m.profile == nil || m.profileAsked || m.ctx.Err() != nil {
		return nil
	}
	m.profileAsked = true
	ctx, generation, source := m.ctx, m.profileGeneration, m.profile
	return func() tea.Msg {
		if ctx.Err() != nil {
			return nil
		}
		name, err := source.Profile(ctx)
		return playerProfileMsg{generation: generation, name: name, err: err}
	}
}

// installProfile adopts the catalog that authorization just unlocked and asks
// for the account name again: a new Spotify session may be another account.
func (m *playerModel) installProfile(api CatalogAPI) tea.Cmd {
	source := profileSourceOf(api)
	if source == nil {
		return nil
	}
	m.profile, m.profileName, m.profileKnown, m.profileAsked = source, "", false, false
	m.profileGeneration++
	return m.fetchProfile()
}

// installDiscoverSource adopta el catálogo recién aprobado para `d`; uno que no
// sepa pedir recomendaciones no borra al que ya sabía.
func (m *playerModel) installDiscoverSource(api CatalogAPI) {
	if source := recommendationSourceOf(api); source != nil {
		m.discover.source = source
	}
}

func (m *playerModel) awaitState() tea.Cmd {
	if m.pending || m.ended || m.quit {
		return nil
	}
	m.pending = true
	ctx, states := m.ctx, m.states
	return func() tea.Msg {
		if states == nil || ctx.Err() != nil {
			return playerViewState{}
		}
		select {
		case <-ctx.Done():
			return playerViewState{}
		case state, ok := <-states:
			return playerViewState{state: state, ok: ok && ctx.Err() == nil}
		}
	}
}

func (m *playerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	before := ""
	if _, ok := m.coverGraphicArt(); ok {
		m.viewText()
		before = m.graphics.damage
	}
	sessionBefore, saveBefore, discoverBefore := m.playerSessionNotice(), m.saveNoticeText(), m.discover.notice
	prefsAt, saveAt, discoverGeneration := m.savedAt, m.saveTo.noticeAt, m.discover.generation
	busyBefore := m.busy
	model, cmd := m.update(msg)
	saveNotice, sessionNotice := m.saveNoticeText(), m.playerSessionNotice()
	switch {
	case m.busy && !busyBefore:
		m.setActionNotice(m.text("Controls busy; try again.", "Controles ocupados; inténtalo de nuevo."))
	case m.discover.notice != discoverNoticeNone &&
		(m.discover.notice != discoverBefore || m.discover.generation != discoverGeneration):
		m.setActionNotice(m.discoverNoticeText())
	case saveNotice != "" && (saveNotice != saveBefore || m.saveTo.noticeAt != saveAt):
		m.setActionNotice(saveNotice)
	case m.savedAt != prefsAt && m.saved && m.preferencesNoticeVisible():
		m.setActionNotice(m.text("Preferences saved.", "Preferencias guardadas."))
	case sessionNotice != "" && sessionNotice != sessionBefore:
		m.setActionNotice(sessionNotice)
	}
	if m.playerNoticeText() != "" {
		cmd = playerCommands(cmd, m.armTick())
	}
	if before != "" || m.graphics.active() {
		m.viewText()
		if before != m.graphics.damage {
			// Solo las filas completas cubiertas pueden borrar píxeles gráficos.
			// El progreso situado debajo no invalida la carátula.
			cmd = playerCommands(tea.ClearScreen, cmd)
		}
	}
	return model, cmd
}

func (m *playerModel) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if cmd, handled := m.graphics.report(msg, m.width, m.height); handled {
		return m, cmd
	}
	switch msg := msg.(type) {
	case tea.EnvMsg:
		return m, tea.RequestBackgroundColor
	case tea.BackgroundColorMsg:
		m.lightBackground = !msg.IsDark()
	case tea.WindowSizeMsg:
		// Cambiar de tamaño revalida la confirmación destructiva guiada: si el
		// texto puede dejar de caber, la confirmación se cierra entera y Enter ya
		// no puede quitar nada. Los demás diálogos no se tocan.
		m.invalidateRemovalOnResize(msg.Width, msg.Height)
		m.graphics.resize(msg.Width, msg.Height)
		m.width, m.height = msg.Width, msg.Height
		// Una ventana que crece hasta la ranura de la carátula pide lo que antes
		// no cabía; mientras no quepa, la petición no se hace.
		return m, m.coverRequest()
	case collectionPageMsg:
		m.updateCollection(msg)
		return m, nil
	case libraryAuthMsg, libraryPageMsg:
		auth, isAuth := msg.(libraryAuthMsg)
		// Una autorización solo instala el catálogo si la generación sigue viva.
		accepted := isAuth && auth.done && auth.api != nil && m.library.current(auth.generation)
		page, isPage := msg.(libraryPageMsg)
		currentTracks := isPage && !page.playlistPage && m.library.current(page.generation)
		if currentTracks && page.err == nil {
			m.covers.remember(page.tracks)
		}
		cmd := m.library.update(msg)
		// Authorization can install the library source after startup.
		m.search.source = m.library.source
		// Una página nueva puede alargar la lista que muestra el selector.
		m.saveTo.cursor = playerIndex(m.saveTo.cursor, len(m.library.playlists))
		// Una lista releída tras un snapshot viejo vuelve a armar la confirmación.
		if currentTracks {
			m.reloadRemoval(page)
		}
		if accepted {
			// El catálogo aprobado también trae la mitad de escritura, si la tiene.
			m.saveTo.writer = playlistWriterOf(auth.api)
			// Y con él la consulta de carátula que antes no podía hacerse.
			m.covers.installSource(coverSourceOf(auth.api))
			// Y las recomendaciones que la tecla `d` pide.
			m.installDiscoverSource(auth.api)
			m.collection.source, _ = auth.api.(collectionSource)
			var collection tea.Cmd
			if m.collection.kind != 0 {
				section, kind, parent := m.collection.section, m.collection.kind, m.collection.parent
				m.clearCollection()
				m.collection.section, m.collection.kind, m.collection.parent = section, kind, parent
				collection = m.loadCollection("")
			}
			return m, playerCommands(cmd, collection, m.installProfile(auth.api), m.coverRequest())
		}
		return m, playerCommands(cmd, m.coverRequest())
	case saveResultMsg, saveAuthMsg:
		return m, m.updateSave(msg)
	case discoverResultMsg:
		return m, m.updateDiscover(msg)
	case coverURLMsg:
		// La respuesta de la consulta de respaldo: con URL se sigue con la
		// descarga; sin ella el intento ya quedó recordado.
		if m.quit || m.ctx.Err() != nil {
			break
		}
		if msg.err == nil && msg.url != "" {
			m.covers.urls[msg.uri] = msg.url
		}
		return m, m.coverRequest()
	case coverBytesMsg:
		// Una descarga fallida deja las iniciales: no hay aviso ni fila de error.
		m.covers.land(msg)
		return m, nil
	case playerProfileMsg:
		if m.quit || msg.generation != m.profileGeneration || m.ctx.Err() != nil {
			break
		}
		// Un fallo deja el marcador apagado y no se muestra nunca en crudo.
		if msg.err != nil {
			return m, nil
		}
		m.profileKnown = true
		m.profileName = playerText(msg.name)
		return m, nil
	case searchPageMsg:
		cmd := m.search.update(msg)
		// Los resultados de la búsqueda también anuncian carátulas.
		m.covers.remember(m.search.tracks)
		return m, playerCommands(cmd, m.coverRequest())
	case playerViewState:
		if m.quit || !m.pending {
			break
		}
		m.pending, m.loaded, m.busy = false, true, false
		if !msg.ok || m.ctx.Err() != nil {
			m.state = playerState{}
			m.ended = true
			m.cancel()
			break
		}
		// Un aviso nuevo de Soloist no queda escondido por el último guardado ni
		// por la explicación del último descubrimiento.
		if playerText(msg.state.Notice) != playerText(m.state.Notice) {
			m.saveTo.notice, m.discover.notice = saveNoticeNone, discoverNoticeNone
		}
		// Una sesión o una pista distinta es otra reproducción: el `d` que quedó en
		// vuelo ya no corresponde a lo que suena y se descarta.
		if msg.state.SessionID != m.state.SessionID || playerText(msg.state.Track.URI) != playerText(m.state.Track.URI) {
			m.invalidateDiscover()
		}
		m.state = msg.state
		// Un aviso nuevo puede quitar filas a la escena: una confirmación de
		// retirada que deja de caber se invalida antes de dibujarse recortada.
		if m.saveTo.phase == saveConfirming && !m.removePromptFits() {
			m.invalidateRemoval(true)
		}
		// Sin una pista en reproducción el selector de guardado se queda sin qué
		// guardar; quitar una fila de la lista abierta no depende de la reproducción.
		if m.saveTo.phase != saveIdle && m.saveTo.action == saveActionAdd && !soloist.IsTrackURI(m.state.Track.URI) {
			m.closeSave()
		}
		m.reconcileModes()
		m.clampSelections()
		// A playing session needs a second of wall time to advance its playhead.
		return m, playerCommands(m.awaitState(), m.armTick(), m.coverRequest())
	case playerTickMsg:
		return m, m.tick()
	case tea.KeyPressMsg:
		// La ayuda se queda con toda tecla, salvo las de salir: `?` y `Esc` la
		// cierran y las globales de salida siguen funcionando.
		if m.help {
			return m, m.handleHelpKey(msg)
		}
		if m.settings.open {
			if msg.Keystroke() == "ctrl+c" {
				return m, m.quitApp()
			}
			if next, apply := m.settings.update(msg, m.preferences); apply {
				m.applyPreferences(next)
			}
			return m, nil
		}
		// Al cerrar la ayuda, una tecla puede volver a pedir la carátula.
		return m, m.handleKey(msg)
	}
	return m, nil
}

func (m *playerModel) text(english, spanish string) string {
	return m.preferences.Text(english, spanish)
}

// handleKey aplica el modelo de una tecla y una acción: primero lo global —
// salir, ayuda, preferencias y transporte—, después las letras de zona y al
// final las teclas de la zona enfocada.
func (m *playerModel) handleKey(key tea.KeyPressMsg) tea.Cmd {
	if key.Mod.Contains(tea.ModAlt) {
		return nil
	}
	// Un campo de texto enfocado se queda con toda tecla imprimible: `q`, `s`,
	// `r`, `+`, `-` y `?` son texto ahí y nunca un atajo.
	if m.focus == playerFocusSearch {
		return m.handleSearchKey(key)
	}
	// Ctrl+C sale siempre y `q` sale cuando ningún campo de texto tiene el foco.
	if key.Keystroke() == "ctrl+c" || key.String() == "q" {
		return m.quitApp()
	}
	// `?` es la única ayuda y la única referencia de teclas.
	if key.String() == "?" {
		m.help = true
		return nil
	}
	// El selector de lista reclama sus teclas mientras está abierto.
	if cmd, handled := m.saveKey(key); handled {
		return cmd
	}
	if key.String() == settingsKey {
		failed := m.settings.failed
		m.settings = openSettings(m.preferences)
		m.settings.failed = failed
		return nil
	}
	// Esc nunca sale: vuelve a la tabla o cancela lo enfocado.
	if key.Keystroke() == "esc" {
		m.backToTable()
		return nil
	}
	if m.ctx.Err() != nil {
		return nil
	}
	// Una letra por zona: la biblioteca, la búsqueda y la cola de la tabla.
	switch key.Keystroke() {
	case "1":
		m.focus = playerFocusSearch
		return nil
	case "2":
		m.focus = playerFocusCollection
		return nil
	case "3":
		m.focus = playerFocusSidebar
		return nil
	case "4":
		m.focus = playerFocusTable
		return nil
	}
	switch key.String() {
	case "l":
		m.focus = playerFocusSidebar
		return nil
	case "/":
		m.focus = playerFocusSearch
		return nil
	case "c":
		m.showQueue()
		return nil
	case "a":
		return m.openSave()
	case "x":
		if !m.removeAvailable() {
			m.explainRemove()
			return nil
		}
		return m.openRemove()
	}
	// `d` es global, como el transporte: descubre canciones parecidas a la que
	// suena desde cualquier zona.
	if key.String() == "d" {
		return m.discoverTracks()
	}
	// El transporte es global: salto, aleatorio y repetición valen desde
	// cualquier zona; después va el cursor de la zona y al final la fila.
	if m.handlePlayingKey(key) {
		return nil
	}
	if handled, cmd := m.moveSelection(key); handled {
		return cmd
	}
	if cmd, handled := m.activateSelection(key); handled {
		return cmd
	}
	if m.quit || !m.state.Connected || m.commands == nil {
		return nil
	}
	var command playerCommand
	switch key.String() {
	case "space":
		if key.Keystroke() != "space" {
			return nil
		}
		command.Name = "play"
		if playerPlaying(m.state.Status) {
			command.Name = "pause"
		}
	case "n":
		command.Name = "skip_next"
	case "b":
		command.Name = "skip_prev"
	case "+", "-":
		step := 5
		if key.String() == "-" {
			step = -step
		}
		command = playerCommand{Name: "set_volume", Volume: playerVolume(playerVolume(m.state.Volume) + step)}
	default:
		return nil
	}
	if m.send(command) && command.Name == "set_volume" {
		m.state.Volume = command.Volume
		m.volumeShownAt = m.clock()
	}
	return nil
}

// handlePlayingKey aplica salto, aleatorio y repetición desde cualquier caja.
// En Listas de reproducción, s mezcla la lista seleccionada.
func (m *playerModel) handlePlayingKey(key tea.KeyPressMsg) bool {
	var command playerCommand
	switch {
	case key.Keystroke() == "left", key.Keystroke() == "right":
		delta := int64(playerSeekStepMS)
		if key.Keystroke() == "left" {
			delta = -delta
		}
		command = playerCommand{Name: "seek", PositionMS: playerSeekTarget(m.playhead(), delta, m.state.Track.DurationMS)}
	case key.String() == "s":
		if uri := m.playlistShuffleURI(); uri != "" {
			m.playPlaylistShuffle(uri)
			return true
		}
		command = playerCommand{Name: "set_shuffle", Shuffle: !m.shuffleWanted()}
	case key.String() == "r":
		command = playerCommand{Name: "set_repeat", Repeat: playerNextRepeat(m.repeatWanted())}
	default:
		return false
	}
	if m.commands == nil || !m.state.Connected {
		return true
	}
	if m.send(command) {
		switch command.Name {
		case "seek":
			// Move the bar at once; Soloist confirms with position_sync.
			m.state.PositionMS, m.state.AnchorAt = command.PositionMS, m.now()
		case "set_shuffle":
			// Remember the intent until Soloist reports matching options, and ask
			// for a fresh snapshot so a lost event cannot leave the toggle stuck.
			wanted := command.Shuffle
			m.wantShuffle = &wanted
			m.setActionNotice(m.shuffleNotice(wanted))
			m.send(playerCommand{Name: "get_state"})
		case "set_repeat":
			m.wantRepeat = command.Repeat
			m.setActionNotice(m.repeatNotice())
			m.send(playerCommand{Name: "get_state"})
		}
	}
	return true
}

// playPlaylistShuffle mezcla la lista que nombra la zona enfocada y olvida el
// aleatorio pendiente: la confirmación llega con el estado de Soloist.
func (m *playerModel) playPlaylistShuffle(uri string) {
	if m.commands == nil || !m.state.Connected {
		return
	}
	if m.send(playerCommand{Name: soloist.PlayPlaylistShuffle, URI: uri}) {
		m.wantShuffle = nil
	}
}

// discoverTracks es la tecla `d`: pide recomendaciones para la pista en
// reproducción y empieza a reproducir una de ellas, elegida al azar, por el
// camino de reproducción de siempre; Spotify continúa desde ahí. Sin catálogo o
// sin una pista de Spotify sonando la tecla solo explica el motivo, y ningún
// caso envía una semilla vacía. Empezar un descubrimiento no borra el aviso que
// ya estaba: solo el resultado que llegue después puede reemplazarlo.
func (m *playerModel) discoverTracks() tea.Cmd {
	m.discover.notice = discoverNoticeNone
	m.discover.generation++
	seed := ""
	if m.state.Connected && soloist.IsTrackURI(m.state.Track.URI) {
		seed = m.state.Track.URI
	}
	switch {
	case m.discover.source == nil:
		m.discover.notice = discoverNoticeNoSource
	case seed == "":
		m.discover.notice = discoverNoticeNoSeed
	case m.ctx.Err() != nil:
		m.discover.notice = discoverNoticeFailed
	default:
		ctx, generation, source := m.ctx, m.discover.generation, m.discover.source
		return func() tea.Msg {
			if ctx.Err() != nil {
				return nil
			}
			tracks, err := source.Recommendations(ctx, seed)
			return discoverResultMsg{generation: generation, tracks: tracks, err: err}
		}
	}
	return nil
}

// invalidateDiscover descarta el `d` que quedó en vuelo: cualquier acción que lo
// reemplaza —un comando de reproducción del teclado, otra sesión o pista, la
// salida— sube la generación y su respuesta tardía ya no reproduce nada.
func (m *playerModel) invalidateDiscover() {
	m.discover.generation++
}

// updateDiscover aplica la respuesta de `d`. Un fallo se explica en una línea y
// la reproducción no se toca: no hay lista inventada ni reintento.
func (m *playerModel) updateDiscover(msg tea.Msg) tea.Cmd {
	result, ok := msg.(discoverResultMsg)
	if !ok || m.quit || m.ctx.Err() != nil || result.generation != m.discover.generation {
		return nil
	}
	switch {
	case errors.Is(result.err, spotify.ErrRecommendationsUnavailable):
		m.discover.notice = discoverNoticeUnavailable
		return nil
	case result.err != nil:
		m.discover.notice = discoverNoticeFailed
		return nil
	case len(result.tracks) == 0:
		m.discover.notice = discoverNoticeEmpty
		return nil
	}
	m.discover.notice = discoverNoticeNone
	// La caja ya conoce las carátulas que la respuesta anuncia.
	m.covers.remember(result.tracks)
	pick := m.discover.pick
	if pick == nil {
		pick = rand.IntN
	}
	track := result.tracks[max(0, min(pick(len(result.tracks)), len(result.tracks)-1))]
	m.playURI(track.URI)
	return nil
}

// discoverNoticeText es el aviso que deja `d` cuando no pudo empezar la
// reproducción.
func (m *playerModel) discoverNoticeText() string {
	switch m.discover.notice {
	case discoverNoticeNoSource:
		return m.text("Discover needs Spotify. Connect it in the library.", "Descubrir necesita Spotify. Conéctalo en la biblioteca.")
	case discoverNoticeNoSeed:
		return m.text("Play a Spotify track to discover similar songs.", "Reproduce una pista de Spotify para descubrir canciones parecidas.")
	case discoverNoticeUnavailable:
		return m.text("This Spotify app has no access to recommendations.", "Esta aplicación de Spotify no tiene acceso a las recomendaciones.")
	case discoverNoticeFailed:
		return m.text("Could not read recommendations.", "No se pudieron leer las recomendaciones.")
	case discoverNoticeEmpty:
		return m.text("Spotify returned no recommendations.", "Spotify no devolvió recomendaciones.")
	}
	return ""
}

// send binds a command to the session on screen and reports whether it fit
// through the bounded command channel. There is no retry: the bar shows busy.
func (m *playerModel) send(command playerCommand) bool {
	// Un comando de reproducción del teclado reemplaza al `d` que quedó en vuelo:
	// la recomendación ya no es lo que la persona pidió.
	m.invalidateDiscover()
	command.SessionID = m.state.SessionID
	select {
	case <-m.ctx.Done():
	case m.commands <- command:
		m.busy = false
		if command.Name != "get_state" {
			m.focus = playerFocusPlayback
		}
		return true
	default:
		m.busy = true
	}
	return false
}

// handleSearchKey edita el buffer de búsqueda. Enter envía una consulta no
// vacía y deja el campo por la tabla; Esc lo desenfoca y cierra los resultados
// mostrados. Tab ya no mueve el foco: las zonas se alcanzan con su propia letra.
func (m *playerModel) handleSearchKey(key tea.KeyPressMsg) tea.Cmd {
	switch key.Keystroke() {
	case "esc":
		m.search.close()
		m.focus = playerFocusTable
		return nil
	case "enter":
		return m.submitSearch()
	case "ctrl+c":
		return m.quitApp()
	}
	m.query = catalogEdit(m.query, key)
	return nil
}

// submitSearch fetches the first page of the typed query and moves the focus
// to the table. A blank query stays in the field and reaches no source.
func (m *playerModel) submitSearch() tea.Cmd {
	query := strings.TrimSpace(m.query)
	if query == "" {
		return nil
	}
	m.search.source = m.library.source
	m.focus = playerFocusTable
	return m.search.submit(query)
}

func (m *playerModel) moveSelection(key tea.KeyPressMsg) (bool, tea.Cmd) {
	delta := 0
	switch key.Keystroke() {
	case "up", "k":
		delta = -1
	case "down", "j":
		delta = 1
	}
	if delta == 0 {
		return false, nil
	}
	switch m.focus {
	case playerFocusCollection:
		m.collectionCursor = playerIndex(m.collectionCursor+delta, len(m.collectionSections()))
		return true, nil
	case playerFocusSidebar:
		return true, m.library.moveSidebar(delta)
	case playerFocusTable:
		if m.search.active {
			return true, m.search.move(delta)
		}
		if m.collection.kind != 0 {
			length := len(m.collection.items)
			if m.collection.next != "" {
				length++
			}
			m.collection.selected = playerIndex(m.collection.selected+delta, length)
			return true, nil
		}
		if m.library.open() {
			return true, m.library.moveTracks(delta)
		}
		m.tableSelected = playerIndex(m.tableSelected+delta, len(m.state.Queue))
		return true, nil
	}
	return false, nil
}

// activateSelection interpreta Enter en la biblioteca y en la tabla, e informa
// si la tecla pertenecía a esos paneles.
func (m *playerModel) activateSelection(key tea.KeyPressMsg) (tea.Cmd, bool) {
	switch {
	case key.Keystroke() == "enter" && m.focus == playerFocusCollection:
		return m.activateCollection(), true
	case key.Keystroke() == "enter" && m.focus == playerFocusSidebar:
		return m.activatePlaylist(), true
	case key.Keystroke() == "enter" && m.focus == playerFocusTable && m.search.active:
		// The unauthorized row advertises Enter: connect, so Enter starts the
		// same authorization the sidebar offers.
		if m.library.source == nil {
			return m.activatePlaylist(), true
		}
		// Enter on the empty error row asks for the same page again.
		if m.search.err != nil && len(m.search.tracks) == 0 {
			return m.search.retry(), true
		}
		if track, ok := m.search.selected(); ok {
			m.playURI(track.URI)
		}
		return nil, true
	case key.Keystroke() == "enter" && m.focus == playerFocusTable && m.collection.kind != 0:
		return m.activateCollectionItem(), true
	case key.Keystroke() == "enter" && m.focus == playerFocusTable && m.library.open():
		// La lista restringida se reproduce con el mismo Enter que abriría su
		// contenido: no hay filas que reproducir y es la única acción que queda.
		if m.library.notice == libraryNoticeUnavailable {
			m.playURI(m.library.playlist.URI)
			return nil, true
		}
		if m.library.notice == libraryNoticeLoadFailed && !m.library.loadedTracks {
			return m.library.fetchTracks(0), true
		}
		// Enter sobre una fila de la lista reproduce la lista, no la pista
		// suelta: Soloist acepta un solo URI por `play`, así que el contexto de
		// la lista es lo único que mantiene `n` y `b` dentro de ella. Con el
		// aleatorio activo Spotify elige una pista de comienzo al azar.
		if m.library.selectedTrackURI() != "" {
			m.playURI(m.library.playlist.URI)
		}
		return nil, true
	}
	return nil, false
}

// playlistShuffleURI nombra la lista que `s` mezcla desde la biblioteca. Fuera
// de la biblioteca devuelve vacío y `s` alterna el aleatorio de la reproducción:
// la lista abierta en la tabla no cambia el significado de la tecla.
func (m *playerModel) playlistShuffleURI() string {
	if m.focus != playerFocusSidebar {
		return ""
	}
	playlist, ok := m.library.selectedPlaylist()
	if !ok || !soloist.IsPlaylistURI(playlist.URI) {
		return ""
	}
	return playlist.URI
}

// activatePlaylist abre la lista seleccionada en la biblioteca o inicia la
// autorización. Una lista que ya se sabe restringida se reproduce con el mismo
// Enter: sus filas nunca van a llegar.
func (m *playerModel) activatePlaylist() tea.Cmd {
	library := m.library
	switch {
	case library.canAuthorize():
		// A second Enter must not cancel the flow already waiting on the
		// browser and its loopback listener.
		if library.authorizing() {
			return nil
		}
		return library.startAuth()
	case library.source == nil:
		return nil
	case library.playlistErr != nil && len(library.playlists) == 0:
		return library.fetchPlaylists(library.playlistOffset)
	case len(library.playlists) == 0:
		return nil
	}
	if playlist, ok := library.selectedPlaylist(); ok && library.restricted && library.open() && playlist.URI == library.playlist.URI {
		m.playURI(playlist.URI)
		return nil
	}
	m.focus = playerFocusTable
	// Opening a playlist replaces the result table on purpose.
	m.search.close()
	m.clearCollection()
	return library.openPlaylist()
}

// saveAvailable reports whether the playing item can be saved right now: a
// catalog that can write, a playlist listing and the track URI Soloist reported.
func (m *playerModel) saveAvailable() bool {
	return m.saveTo.writer != nil && m.library != nil && m.library.source != nil &&
		m.state.Connected && soloist.IsTrackURI(m.state.Track.URI)
}

// saveKey owns the panel's keys while it is open. Ctrl+C still falls through so
// the workspace can always quit.
func (m *playerModel) saveKey(key tea.KeyPressMsg) (tea.Cmd, bool) {
	if m.saveTo.phase == saveIdle || key.Keystroke() == "ctrl+c" {
		return nil, false
	}
	switch key.Keystroke() {
	case "esc":
		m.closeSave()
		return nil, true
	case "enter":
		return m.confirmSave(), true
	}
	delta := 0
	switch key.Keystroke() {
	case "up", "k":
		delta = -1
	case "down", "j":
		delta = 1
	}
	if delta != 0 && m.saveTo.phase == saveChoosing {
		return m.moveSave(delta), true
	}
	return nil, true
}

// openSave shows the chooser for the playing track over the playlist page the
// library already loaded.
func (m *playerModel) openSave() tea.Cmd {
	if !m.saveAvailable() {
		return nil
	}
	m.saveTo.phase = saveChoosing
	m.saveTo.action = saveActionAdd
	m.saveTo.cursor = playerIndex(m.library.sidebarSelected, len(m.library.playlists))
	m.saveTo.target = libraryPlaylist{}
	m.saveTo.authURL = ""
	m.saveTo.removeTrackURI, m.saveTo.removeTrackName, m.saveTo.removeSnapshot = "", "", ""
	m.saveTo.reloading = false
	m.saveTo.notice, m.saveTo.noticeName, m.saveTo.noticeTrack = saveNoticeNone, "", ""
	m.saveTo.retried = false
	if len(m.library.playlists) == 0 && m.library.playlistErr != nil {
		return m.library.fetchPlaylists(m.library.playlistOffset)
	}
	return nil
}

// explainRemove dice qué falta cuando `x` no puede actuar, en lugar de que la
// tecla parezca rota: hace falta una lista abierta, una fila de pista y un
// catálogo que pueda escribir en ella.
func (m *playerModel) explainRemove() {
	m.saveTo.action = saveActionRemove
	m.saveTo.notice, m.saveTo.noticeName, m.discover.notice = saveNoticeNeedsPlaylist, "", discoverNoticeNone
	if m.saveTo.writer == nil {
		m.saveTo.noticeName = m.text("no write permission", "sin permiso de escritura")
	}
}

// openRemove asks to remove the highlighted row of the playlist being browsed.
// Sin snapshot y sin URI de pista la acción no existe.
func (m *playerModel) openRemove() tea.Cmd {
	track, ok := m.removeRow()
	if !ok {
		return nil
	}
	m.saveTo.action = saveActionRemove
	m.saveTo.target = m.library.playlist
	m.saveTo.removeTrackURI, m.saveTo.removeTrackName = track.URI, playerText(track.Name)
	m.saveTo.removeSnapshot, m.saveTo.reloading = track.Snapshot, false
	m.saveTo.authURL = ""
	m.saveTo.notice, m.saveTo.noticeName, m.saveTo.noticeAt = saveNoticeNone, "", time.Time{}
	m.saveTo.noticeTrack = m.saveTo.removeTrackName
	m.saveTo.retried = false
	// Una confirmación destructiva que no cabe entera no se abre: el aviso de
	// retirada fallida ya existe, no toca Spotify y evita ejecutar a ciegas.
	if !m.removePromptFits() {
		m.invalidateRemoval(true)
		return nil
	}
	m.saveTo.phase = saveConfirming
	return nil
}

// invalidateRemoval cierra una confirmación de retirada pendiente sin tocar
// Spotify ni los demás diálogos. El aviso de fallo se usa cuando la acción se
// rechaza; al cambiar el tamaño la confirmación solo se descarta.
func (m *playerModel) invalidateRemoval(notice bool) {
	if m.saveTo.phase == saveConfirming {
		m.closeSave()
	}
	m.saveTo.removeTrackURI = ""
	if notice {
		m.saveTo.action = saveActionRemove
		m.saveTo.notice = saveNoticeFailed
		m.saveTo.noticeName = m.saveTargetName()
	}
}

// invalidateRemovalOnResize descarta una confirmación de retirada guiada cuando
// cambian las dimensiones. El respaldo clásico conserva su comportamiento; sí se
// invalida cuando la confirmación cruza el piso guiado en cualquier dirección.
func (m *playerModel) invalidateRemovalOnResize(width, height int) {
	if m.saveTo.phase != saveConfirming || m.saveTo.action != saveActionRemove {
		return
	}
	if width == m.width && height == m.height {
		return
	}
	wasGuided := playerGuidedEligible(m.width, m.height)
	nowGuided := playerGuidedEligible(width, height)
	if !wasGuided && !nowGuided {
		return
	}
	m.invalidateRemoval(false)
}

// removeRow is the highlighted track of the browsed playlist with the snapshot
// of the listing it came from. Search results never carry one, so they can only
// be played.
func (m *playerModel) removeRow() (libraryTrack, bool) {
	if m.library == nil || !m.library.open() || m.search.active || m.saveTo.writer == nil {
		return libraryTrack{}, false
	}
	track, ok := m.library.selectedTrack()
	if !ok || !soloist.IsTrackURI(track.URI) || track.Snapshot == "" {
		return libraryTrack{}, false
	}
	return track, true
}

// removeAvailable reports whether the highlighted row can be removed right now,
// so the footer only advertises a key that works.
func (m *playerModel) removeAvailable() bool {
	_, ok := m.removeRow()
	return ok
}

// removePrompt names the track and the playlist, so the confirmation states
// exactly what would be removed.
func (m *playerModel) removePrompt() string {
	return fmt.Sprintf(m.text("Remove %s from %s?", "¿Quitar %s de %s?"), m.removeTrackLabel(), m.saveTargetName())
}

// removeTrackLabel is the visible name of the track being removed.
func (m *playerModel) removeTrackLabel() string {
	if name := m.saveTo.removeTrackName; name != "" {
		return name
	}
	return m.text("this track", "esta pista")
}

// moveSave moves the chooser cursor with the library's habits and pages in more
// playlists when the cursor passes the loaded rows.
func (m *playerModel) moveSave(delta int) tea.Cmd {
	library := m.library
	if len(library.playlists) == 0 {
		return nil
	}
	last := len(library.playlists) - 1
	if library.playlistMore {
		last++
	}
	m.saveTo.cursor = min(max(0, m.saveTo.cursor+delta), last)
	// Al llegar al final, se puede reintentar una página de listas interrumpida.
	if m.saveTo.cursor > len(library.playlists)-1 && library.playlistMore && !library.loadingPlaylists {
		return library.fetchPlaylists(library.playlistOffset)
	}
	return nil
}

// saveTargetPlaylist is the playlist under the chooser cursor.
func (m *playerModel) saveTargetPlaylist() (libraryPlaylist, bool) {
	if m.library == nil || len(m.library.playlists) == 0 {
		return libraryPlaylist{}, false
	}
	return m.library.playlists[playerIndex(m.saveTo.cursor, len(m.library.playlists))], true
}

// saveTargetName is the playlist the title and the notices name.
func (m *playerModel) saveTargetName() string {
	playlist := m.saveTo.target
	if m.saveTo.phase == saveChoosing {
		if current, ok := m.saveTargetPlaylist(); ok {
			playlist = current
		}
	}
	if name := playerText(playlist.Name); name != "" {
		return name
	}
	if playlist.URI != "" {
		return m.text("Untitled playlist", "Lista sin título")
	}
	return ""
}

// confirmSave chooses the playlist, confirms a removal or starts the offered
// approval.
func (m *playerModel) confirmSave() tea.Cmd {
	switch m.saveTo.phase {
	case saveChoosing:
		playlist, ok := m.saveTargetPlaylist()
		if !ok {
			if m.library.playlistErr != nil {
				return m.library.fetchPlaylists(m.library.playlistOffset)
			}
			return nil
		}
		m.saveTo.target = playlist
		m.saveTo.trackURI = m.state.Track.URI
		return m.requestSave(m.saveTo.writer, playlist)
	case saveConfirming:
		// Última defensa: si la confirmación dejó de caber entre el dibujo y la
		// tecla, Enter no envía ninguna retirada.
		if !m.removePromptFits() {
			m.invalidateRemoval(true)
			return nil
		}
		return m.requestRemove(m.saveTo.writer)
	case saveScopeOffered:
		return m.reauthorizeWrites()
	}
	return nil
}

// requestSave asks Spotify to append the playing track to the chosen playlist.
// Nothing reads as saved until the answer arrives.
func (m *playerModel) requestSave(writer spotify.PlaylistWriter, playlist libraryPlaylist) tea.Cmd {
	trackURI := m.saveTo.trackURI
	if writer == nil || m.ctx.Err() != nil || !soloist.IsTrackURI(trackURI) {
		return nil
	}
	m.saveTo.generation++
	m.saveTo.phase = saveSaving
	name := playerText(playlist.Name)
	if name == "" {
		name = m.text("Untitled playlist", "Lista sin título")
	}
	ctx, generation, uri := m.ctx, m.saveTo.generation, playlist.URI
	return func() tea.Msg {
		if ctx.Err() != nil {
			return nil
		}
		_, err := writer.AddToPlaylist(ctx, uri, trackURI)
		return saveResultMsg{generation: generation, name: name, err: err}
	}
}

// requestRemove asks Spotify to remove the confirmed occurrence from the
// browsed playlist. Sin snapshot y sin URI de pista no hay petición: la retirada
// nombra la lectura exacta donde se eligió la fila.
func (m *playerModel) requestRemove(writer spotify.PlaylistWriter) tea.Cmd {
	trackURI, snapshot, playlist := m.saveTo.removeTrackURI, m.saveTo.removeSnapshot, m.saveTo.target
	if writer == nil || m.ctx.Err() != nil || playlist.URI == "" ||
		!soloist.IsTrackURI(trackURI) || snapshot == "" {
		return nil
	}
	name := m.saveTargetName()
	m.saveTo.generation++
	m.saveTo.phase = saveSaving
	m.saveTo.reloading = false
	ctx, generation := m.ctx, m.saveTo.generation
	return func() tea.Msg {
		if ctx.Err() != nil {
			return nil
		}
		err := writer.RemoveFromPlaylist(ctx, playlist.URI, trackURI, snapshot)
		return saveResultMsg{generation: generation, name: name, err: err}
	}
}

// afterRemove reloads the browsed playlist so the removed row disappears.
func (m *playerModel) afterRemove() tea.Cmd {
	if m.library == nil || !m.library.open() {
		return nil
	}
	return m.library.fetchTracks(0)
}

// reloadRemoval re-arms the confirmation with the snapshot of the page that just
// replaced the browsed listing: un snapshot viejo se responde releyendo la lista
// y preguntando otra vez, nunca adivinando qué aparición quitar.
func (m *playerModel) reloadRemoval(page libraryPageMsg) {
	if m.saveTo.phase != saveConfirming || m.saveTo.action != saveActionRemove || !m.saveTo.reloading {
		return
	}
	snapshot, name := "", ""
	for _, track := range page.tracks {
		if track.URI == m.saveTo.removeTrackURI && page.err == nil && track.Snapshot != "" {
			snapshot, name = track.Snapshot, playerText(track.Name)
			break
		}
	}
	if snapshot == "" && m.library.loadingTracks {
		return
	}
	m.saveTo.reloading = false
	if snapshot == "" {
		// La lista releída no ofrece esa fila: se informa y no se quita nada.
		m.saveTo.phase, m.saveTo.notice, m.discover.notice = saveIdle, saveNoticeFailed, discoverNoticeNone
		m.saveTo.noticeName, m.saveTo.noticeTrack = m.saveTargetName(), m.removeTrackLabel()
		return
	}
	m.saveTo.removeSnapshot = snapshot
	if name != "" {
		m.saveTo.removeTrackName = name
	}
	// La lista releída puede traer un nombre más largo: la confirmación se
	// revalida entera antes de volver a quedar armada.
	if !m.removePromptFits() {
		m.invalidateRemoval(true)
		return
	}
	m.saveTo.noticeTrack = m.removeTrackLabel()
}

// reauthorizeWrites repeats the approval with the write scopes the saved session
// lacks, using the wizard's browser-and-link presentation.
func (m *playerModel) reauthorizeWrites() tea.Cmd {
	writer := m.saveTo.writer
	if writer == nil || m.ctx.Err() != nil {
		return nil
	}
	ctx, cancel := context.WithCancel(m.ctx)
	m.saveTo.generation++
	generation := m.saveTo.generation
	events := make(chan saveAuthMsg, 2)
	m.saveTo.work, m.saveTo.cancel, m.saveTo.events = ctx, cancel, events
	m.saveTo.phase, m.saveTo.authURL = saveAuthorization, ""
	open := m.openBrowser
	return func() tea.Msg {
		if ctx.Err() != nil {
			return nil
		}
		go func() {
			var published sync.Once
			updated, err := writer.ReauthorizeWrites(ctx, func(raw string) {
				link := catalogBrowserURL(raw)
				if link == "" || ctx.Err() != nil {
					return
				}
				if open != nil {
					_ = open(link)
				}
				published.Do(func() { events <- saveAuthMsg{generation: generation, url: link} })
			})
			if err != nil {
				updated = nil
			}
			events <- saveAuthMsg{generation: generation, writer: updated, done: true}
		}()
		return saveAwaitAuth(ctx, events)()
	}
}

// saveAwaitAuth reads the next approval event without blocking the program.
func saveAwaitAuth(ctx context.Context, events <-chan saveAuthMsg) tea.Cmd {
	return func() tea.Msg {
		select {
		case <-ctx.Done():
			return nil
		case msg := <-events:
			return msg
		}
	}
}

// closeSave dismisses the panel. A save already in flight still reports its
// notice; a pending approval is abandoned.
func (m *playerModel) closeSave() {
	if m.saveTo.phase == saveAuthorization {
		if m.saveTo.cancel != nil {
			m.saveTo.cancel()
		}
		// Descarta la respuesta de una aprobación abandonada.
		m.saveTo.generation++
	}
	m.saveTo.work, m.saveTo.cancel, m.saveTo.events = nil, nil, nil
	m.saveTo.reloading = false
	m.saveTo.phase, m.saveTo.authURL = saveIdle, ""
}

// updateSave applies one fenced answer of the save flow. A failure never shows
// what Spotify answered and never touches playback.
func (m *playerModel) updateSave(msg tea.Msg) tea.Cmd {
	if m.quit || m.ctx.Err() != nil {
		return nil
	}
	switch msg := msg.(type) {
	case saveResultMsg:
		if msg.generation != m.saveTo.generation {
			return nil
		}
		m.saveTo.authURL = ""
		removing := m.saveTo.action == saveActionRemove
		switch {
		case msg.err == nil:
			m.saveTo.phase, m.saveTo.notice, m.discover.notice = saveIdle, saveNoticeSaved, discoverNoticeNone
			m.saveTo.noticeName = msg.name
			m.saveTo.noticeAt = m.clock()
			// Cualquier escritura aceptada cambia el snapshot de la lista: se relee
			// para que las filas queden con la versión que Spotify ya conoce. En una
			// retirada además hace desaparecer la fila.
			m.saveTo.removeSnapshot = ""
			return m.afterRemove()
		case errors.Is(msg.err, spotify.ErrPlaylistSnapshotConflict) && removing:
			// La lista cambió desde que se leyó: se relee y se pregunta otra vez.
			m.saveTo.phase, m.saveTo.reloading = saveConfirming, true
			m.saveTo.removeSnapshot = ""
			return m.library.fetchTracks(0)
		case errors.Is(msg.err, spotify.ErrPlaylistNotEditable):
			// Solo un rechazo que nombra la falta de permiso sobre esa lista llega
			// aquí: la noticia afirma que esta cuenta no puede cambiarla.
			m.saveTo.phase, m.saveTo.notice, m.discover.notice = saveIdle, saveNoticeNotEditable, discoverNoticeNone
			m.saveTo.noticeName = msg.name
		case errors.Is(msg.err, spotify.ErrSpotifyWriteScope) && !m.saveTo.retried && m.saveTo.target.URI != "":
			// Falta el permiso de escritura, o Spotify rechazó el cambio sin motivo
			// clasificable: se ofrece aprobarlo otra vez, una sola vez.
			m.saveTo.phase = saveScopeOffered
		default:
			// Cualquier otra causa se reporta por su nombre y sin inventar un motivo.
			m.saveTo.phase, m.saveTo.notice, m.discover.notice = saveIdle, saveNoticeFailed, discoverNoticeNone
			m.saveTo.noticeName = msg.name
		}
		return nil
	case saveAuthMsg:
		if msg.generation != m.saveTo.generation {
			return nil
		}
		if !msg.done {
			m.saveTo.authURL = msg.url
			return saveAwaitAuth(m.saveTo.work, m.saveTo.events)
		}
		if m.saveTo.cancel != nil {
			m.saveTo.cancel()
		}
		m.saveTo.work, m.saveTo.cancel, m.saveTo.events, m.saveTo.authURL = nil, nil, nil, ""
		if msg.writer == nil {
			m.saveTo.phase, m.saveTo.notice, m.discover.notice = saveIdle, saveNoticeDeclined, discoverNoticeNone
			m.saveTo.noticeName, m.saveTo.noticeTrack = m.saveTargetName(), m.removeTrackLabel()
			return nil
		}
		return m.installApproved(msg.writer)
	}
	return nil
}

// installApproved adopta el catálogo aprobado: la lista y la cuenta lo usan, el
// reemplazado deja de guardar la sesión y la edición confirmada se reintenta,
// una sola vez y con la misma fila.
func (m *playerModel) installApproved(writer spotify.PlaylistWriter) tea.Cmd {
	for _, replaced := range []any{m.saveTo.writer, m.library.source} {
		if releaser, ok := replaced.(interface{ ReleaseSession() }); ok {
			releaser.ReleaseSession()
		}
	}
	m.saveTo.writer, m.saveTo.retried = writer, true
	removing := m.saveTo.action == saveActionRemove
	retry := m.requestSave(writer, m.saveTo.target)
	if removing {
		retry = m.requestRemove(writer)
	}
	if retry == nil {
		m.saveTo.phase, m.saveTo.notice, m.discover.notice = saveIdle, saveNoticeFailed, discoverNoticeNone
		m.saveTo.noticeName = m.saveTargetName()
	}
	api, ok := writer.(CatalogAPI)
	if !ok {
		return retry
	}
	if source := librarySourceOf(api); source != nil {
		m.library.source, m.search.source, m.library.started = source, source, true
	}
	// Y las recomendaciones que la tecla `d` pide.
	m.installDiscoverSource(api)
	return playerCommands(m.installProfile(api), retry)
}

// saveTitle names the edit and the playlist it would change, so the target is
// visible before confirming.
func (m *playerModel) saveTitle() string {
	title := m.text("Save to playlist", "Guardar en lista")
	if m.saveTo.action == saveActionRemove {
		title = m.text("Remove from playlist", "Quitar de la lista")
	}
	if name := m.saveTargetName(); name != "" {
		title += " · " + name
	}
	return title
}

// saveRows renders the panel: the chooser, the removal confirmation, the offer to
// approve the missing permission, or the wait for Spotify.
func (m *playerModel) saveRows(styles playerStyles, room int) []playerRow {
	state := func(text string, style lipgloss.Style) playerRow {
		return playerRow{text: text, style: style, state: true}
	}
	muted := func(text string) playerRow { return state(text, styles.muted) }
	switch m.saveTo.phase {
	case saveSaving:
		return []playerRow{muted(playerMarked(playerMarkNotice, m.text("Saving…", "Guardando…")))}
	case saveAuthorization:
		rows := []playerRow{muted(playerMarked(playerMarkNotice, m.text("Waiting for Spotify…", "Esperando a Spotify…")))}
		if m.saveTo.authURL != "" {
			// El enlace no es una frase: se queda en la caja, recortado al ancho.
			rows = append(rows, playerRow{text: "  " + m.saveTo.authURL, style: styles.muted})
		}
		return rows
	case saveConfirming:
		rows := []playerRow{state(m.removePrompt(), lipgloss.NewStyle())}
		if m.saveTo.reloading {
			rows = append(rows, muted(playerMarked(playerMarkNotice, m.text("Reading the playlist again…", "Leyendo la lista otra vez…"))))
		}
		return rows
	case saveScopeOffered:
		return []playerRow{state(playerMarked(playerMarkFailure, m.text(
			"Spotify needs your approval to change playlists. Enter: authorize again.",
			"Spotify necesita tu aprobación para cambiar listas. Enter: autorizar otra vez.")), styles.failure)}
	}
	library := m.library
	if len(library.playlists) == 0 {
		return m.libraryStateRows(styles)
	}
	start := max(0, m.saveTo.cursor-room+1)
	rows := make([]playerRow, 0, room)
	for i := start; i < len(library.playlists) && len(rows) < room; i++ {
		playlist := library.playlists[i]
		marker, style := "  ", lipgloss.NewStyle()
		if i == m.saveTo.cursor {
			marker, style = "> ", styles.accent
		}
		name := playerText(playlist.Name)
		if name == "" {
			name = m.text("Untitled playlist", "Lista sin título")
		}
		rows = append(rows, playerRow{text: marker + name, style: style})
	}
	if len(rows) < room {
		rows = append(rows, m.libraryStateRows(styles)...)
	}
	return rows
}

// saveNoticeText is the last outcome, named for the track and the playlist it
// touched.
func (m *playerModel) saveNoticeText() string {
	removed := m.saveTo.action == saveActionRemove
	name, track := m.saveTo.noticeName, m.removeTrackLabel()
	switch m.saveTo.notice {
	case saveNoticeSaved:
		// El aviso de escritura conserva el nombre de la lista mientras está vigente.
		if !m.flashVisible(m.saveTo.noticeAt) {
			return ""
		}
		if removed {
			return fmt.Sprintf(m.text("Removed %s from %s.", "Se quitó %s de %s."), track, name)
		}
		return fmt.Sprintf(m.text("Saved to %s.", "Guardada en %s."), name)
	case saveNoticeFailed:
		if removed {
			return fmt.Sprintf(m.text("Could not remove %s from %s.", "No se pudo quitar %s de %s."), track, name)
		}
		return fmt.Sprintf(m.text("Could not save to %s.", "No se pudo guardar en %s."), name)
	case saveNoticeNotEditable:
		if removed {
			return fmt.Sprintf(m.text("Could not remove %s from %s: this account cannot change that playlist.",
				"No se pudo quitar %s de %s: esta cuenta no puede cambiar esa lista."), track, name)
		}
		return fmt.Sprintf(m.text("Could not save to %s: this account cannot change that playlist.",
			"No se pudo guardar en %s: esta cuenta no puede cambiar esa lista."), name)
	case saveNoticeDeclined:
		if removed {
			return m.text("Spotify authorization did not complete; nothing was removed.",
				"La autorización de Spotify no se completó; no se quitó nada.")
		}
		return m.text("Spotify authorization did not complete; nothing was saved.",
			"La autorización de Spotify no se completó; no se guardó nada.")
	case saveNoticeNeedsPlaylist:
		if m.saveTo.noticeName != "" {
			return fmt.Sprintf(m.text("Could not remove: %s.", "No se pudo quitar: %s."), m.saveTo.noticeName)
		}
		return m.text("Open one of your playlists with Enter to remove tracks.",
			"Abrí una de tus listas con Enter para quitar canciones.")
	}
	return ""
}

func (m *playerModel) clampSelections() {
	m.tableSelected = playerIndex(m.tableSelected, len(m.state.Queue))
	m.library.clamp()
	m.search.clamp()
}

// playerIndex keeps a selection inside a list; empty lists keep index 0.
func playerIndex(index, count int) int {
	if count <= 0 {
		return 0
	}
	return min(max(0, index), count-1)
}

func (m *playerModel) applyPreferences(next preferences) {
	kind := m.collectionSections()[m.collectionCursor].kind
	m.preferences = next
	for i, section := range m.collectionSections() {
		if section.kind == kind {
			m.collectionCursor = i
			break
		}
	}
	m.saved = false
	m.savedAt = time.Time{}
	m.settings.failed = false
	if m.save != nil {
		m.settings.failed = m.save(m.preferences) != nil
		if !m.settings.failed {
			m.saved = true
			m.savedAt = m.clock()
		}
	}
}

// preferencesNoticeVisible informa si el aviso de preferencias guardadas sigue
// vigente. Dura unos segundos y se apaga solo, sin quedar pegado a la vista.
func (m *playerModel) preferencesNoticeVisible() bool {
	return m.flashVisible(m.savedAt)
}

// flashVisible informa si un aviso registrado en ese instante todavía se muestra.
func (m *playerModel) flashVisible(at time.Time) bool {
	if at.IsZero() {
		return false
	}
	return m.clock().Sub(at) < playerFlashFor
}

// setActionNotice registra el aviso de una acción reciente: se muestra unos
// segundos y se apaga solo, sin que quede fijo bajo la caja del reproductor.
func (m *playerModel) setActionNotice(text string) {
	m.actionNotice, m.actionNoticeAt = text, m.clock()
}

func (m *playerModel) shuffleNotice(on bool) string {
	if on {
		return m.text("Shuffle on.", "Aleatorio activado.")
	}
	return m.text("Shuffle off.", "Aleatorio desactivado.")
}

func (m *playerModel) repeatNotice() string {
	return m.repeatLabel() + "."
}

var playerLabel = lipgloss.NewStyle().Bold(true)

// playerText sanea los metadatos visibles: sin sintaxis de terminal, sin
// caracteres de control y solo con espacios simples.
func playerText(text string) string {
	return soloist.SanitizeText(text)
}

func playerFit(text string, width int) string {
	return ansi.Truncate(text, max(0, width), "")
}

func playerVolume(value int) int { return min(100, max(0, value)) }

// playerPlaying reports whether Soloist is advancing the playhead.
func playerPlaying(status string) bool {
	return strings.EqualFold(strings.TrimSpace(status), "playing")
}

// playerTickMsg re-renders the interpolated playhead.
type playerTickMsg struct{}

// armTick starts the single tick chain. Every Soloist event used to arm
// another one, so the screen was redrawn once per second per event.
func (m *playerModel) armTick() tea.Cmd {
	if m.ticking || m.quit || m.ended || !m.tickWanted() {
		return nil
	}
	m.ticking = true
	return m.nextTick()
}

// tick continues the armed chain, dropping it as soon as it is pointless.
func (m *playerModel) tick() tea.Cmd {
	if !m.ticking {
		return nil
	}
	if !m.tickWanted() {
		m.ticking = false
		return nil
	}
	return m.nextTick()
}

func (m *playerModel) tickWanted() bool {
	// El latido también corre mientras algún aviso o destacado sigue vigente: sin
	// él, en pausa no vencería hasta la próxima tecla.
	actions := m.actionNotice != "" && m.flashVisible(m.actionNoticeAt)
	saved := m.saveTo.notice == saveNoticeSaved && m.flashVisible(m.saveTo.noticeAt)
	return m.ctx.Err() == nil && (m.preferencesNoticeVisible() || actions || saved ||
		m.state.Connected && (playerPlaying(m.state.Status) || m.volumeHighlighted()))
}

func (m *playerModel) nextTick() tea.Cmd {
	ctx := m.ctx
	return tea.Tick(playerTickEvery, func(time.Time) tea.Msg {
		if ctx.Err() != nil {
			return nil
		}
		return playerTickMsg{}
	})
}

func (m *playerModel) now() time.Time {
	if m.clock == nil {
		return time.Now()
	}
	return m.clock()
}

// playhead interpolates from the reported position: the wall time since the
// anchor at Soloist's speed, capped at the track duration.
func (m *playerModel) playhead() int64 {
	position := m.state.PositionMS
	// A paused session may still carry the last speed; only advance while playing.
	if anchor, speed := m.state.AnchorAt, m.state.Speed; !anchor.IsZero() && speed > 0 && playerPlaying(m.state.Status) {
		if elapsed := m.now().Sub(anchor); elapsed > 0 {
			position += int64(float64(elapsed) / float64(time.Millisecond) * speed)
		}
	}
	if duration := m.state.Track.DurationMS; duration > 0 {
		position = min(duration, position)
	}
	return max(0, position)
}

// playerSeekTarget moves the playhead inside [0, duration]. A track without a
// known duration keeps only the lower bound.
func playerSeekTarget(position, delta, duration int64) int64 {
	target := max(0, position+delta)
	if duration > 0 {
		target = min(duration, target)
	}
	return target
}

// playerNextRepeat cycles repeat off → context → track. An unreported mode
// counts as off, which is what the bar shows.
func playerNextRepeat(mode string) string {
	switch mode {
	case "context":
		return "track"
	case "track":
		return "off"
	}
	return "context"
}

func playerElapsed(ms int64) string {
	seconds := max(0, ms) / 1000
	if seconds >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
	}
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}

// playerTime es la línea de tiempo: el transcurrido, el total y lo que queda,
// con la forma `2:14 / 6:21 (-4:07)`. Sin duración conocida degrada a la forma
// de siempre, la única que puede afirmar.
func playerTime(position, duration int64) string {
	position = max(0, position)
	if duration <= 0 {
		return playerElapsed(position) + " / --:--"
	}
	position = min(duration, position)
	return playerElapsed(position) + " / " + playerElapsed(duration) + " (-" + playerElapsed(duration-position) + ")"
}

// playerBar dibuja la barra de progreso hasta el borde de la caja: lo recorrido
// en `━`, la cabeza en el glifo de siempre y el resto en `─`, tantas celdas como
// ancho le den. Por debajo de playerBarMinCells no se dibuja —la fila queda
// vacía y el tiempo sigue diciendo los tres valores— y sin duración conocida
// tampoco, porque no hay recorrido que afirmar.
func playerBar(position, duration int64, width int) string {
	if width < playerBarMinCells || duration <= 0 {
		return ""
	}
	position = min(duration, max(0, position))
	filled := min(width-1, int(float64(position)/float64(duration)*float64(width)))
	return strings.Repeat("━", filled) + "╸" + strings.Repeat("─", width-filled-1)
}

// playerPad fits plain text into exactly width cells.
func playerPad(text string, width int) string {
	if width <= 0 {
		return ""
	}
	text = playerFit(text, width)
	return text + strings.Repeat(" ", max(0, width-lipgloss.Width(text)))
}

// playerSpread pins left and right inside width with at least one space.
func playerSpread(left, right string, width int) string {
	if width <= 0 {
		return ""
	}
	right = playerFit(right, width)
	leftWidth := width - lipgloss.Width(right)
	if leftWidth <= 0 {
		return right
	}
	left = playerFit(left, leftWidth-1)
	return left + strings.Repeat(" ", max(1, width-lipgloss.Width(left)-lipgloss.Width(right))) + right
}

type playerStyles struct {
	accent, muted, label, failure, banner lipgloss.Style
	guided                                *guidedPlayerPalette
}

// playerAccentSurface is the only style that paints a background: accent text
// on the accent colour. Muted text is never placed on it, so a state is never
// dim-on-accent.
func playerAccentSurface(palette themePalette) lipgloss.Style {
	return lipgloss.NewStyle().Bold(true).Foreground(palette.AccentText).Background(palette.Accent)
}

func (m *playerModel) styles() playerStyles {
	palette := m.preferences.Palette(!m.lightBackground)
	return playerStyles{
		accent:  lipgloss.NewStyle().Bold(true).Foreground(palette.Accent),
		muted:   lipgloss.NewStyle().Foreground(palette.Muted),
		label:   lipgloss.NewStyle().Bold(true).Foreground(palette.Accent),
		failure: lipgloss.NewStyle().Foreground(palette.Error),
		banner:  playerAccentSurface(palette),
	}
}

// State rows pair a single-width glyph and a localized word with a colour, so
// no state depends on colour alone. There are no emoji.
const (
	playerMarkLoading = "…"
	playerMarkEmpty   = "○"
	playerMarkFailure = "!"
	playerMarkNotice  = "●"
)

func playerMarked(mark, text string) string { return mark + " " + text }

// The workspace reuses one sentence per concept in every panel, so the same
// state reads the same in the sidebar, the table and the search results.
func (m *playerModel) markLoading() string {
	return playerMarked(playerMarkLoading, m.text("Loading", "Cargando"))
}

func (m *playerModel) markEmpty() string {
	return playerMarked(playerMarkEmpty, m.text("Nothing here yet", "Aún no hay nada"))
}

func (m *playerModel) markError() string {
	return playerMarked(playerMarkFailure, m.text("Could not load Spotify data. Enter: retry.",
		"No se pudieron cargar los datos de Spotify. Enter: reintentar."))
}

func (m *playerModel) markUnauthorized() string {
	return playerMarked(playerMarkNotice, m.text("No Spotify. Enter: connect",
		"Sin Spotify. Enter: conectar"))
}

func (m *playerModel) markRestricted() string {
	return playerMarked(playerMarkFailure, m.text("Playlist contents unavailable. Enter: play the playlist.",
		"Contenido de la lista no disponible. Enter: reproducir la lista."))
}

type playerRow struct {
	text    string
	style   lipgloss.Style
	painted bool
	// state marca una frase de estado de la sesión: si no cabe en su zona se
	// dibuja una sola vez a todo el ancho, no recortada dentro de la caja.
	state bool
}

func playerRowAt(rows []playerRow, i int) playerRow {
	if i >= 0 && i < len(rows) {
		return rows[i]
	}
	return playerRow{}
}

// playerRenderRow fits a row to the width, pads it, then applies its style so
// backgrounds span the terminal.
func playerRenderRow(row playerRow, width int) string {
	if width <= 0 {
		return ""
	}
	text := row.text
	if lipgloss.Width(text) > width {
		text = playerFit(text, width)
	}
	if pad := width - lipgloss.Width(text); pad > 0 {
		text += strings.Repeat(" ", pad)
	}
	return row.style.Render(text)
}

// playerBand elige la forma de la pantalla: la primera banda de la escalera
// cuyo ancho y alto cumplen manda, así un alto que no llega al umbral de su
// ancho cae en la forma siguiente y no en la más pobre.
func playerBand(width, height int) int {
	switch {
	case width < playerMinWidth || height < playerMinHeight:
		return playerBandInsufficient
	case width >= playerFullWidth && height >= playerFullHeight:
		return playerBandWide
	case width >= playerMediumWidth && height >= playerMediumHeight:
		return playerBandMedium
	case width >= playerCompactWidth && height >= playerCompactHeight:
		return playerBandCompact
	}
	return playerBandMinimum
}

// playerGuidedEligible es la regla que comparten Configuración y Reproductor:
// desde el piso del asistente (60 columnas × 22 filas) el reproductor usa su
// escena guiada. Por debajo queda el respaldo clásico con su propia escalera de
// bandas, sin cambiar ninguna de sus vistas.
func playerGuidedEligible(width, height int) bool {
	return width >= setupNarrowMinWidth && height >= setupNarrowMinHeight
}

// playerBodyMinimum son las filas que la composición necesita para leerse: la
// tabla conserva encabezado y una pista, o el cuerpo deja de pedir reglas. La
// banda mínima pide solo su fila de contexto: la tabla entra después, cuando
// las filas alcanzan para su encabezado (ver playerMinimumTableBody).
func playerBodyMinimum(band int) int {
	switch band {
	case playerBandWide, playerBandMedium:
		return 5 // Borde, encabezado, regla, una pista y borde.
	case playerBandCompact:
		return playerMinBodyRoom
	}
	return 1
}

// playerSizeMessage es la banda insuficiente: una sola fila centrada que nombra
// el tamaño mínimo y el actual, sin cajas.
func (m *playerModel) playerSizeMessage(width int) string {
	format := m.text("Minimum %d×%d · now %d×%d", "Mínimo %d×%d · ahora %d×%d")
	message := fmt.Sprintf(format, playerMinWidth, playerMinHeight, m.width, m.height)
	text := playerEllipsis(message, width)
	left := max(0, (width-lipgloss.Width(text))/2)
	return strings.Repeat(" ", left) + playerPad(text, width-left)
}

func (m *playerModel) View() tea.View {
	content := m.viewText()
	if m.graphics.renderer == coverKitty && m.graphics.damage == "" {
		last := strings.LastIndexByte(content, '\n') + 1
		content = content[:last] + coverFramePrefix + coverKittyClear + coverFrameEnd + content[last:]
	}
	view := tea.NewView(content)
	view.AltScreen = true
	return view
}

func (m *playerModel) viewText() string {
	m.graphics.damage = ""
	if m.quit || m.width < 1 || m.height < 1 {
		return ""
	}
	if m.settings.open {
		m.graphics.forget()
		return m.settings.view(m.preferences, m.width, m.height)
	}
	if m.help {
		m.graphics.forget()
		return m.helpView()
	}
	styles := m.styles()
	width, height := m.width, m.height
	band := playerBand(width, height)
	if band == playerBandInsufficient {
		m.graphics.forget()
		return m.playerSizeMessage(width)
	}
	if playerGuidedEligible(width, height) {
		return m.workspaceView(styles)
	}
	rule := styles.muted.Render(strings.Repeat("─", width))

	play := m.playerBoxRows(width, styles)
	// Las frases de estado que no caben en su caja ocupan filas reservadas a
	// todo el ancho, directamente sobre el reproductor.
	overflow := playerSentenceRows(m.playerOverflowRows(styles), width)
	divider := height-3-len(play)-len(overflow) >= playerBodyMinimum(band)
	room := height - 2 - len(play) - len(overflow)
	if divider {
		room--
	}
	room = max(0, room)
	body, _ := m.bodyRows(width, styles, room)
	if len(body) > room {
		body = body[:room]
	}

	rows := make([]string, 0, height)
	rows = append(rows, playerRenderRow(playerRow{text: playerSpread("Pulso", m.statusWord(), width), style: styles.banner}, width))
	rows = append(rows, playerRenderRow(playerRow{text: m.searchRow(width, styles)}, width))
	// La regla del encabezado cede si hace falta una fila para el contenido.
	if divider && len(body) > 0 {
		rows = append(rows, rule)
	}
	for _, row := range body {
		rows = append(rows, playerRenderRow(row, width))
	}
	// Las filas que el cuerpo no usa se dibujan en blanco: el reproductor queda
	// siempre al pie de la ventana, como en la matriz de tamaños.
	for i := len(body); i < room; i++ {
		rows = append(rows, playerRenderRow(playerRow{}, width))
	}
	for fill := height - len(rows) - len(play) - len(overflow); fill > 0; fill-- {
		rows = append(rows, playerRenderRow(playerRow{}, width))
	}
	// La frase promovida va una sola vez, a todo el ancho y pegada a la caja.
	for _, row := range overflow {
		rows = append(rows, playerRenderRow(row, width))
	}
	// La caja ya viene dibujada y ajustada a la ventana.
	boxTop := len(rows)
	rows = append(rows, play...)
	if len(rows) > height {
		rows = rows[:height]
	}
	// La imagen viaja en la última línea: se escribe después de todas las filas que
	// cubre, así ninguna la pinta encima. Una caja que no llegó a la ventana no
	// tiene dónde dibujarla.
	if boxTop >= len(rows) {
		boxTop = -1
	}
	// La caja clásica comparte el anclaje del borde izquierdo; la imagen empieza
	// en su primera fila interior.
	artTop := -1
	if boxTop >= 0 {
		artTop = boxTop + playerArtFirstRow + 1
	}
	rows[len(rows)-1] = m.coverGraphicFrame(rows, artTop, coverGraphicColumn)
	if toast := m.playerNoticeText(); toast != "" {
		overlayWorkspaceToast(rows, width, styles, toast)
	}
	return strings.Join(rows, "\n")
}

func playerLastRowIsRule(rows []string, width int) bool {
	return width > 0 && len(rows) > 0 && ansi.Strip(rows[len(rows)-1]) == strings.Repeat("─", width)
}

func (m *playerModel) statusWord() string {
	status := m.text("Loading", "Cargando")
	if m.loaded {
		status = m.text("Disconnected", "Sin conexión")
		if m.state.Connected {
			status = playerText(m.state.Status)
			if status == "" {
				status = m.text("Connected", "Conectado")
			}
		}
	}
	return status
}

// searchRow is the top bar: the label, the live buffer with its cursor, and the
// muted account label on the right.
func (m *playerModel) searchRow(width int, styles playerStyles) string {
	if width <= 0 {
		return ""
	}
	label := m.text("Search: ", "Buscar: ")
	focused := m.focus == playerFocusSearch
	field, fieldStyle := m.query, lipgloss.NewStyle()
	if styles.guided != nil {
		fieldStyle = styles.guided.surface
	}
	switch {
	case focused:
		field += "_"
	case field == "":
		field, fieldStyle = m.text("type to search", "escribe para buscar"), styles.muted
	}
	left := styles.label.Render(label) + fieldStyle.Render(playerFit(field, max(0, width-lipgloss.Width(label))))
	account := m.profileText()
	space := lipgloss.NewStyle()
	if styles.guided != nil {
		space = styles.guided.surface
		if m.profileName == "" || m.library.source == nil {
			account = ""
		}
	}
	if styles.guided == nil && account == "" {
		return left
	}
	// El nombre real se recorta al hueco que deja el campo de búsqueda.
	right := styles.muted.Render(playerFit(account, max(0, width-lipgloss.Width(left)-2)))
	if lipgloss.Width(left)+lipgloss.Width(right)+2 > width {
		return left
	}
	return left + space.Render(strings.Repeat(" ", width-lipgloss.Width(left)-lipgloss.Width(right))) + right
}

// profileText es la etiqueta de cuenta de la barra superior: el marcador
// apagado hasta que llega el nombre, y luego `@nombre`.
func (m *playerModel) profileText() string {
	if m.profileName != "" {
		return "@" + m.profileName
	}
	if m.profileKnown {
		// La cuenta existe pero no publica nombre: no hay etiqueta que mostrar.
		return ""
	}
	return m.text("@user", "@usuario")
}

// playerBoxBand elige la altura interior por ancho: la banda de la matriz.
func playerBoxBand(width int) int {
	switch {
	case width >= playerWideWidth:
		return playerBoxWide
	case width >= playerBoxGutter:
		return playerBoxCompact
	}
	return playerBoxMinimum
}

// playerBoxInterior recorta la banda cuando la ventana es baja: la caja deja
// sitio al encabezado y al cuerpo mínimo de la banda antes de crecer.
func playerBoxInterior(width, height int) int {
	interior := playerBoxBand(width)
	if playerBand(width, height) == playerBandCompact {
		interior = playerBoxCompact
	}
	// La banda mínima conserva metadatos y progreso antes de añadir tabla.
	minimum := playerBodyMinimum(playerBand(width, height))
	if limit := height - 2 - 1 - minimum - 2; interior > limit {
		interior = max(3, limit)
	}
	return interior
}

// playerBoxHeight cuenta el borde superior, el interior y el inferior.
func playerBoxHeight(width, height int) int {
	if width < playerBoxMinRoom {
		return 0
	}
	return playerBoxInterior(width, height) + 2
}

// playerArtSlot es la regla de la ranura del respaldo clásico: dibujarla y
// pedirla usan la misma, así una ventana estrecha no descarga una imagen que
// nunca podría pintar. La banda resuelta decide: las bandas amplia y media
// gastan la carátula grande de doce por seis celdas y la compacta la pequeña de
// siete por cuatro; la banda mínima y la insuficiente no gastan ninguna, por
// muchas filas que una ventana baja deje a la caja. La ranura vacía es la de una
// caja sin carátula. Las escenas guiadas no usan esta regla: reservan siempre la
// ranura compacta (ver playerSceneArtSlot).
func playerArtSlot(width, height int) artSlot {
	switch playerBand(width, height) {
	case playerBandWide, playerBandMedium:
		return playerArtWide
	case playerBandCompact:
		return playerArtCompact
	}
	return artSlot{}
}

// playerSceneArtSlot es la ranura que la escena dibuja y pide. Las escenas
// guiadas usan siempre la compacta porque su bloque de reproducción reserva
// cuatro filas de carátula; el respaldo clásico conserva la regla de su banda.
// Una sola función decide para ambas, así la imagen, la petición y el daño no
// pueden discrepar (S2).
func playerSceneArtSlot(width, height int) artSlot {
	if playerGuidedEligible(width, height) {
		return playerArtCompact
	}
	return playerArtSlot(width, height)
}

// playerBoxLayout reparte las filas interiores de la caja: el título la
// encabeza, le siguen el artista y el álbum. Sin carátula, el tiempo y la barra
// usan filas separadas; con ella, comparten la última fila interior de la caja.
// Las filas que no caben quedan en -1: primero cede la barra, después el
// tiempo y los metadatos secundarios, conservando siempre el título.
type playerBoxLayout struct {
	title, artist, album, time, bar int
}

func playerBoxLayoutFor(interior int) playerBoxLayout {
	switch {
	case interior >= 5:
		return playerBoxLayout{title: 0, artist: 1, album: 2, time: 3, bar: 4}
	case interior == 4:
		return playerBoxLayout{title: 0, artist: 1, album: 2, time: 3, bar: -1}
	case interior == 3:
		return playerBoxLayout{title: 0, artist: 1, album: 2, time: -1, bar: -1}
	case interior == 2:
		return playerBoxLayout{title: 0, artist: 1, album: -1, time: -1, bar: -1}
	}
	return playerBoxLayout{title: 0, artist: -1, album: -1, time: -1, bar: -1}
}

// Lo que la caja puede afirmar de la sesión: una pista real, una carga en
// curso o una sesión caída. Es una sola decisión para la línea de estado y para
// el interior, así no muestran cosas distintas.
const (
	playerBoxLive = iota
	playerBoxLoading
	playerBoxDisconnected
)

func (m *playerModel) playerBoxCondition() int {
	switch {
	case !m.loaded:
		return playerBoxLoading
	case !m.state.Connected:
		return playerBoxDisconnected
	}
	return playerBoxLive
}

// playerBoxText devuelve el título, el artista y el álbum que corresponden al
// estado actual. Un título guardado no sobrevive a una desconexión.
func (m *playerModel) playerBoxText() (title, artist, album string) {
	switch m.playerBoxCondition() {
	case playerBoxLoading:
		return m.text("Loading", "Cargando"), "", ""
	case playerBoxDisconnected:
		return m.text("Disconnected", "Sin conexión"), "", ""
	}
	title = playerText(m.state.Track.Title)
	if title == "" {
		title = m.text("Nothing playing", "No hay nada en reproducción")
	}
	return title, playerText(m.state.Track.Artist), playerText(m.state.Track.Album)
}

// playerEllipsis recorta con puntos suspensivos, que es lo único que cabe en
// una celda cuando no queda sitio.
func playerEllipsis(text string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(text) <= width {
		return text
	}
	if width == 1 {
		return "…"
	}
	return ansi.Truncate(text, width-1, "") + "…"
}

// playerBoxState es la línea de estado del borde superior: reproducción,
// aleatorio, repetición y volumen. El dispositivo remoto usa el hueco disponible
// del mismo borde, sin quitar espacio a los controles esenciales.
func (m *playerModel) playerBoxState(width int) string {
	// La pausa usa el mismo bloque macizo que el resto de los íconos: el glifo
	// de pausa tradicional llega con presentación de emoji y descuadra la barra.
	glyph := "❚❚"
	word := m.text("Paused", "En pausa")
	switch m.playerBoxCondition() {
	case playerBoxLoading:
		word = m.text("Loading", "Cargando")
	case playerBoxDisconnected:
		word = m.text("Disconnected", "Sin conexión")
	default:
		if strings.EqualFold(strings.TrimSpace(m.state.Status), "playing") {
			glyph, word = "▶", m.text("Playing", "Reproduciendo")
		}
	}
	shuffle, repeat := m.shuffleLabel(), m.repeatLabel()
	volumeWord := m.volumeLabel()
	// De la forma más holgada a la más corta: primero se pierden los espacios,
	// luego la palabra del estado y, por último, el modo que no cabe.
	options := []string{
		glyph + " " + word + "  ▸  " + shuffle + "  ▸  " + repeat + "  ▸  " + volumeWord,
		glyph + " " + word + " ▸ " + shuffle + " ▸ " + repeat + " ▸ " + volumeWord,
		glyph + " ▸ " + shuffle + " ▸ " + repeat + " ▸ " + volumeWord,
		glyph + " " + word + " ▸ " + shuffle + " ▸ " + volumeWord,
		glyph + " " + word + " ▸ " + volumeWord,
	}
	if device := m.playerBoxDeviceLabel(); device != "" {
		tight := strings.ReplaceAll(options[1], " ▸ ", " ▸")
		for _, line := range []string{options[0], options[1], tight} {
			if full := line + " · " + device; lipgloss.Width(full) <= width {
				return full
			}
		}
	}
	for _, line := range options {
		if lipgloss.Width(line) <= width {
			return line
		}
	}
	return playerEllipsis(options[len(options)-1], width)
}

func (m *playerModel) playerBoxDeviceLabel() string {
	if device := playerRemoteDevice(m.state.Device); device != "" && m.playerBoxCondition() == playerBoxLive {
		return m.text("Device ", "Dispositivo ") + device
	}
	return ""
}

// playerBoxStateStyled conserva los espacios y aplica el acento a los estados
// activos, al dispositivo y al volumen mientras dura su cambio.
func (m *playerModel) playerBoxStateStyled(state string, styles playerStyles) string {
	paint := func(text string, style lipgloss.Style) string {
		value := strings.TrimSpace(text)
		if value == "" {
			return text
		}
		start := strings.Index(text, value)
		return text[:start] + style.Render(value) + text[start+len(value):]
	}
	parts := strings.Split(state, "▸")
	for i, part := range parts {
		value, remote, hasRemote := strings.Cut(part, " · ")
		style := styles.muted
		if i == 0 {
			style = lipgloss.NewStyle().Bold(true)
		}
		label := strings.TrimSpace(value)
		active := i == 0 && playerPlaying(m.state.Status) ||
			label == m.shuffleLabel() && m.shuffleWanted() ||
			label == m.repeatLabel() && m.repeatActive() ||
			label == m.volumeLabel() && m.volumeHighlighted()
		if active {
			style = styles.accent
		}
		parts[i] = paint(value, style)
		if hasRemote {
			parts[i] += styles.accent.Render(" · " + remote)
		}
	}
	return strings.Join(parts, styles.muted.Render("▸"))
}

// repeatActive informa si la repetición está en cualquier modo distinto de off,
// que es cuando la barra la destaca.
func (m *playerModel) repeatActive() bool {
	switch m.repeatWanted() {
	case "context", "track":
		return true
	}
	return false
}

// volumeHighlighted informa si el volumen se cambió hace instantes. Mide contra
// el reloj del modelo, que las pruebas sustituyen para no esperar de verdad.
func (m *playerModel) volumeHighlighted() bool {
	return m.flashVisible(m.volumeShownAt)
}

// playerBoxArtLines devuelve las filas de la ranura: la imagen ya decodificada a
// la medida de esa ranura cuando llegó y, mientras no esté, el bloque de
// iniciales. El segundo valor dice si las filas ya traen su color, porque la
// carátula usa 24 bits por celda.
func (m *playerModel) playerBoxArtLines(slot artSlot) ([]string, bool) {
	if rows, ok := m.covers.rows(playerText(m.state.Track.URI), slot); ok {
		return rows, true
	}
	return m.playerBoxArt(slot), false
}

// coverRequest pide lo que falte para dibujar la carátula de la pista en
// reproducción. Se llama al llegar un estado, una página o un tamaño, nunca al
// dibujar: así la primera pintura muestra las iniciales sin esperar la imagen, y
// una banda que no tiene ranura no descarga ni pregunta nada.
func (m *playerModel) coverRequest() tea.Cmd {
	if m.covers == nil || m.quit || m.playerBoxCondition() != playerBoxLive {
		return nil
	}
	if !playerSceneArtSlot(m.width, m.height).ok() {
		return nil
	}
	return m.covers.request(m.ctx, playerText(m.state.Track.URI))
}

// playerBoxArt devuelve el bloque de iniciales de la carátula: dos letras del
// título mientras no haya imagen que dibujar. La ranura decide la altura y el
// ancho de cada fila.
func (m *playerModel) playerBoxArt(slot artSlot) []string {
	initials := "♪"
	if title := playerText(m.state.Track.Title); title != "" {
		letters := make([]rune, 0, 2)
		for _, word := range strings.Fields(title) {
			runes := []rune(word)
			// Las palabras cortas (“de”, “la”) no aportan inicial.
			if len(runes) < 3 {
				continue
			}
			letters = append(letters, runes[0])
			if len(letters) == 2 {
				break
			}
		}
		if len(letters) == 0 {
			letters = append(letters, []rune(title)[0])
		}
		initials = strings.ToUpper(string(letters))
	}
	inner := slot.columns - 2
	pad := max(0, inner-lipgloss.Width(initials))
	left := pad / 2
	middle := strings.Repeat(" ", left) + initials + strings.Repeat(" ", pad-left)
	blank := "│" + strings.Repeat(" ", inner) + "│"
	rows := make([]string, 0, slot.rows)
	for row := 0; row < slot.rows; row++ {
		switch {
		case row == 0:
			rows = append(rows, "┌"+strings.Repeat("─", inner)+"┐")
		case row == slot.rows-1:
			rows = append(rows, "└"+strings.Repeat("─", inner)+"┘")
		case row == slot.rows/2:
			rows = append(rows, "│"+middle+"│")
		default:
			rows = append(rows, blank)
		}
	}
	return rows
}

// playerBoxRows dibuja la caja completa: la línea de estado en el borde
// superior, el interior y el borde inferior. Cada fila mide exactamente width.
func (m *playerModel) playerBoxRows(width int, styles playerStyles) []string {
	if width < playerBoxMinRoom {
		return nil
	}
	interior := playerBoxInterior(width, m.height)
	inner := width - 2
	edge := styles.muted
	rows := make([]string, 0, interior+2)

	state := m.playerBoxState(max(1, inner-4))
	// El marco conserva su gris sin envolver ni recolorear los valores primarios.
	border := edge.Render("─ ") + m.playerBoxStateStyled(state, styles) + edge.Render(" ")
	border += edge.Render(strings.Repeat("─", max(0, inner-lipgloss.Width(border))))
	rows = append(rows, edge.Render("┌")+playerFit(border, inner)+edge.Render("┐"))

	slot := playerArtSlot(width, m.height)
	hasArt := slot.ok() && m.playerBoxCondition() == playerBoxLive
	var art []string
	var artColored bool
	if hasArt {
		art, artColored = m.playerCoverFallback(slot)
	}
	left := "  "
	if hasArt {
		left = "  " + strings.Repeat(" ", slot.columns) + "  "
	}
	textWidth := max(1, inner-lipgloss.Width(left)-2)
	// La barra no deja margen derecho: ocupa todas las celdas que quedan hasta el
	// borde interior de la caja, que es lo que pidió S2.
	barWidth := max(1, inner-lipgloss.Width(left))

	title, artist, album := m.playerBoxText()
	device := m.playerBoxDeviceLabel()
	if width < 60 || strings.HasSuffix(state, " · "+device) {
		device = ""
	}
	layout := playerBoxLayoutFor(interior)
	if hasArt {
		layout.title = playerArtFirstRow + (slot.rows-3)/2
		layout.artist, layout.album = layout.title+1, layout.title+2
		layout.time, layout.bar = interior-1, -1
	}
	// Una caja que no está viva no afirma nada de la sesión, y el tiempo es
	// parte de esa afirmación: el total en cero y la posición en cero, para que
	// la línea no deje una última posición junto a un total que ya no existe.
	var position, duration int64
	if m.playerBoxCondition() == playerBoxLive {
		position, duration = m.playhead(), m.state.Track.DurationMS
	}
	progress := lipgloss.NewStyle().Bold(true).Render(playerTime(position, duration))
	bar := playerBar(position, duration, barWidth)

	if hasArt {
		progress += "  " + styles.muted.Render(playerBar(position, duration, inner-2-lipgloss.Width(progress)-2))
	}

	// Los metadatos se centran en la imagen; el progreso recupera su margen.
	for row := 0; row < interior; row++ {
		text, style := "", lipgloss.Style{}
		switch row {
		case layout.title:
			text, style = title, styles.accent
		case layout.artist:
			text, style = artist, styles.muted
		case layout.album:
			text, style = album, styles.muted
		case layout.time:
			text = progress
		case layout.bar:
			text, style = bar, styles.muted
		}
		line := left
		if hasArt && row >= playerArtFirstRow+slot.rows {
			line = "  "
		}
		if hasArt && row-playerArtFirstRow >= 0 && row-playerArtFirstRow < len(art) {
			// La carátula trae su color de 24 bits por celda; las iniciales van
			// con el color atenuado del tema.
			cell := art[row-playerArtFirstRow]
			if !artColored {
				cell = styles.muted.Render(cell)
			}
			line = "  " + cell + "  "
		} // Solo la barra usa el ancho completo: las líneas de texto dejan el
		// margen derecho que las separa del borde.
		rowWidth := textWidth
		if hasArt && row >= playerArtFirstRow+slot.rows {
			rowWidth = max(1, inner-lipgloss.Width(line)-2)
		}
		if hasArt && row == layout.time {
			rowWidth = max(1, inner-lipgloss.Width(line))
		}
		if row == layout.bar {
			rowWidth = barWidth
		}
		value := style.Render(playerEllipsis(text, rowWidth))
		if row == layout.album && device != "" {
			value = styles.accent.Render(playerEllipsis(device, rowWidth))
			if room := rowWidth - lipgloss.Width(value) - 3; text != "" && room > 0 {
				value = style.Render(playerEllipsis(text, room)+" · ") + value
			}
		}
		line += playerPad(value, rowWidth)
		rows = append(rows, edge.Render("│")+playerPad(line, inner)+edge.Render("│"))
	}
	rows = append(rows, edge.Render("└")+edge.Render(strings.Repeat("─", inner))+edge.Render("┘"))
	return rows
}

// playerLocalDevice es el nombre que Soloist reporta para la reproducción
// local; la barra lo omite porque es la norma y solo hace ruido.
const playerLocalDevice = "Pulso"

// playerRemoteDevice devuelve el dispositivo solo cuando no es el local.
func playerRemoteDevice(device string) string {
	device = playerText(device)
	if strings.EqualFold(device, playerLocalDevice) {
		return ""
	}
	return device
}

// shuffleMode renders the shuffle state Soloist last reported.
func (m *playerModel) shuffleMode() string {
	if !m.state.OptionsKnown && m.wantShuffle == nil {
		return "—"
	}
	if m.shuffleWanted() {
		return m.text("on", "activado")
	}
	return m.text("off", "apagado")
}

// repeatMode renders off, all (context) or one (track).
func (m *playerModel) repeatMode() string {
	if !m.state.OptionsKnown && m.wantRepeat == "" {
		return "—"
	}
	switch m.repeatWanted() {
	case "context":
		return m.text("All", "Todo")
	case "track":
		return m.text("Track", "Pista")
	default:
		return m.text("off", "apagado")
	}
}

func (m *playerModel) shuffleLabel() string {
	return fmt.Sprintf(m.text("Shuffle: %s", "Aleatorio: %s"), m.shuffleMode())
}

func (m *playerModel) repeatLabel() string {
	return fmt.Sprintf(m.text("Repeat: %s", "Repetición: %s"), m.repeatMode())
}

func (m *playerModel) volumeLabel() string {
	return fmt.Sprintf(m.text("Volume: %d%%", "Volumen: %d%%"), playerVolume(m.state.Volume))
}

// playerSessionNotice describe el último aviso que informó Soloist.
func (m *playerModel) playerSessionNotice() string {
	switch m.state.PlaylistShuffle {
	case soloist.PlaylistShuffleWaiting:
		return m.text("Waiting for playlist confirmation…", "Esperando confirmación de la lista…")
	case soloist.PlaylistShuffleUnconfirmed:
		if m.state.Connected {
			return m.text("Playlist shuffle not applied.", "No se aplicó el aleatorio de la lista.")
		}
		return m.text("Playlist shuffle not applied. Retry after reconnecting.", "No se aplicó el aleatorio de la lista. Reinténtalo al reconectar.")
	}
	return playerText(m.state.Notice)
}

// playerNoticeText devuelve el aviso breve más reciente.
func (m *playerModel) playerNoticeText() string {
	if m.actionNotice != "" && m.flashVisible(m.actionNoticeAt) {
		return m.actionNotice
	}
	if m.saved && m.preferencesNoticeVisible() {
		return m.text("Preferences saved.", "Preferencias guardadas.")
	}
	if m.saveTo.notice == saveNoticeSaved {
		return m.saveNoticeText()
	}
	return ""
}

// quitApp sale de la aplicación: `q` sin campo de texto y `Ctrl+C` siempre.
func (m *playerModel) quitApp() tea.Cmd {
	m.quit = true
	// Salir deja sin efecto el `d` que quedó en vuelo; la carátula gráfica no
	// necesita nada: su escritura corre en este mismo hilo y ve `quit` antes de
	// escribir.
	m.invalidateDiscover()
	m.cancel()
	return tea.Quit
}

// backToTable es el único trabajo de Esc: vuelve a la tabla y, si la tabla
// muestra resultados, los cancela y devuelve la lista que había debajo. Nunca
// sale de la aplicación y nunca cierra la lista abierta; para eso está `c`.
func (m *playerModel) backToTable() {
	if m.search.active {
		m.search.close()
	}
	m.focus = playerFocusTable
}

// showQueue devuelve la tabla a la cola: cierra la búsqueda mostrada y la lista
// abierta, que es lo único que decide qué dibuja la tabla.
func (m *playerModel) showQueue() {
	m.clearCollection()
	m.search.close()
	m.library.closePlaylist()
	m.focus = playerFocusTable
}

// closePlaylist devuelve la tabla a la cola: olvida la lista abierta con sus
// filas y cancela la página que estuviera en camino. El aviso de la propia
// biblioteca, que llega antes de abrir nada, se conserva.
func (l *libraryState) closePlaylist() {
	if l == nil {
		return
	}
	l.stopWork()
	if l.loadedTracks {
		l.notice, l.err = libraryNoticeNone, nil
	}
	l.playlist, l.tracks = libraryPlaylist{}, nil
	l.trackTotal, l.trackMore, l.trackOffset = 0, false, 0
	l.tableSelected, l.loadingTracks, l.loadedTracks, l.restricted = 0, false, false, false
}

func (m *playerModel) bodyRows(width int, styles playerStyles, room int) ([]playerRow, []playerRow) {
	if room <= 0 || width <= 0 {
		return nil, nil
	}
	if zones, queue := m.zoneComposition(); zones {
		return m.zoneRows(width, styles, room, queue)
	}
	switch playerBand(width, m.height) {
	case playerBandCompact:
		return m.stackedRows(width, styles, room), nil
	}
	// La banda mínima: la fila que nombra la biblioteca y, cuando las filas
	// alcanzan para el encabezado de la tabla y su regla, la tabla también.
	rows := []playerRow{{text: m.librarySwitcher(width), style: styles.label}}
	if room < playerMinimumTableBody {
		return rows, nil
	}
	return append(rows, m.tableZoneRows(width, styles, room-1)...), nil
}

// zoneComposition decide qué bandas clásicas usan cajas, con o sin cola lateral.
func (m *playerModel) zoneComposition() (zones, queue bool) {
	switch playerBand(m.width, m.height) {
	case playerBandWide:
		return true, true
	case playerBandMedium:
		return true, false
	}
	return false, false
}

// playerZoneWidths reparte el ancho de la banda entre las cajas: la biblioteca
// tiene ancho fijo, la cola también cuando existe, y la tabla se queda el resto.
func playerZoneWidths(width int, queue bool) (library, table, upcoming int) {
	library = playerLibraryMid
	if queue {
		library, upcoming = playerLibraryZone, playerQueueZone
	}
	table = width - library - playerZoneGap
	if queue {
		table -= upcoming + playerZoneGap
	}
	return library, table, upcoming
}

// zoneRows es la composición de cajas de las bandas amplia y media:
// la biblioteca a la izquierda, la tabla flexible y, cuando
// la composición la pide, la cola con su bloque de contexto. Las tres cajas
// comparten alto y cada fila mide exactamente width, así que solo la tabla cede
// filas. Devuelve además las frases de estado que no caben en su caja y se
// dibujan a todo el ancho.
func (m *playerModel) zoneRows(width int, styles playerStyles, room int, queue bool) ([]playerRow, []playerRow) {
	libraryWidth, tableWidth, queueWidth := playerZoneWidths(width, queue)
	if room < 2 || tableWidth < playerZoneMinTable {
		return nil, nil
	}
	libraryInterior := libraryWidth - 2
	libraryRows := m.libraryRows(styles, libraryInterior)
	libraryContent, overflow := playerZoneState(libraryRows, libraryInterior)
	tableInterior := tableWidth - 2
	tableContent, sentences := playerZoneState(m.tableZoneRows(tableInterior, styles, room-2), tableInterior)
	library := playerZoneRows(libraryWidth, room, m.text("LIBRARY", "BIBLIOTECA"),
		m.zoneEdge(playerFocusSidebar, styles), m.zoneEdge(playerFocusSidebar, styles), libraryContent)
	table := playerZoneRows(tableWidth, room, m.mainTitle(),
		m.zoneEdge(playerFocusTable, styles), m.zoneEdge(playerFocusTable, styles), tableContent)
	var upcoming []string
	if queue {
		upcoming = playerZoneRows(queueWidth, room, m.text("UP NEXT", "A CONTINUACIÓN"),
			m.queueEdge(styles), m.queueEdge(styles), m.queueRows(queueWidth-2, styles, room-2))
	}
	gap := strings.Repeat(" ", playerZoneGap)
	rows := make([]playerRow, 0, room)
	for i := 0; i < room; i++ {
		line := library[i] + gap + table[i]
		if queue {
			line += gap + upcoming[i]
		}
		rows = append(rows, playerRow{text: line})
	}
	return rows, append(overflow, sentences...)
}

// playerLibraryViewport recorta la lista de listas a las filas visibles y
// mantiene dentro la fila seleccionada. Sin recorte devuelve las filas tal
// cual, así una lista que cabe no cambia de sitio ni de tamaño.
func playerLibraryViewport(rows []playerRow, selected, room int) []playerRow {
	if room <= 0 {
		return nil
	}
	if len(rows) <= room {
		return rows
	}
	start := min(max(0, selected-room+1), len(rows)-room)
	return rows[start : start+room]
}

// playerZoneState separa las frases de estado de una zona: las que caben se
// quedan dentro y las que no se promueven a la fila a todo el ancho. La
// decisión lee la marca de estado de la fila, nunca su texto: cualquier frase de
// sesión que no quepa se promueve, empiece con el glifo que empiece. La caja
// conserva la marca corta de las frases que la traen.
func playerZoneState(rows []playerRow, interior int) ([]playerRow, []playerRow) {
	kept := make([]playerRow, 0, len(rows))
	var overflow []playerRow
	for _, row := range rows {
		if !row.state || lipgloss.Width(row.text) <= interior {
			kept = append(kept, row)
			continue
		}
		overflow = append(overflow, row)
		kept = append(kept, playerRow{text: playerStateMark(row.text), style: row.style, state: true})
	}
	return kept, overflow
}

// playerStateMark es la marca con la que empieza una frase de estado, o nada
// cuando la fila no trae una. Solo decora la fila que queda en la zona: no
// decide si la frase se promueve.
func playerStateMark(text string) string {
	for _, mark := range []string{playerMarkLoading, playerMarkEmpty, playerMarkFailure, playerMarkNotice} {
		if strings.HasPrefix(text, mark+" ") {
			return mark
		}
	}
	return ""
}

// playerOverflowRows son las frases de estado que no caben en su caja. Se
// calculan antes del reparto porque su fila a todo el ancho va reservada.
func (m *playerModel) playerOverflowRows(styles playerStyles) []playerRow {
	zones, queue := m.zoneComposition()
	if !zones {
		return nil
	}
	library, table, _ := playerZoneWidths(m.width, queue)
	libraryInterior, tableInterior := library-2, table-2
	_, overflow := playerZoneState(m.libraryRows(styles, libraryInterior), libraryInterior)
	_, sentences := playerZoneState(m.tableRows(tableInterior, styles, 0), tableInterior)
	return append(overflow, sentences...)
}

// playerSentenceRows dibuja las frases promovidas a todo el ancho, envueltas en
// varias filas cuando siguen sin caber. Cada fila mide exactamente width.
func playerSentenceRows(rows []playerRow, width int) []playerRow {
	var lines []playerRow
	for _, row := range rows {
		for _, line := range playerWrap(row.text, width) {
			lines = append(lines, playerRow{text: line, style: row.style})
		}
	}
	return lines
}

// playerWrap corta una frase por palabras dentro del ancho; una palabra más
// larga que la ventana se parte para no perder ninguna letra.
func playerWrap(text string, width int) []string {
	if width <= 0 {
		return nil
	}
	var lines []string
	line := ""
	flush := func() {
		if line != "" {
			lines = append(lines, line)
			line = ""
		}
	}
	for _, word := range strings.Fields(text) {
		switch {
		case line == "":
			line = word
		case lipgloss.Width(line)+1+lipgloss.Width(word) <= width:
			line += " " + word
		default:
			flush()
			line = word
		}
		for lipgloss.Width(line) > width {
			head := ansi.Truncate(line, width, "")
			lines = append(lines, head)
			line = strings.TrimSpace(strings.TrimPrefix(line, head))
		}
	}
	flush()
	return lines
}

// playerZoneRows dibuja una caja de zona: el título vive en el borde superior,
// las filas que no caben se recortan y la caja devuelve exactamente height
// filas de exactamente width celdas.
func playerZoneRows(width, height int, title string, edge, heading lipgloss.Style, rows []playerRow) []string {
	if width < 2 || height < 2 {
		return nil
	}
	inner := width - 2
	label := "─ " + playerEllipsis(title, max(0, inner-3)) + " "
	label += strings.Repeat("─", max(0, inner-lipgloss.Width(label)))
	label = playerFit(label, inner)
	lines := make([]string, 0, height)
	lines = append(lines, edge.Render("┌")+heading.Render(label)+edge.Render("┐"))
	for i := 0; i < height-2; i++ {
		lines = append(lines, edge.Render("│")+playerCell(playerRowAt(rows, i), inner)+edge.Render("│"))
	}
	lines = append(lines, edge.Render("└")+edge.Render(strings.Repeat("─", inner))+edge.Render("┘"))
	return lines
}

// zoneEdge acentúa el borde de la zona que tiene el foco y apaga las demás.
func (m *playerModel) zoneEdge(panel playerPanel, styles playerStyles) lipgloss.Style {
	if m.focus == panel {
		return styles.accent
	}
	return styles.muted
}

// queueEdge acentúa la cola cuando es el contenido de la tabla con el foco: no
// hay lista abierta, ni búsqueda, ni selector de guardado por delante.
func (m *playerModel) queueEdge(styles playerStyles) lipgloss.Style {
	if m.focus == playerFocusTable && m.saveTo.phase == saveIdle && !m.search.active && !m.library.open() {
		return styles.accent
	}
	return styles.muted
}

// queueRows es el interior de la caja A CONTINUACIÓN: las pistas que siguen,
// cada una con su artista en la fila de abajo, y el bloque de contexto anclado
// al fondo de la caja.
func (m *playerModel) queueRows(width int, styles playerStyles, room int) []playerRow {
	if width <= 0 || room <= 0 {
		return nil
	}
	context := []playerRow{
		{text: m.text("CONTEXT", "CONTEXTO"), style: styles.label},
		{text: m.queuePlaylist(), style: styles.muted},
		{text: m.shuffleLabel() + " · " + m.repeatLabel(), style: styles.muted},
	}
	if len(context) > room {
		context = context[:room]
	}
	rows := make([]playerRow, 0, room)
	if state, ok := m.queueStateRow(styles); ok {
		rows = append(rows, state)
	} else {
		for i, track := range m.state.Queue {
			if len(rows)+2+len(context) > room {
				break
			}
			rows = append(rows, playerRow{text: fmt.Sprintf("%d ", i+1) + playerText(track.Title)})
			rows = append(rows, playerRow{text: "  " + playerText(track.Artist), style: styles.muted})
		}
	}
	for len(rows)+len(context) < room {
		rows = append(rows, playerRow{})
	}
	return append(rows, context...)
}

// queuePlaylist nombra la lista que suena: la que informa Soloist y, cuando no
// hay ninguna, la lista abierta en la biblioteca.
func (m *playerModel) queuePlaylist() string {
	if m.loaded && m.state.Connected {
		if name := playerText(m.state.PlaylistContext); name != "" {
			return name
		}
	}
	if m.library.open() {
		if name := playerText(m.library.playlist.Name); name != "" {
			return name
		}
	}
	return m.text("No playlist", "Sin lista")
}

// stackedRows is the compact breakpoint layout: one library switcher row above
// the table.
func (m *playerModel) stackedRows(width int, styles playerStyles, room int) []playerRow {
	rows := []playerRow{{text: m.librarySwitcher(width), style: styles.label}}
	return append(rows, m.mainRows(width, styles, max(1, room-1))...)
}

func playerCell(row playerRow, width int) string {
	if width <= 0 {
		return ""
	}
	text := playerFit(row.text, width)
	text += strings.Repeat(" ", max(0, width-lipgloss.Width(text)))
	return row.style.Render(text)
}

// librarySelection is the playlist under the sidebar cursor, or the state row
// that stands in for an unavailable library in the stacked summary.
func (m *playerModel) librarySelection() string {
	if playlist, ok := m.library.selectedPlaylist(); ok {
		name := playerText(playlist.Name)
		if name != "" {
			if m.playingPlaylist(playlist) {
				return "♪ " + name
			}
			return name
		}
	}
	if rows := m.libraryStateRows(m.styles()); len(rows) > 0 {
		return strings.TrimSpace(rows[0].text)
	}
	return m.markEmpty()
}

// librarySwitcher is the stacked one-line sidebar: it names the current
// selection and the zone key that changes it. Una frase de estado más larga que
// la línea usa su variante breve y, si aun así no cabe, la tecla corta: el
// aviso nunca se corta a mitad de palabra (S6).
func (m *playerModel) librarySwitcher(width int) string {
	left := m.text("LIBRARY: ", "BIBLIOTECA: ") + m.librarySelection()
	change := m.text("l library", "l biblioteca")
	if width < playerSwitcherKey {
		change = "l"
	}
	if lipgloss.Width(left)+lipgloss.Width(change) >= width {
		if compact := m.libraryCompactSelection(); compact != m.librarySelection() {
			left = m.text("LIBRARY: ", "BIBLIOTECA: ") + compact
		}
	}
	if lipgloss.Width(left)+lipgloss.Width(change) >= width {
		change = "l"
	}
	return playerSpread(left, change, width)
}

// libraryCompactSelection es la variante de una línea del estado sin catálogo:
// los fallos de autorización se abrevian para el selector estrecho, que no
// envuelve. La columna panorámica sigue envolviendo la frase completa, con la
// garantía de que la reproducción funciona (S6).
func (m *playerModel) libraryCompactSelection() string {
	library := m.library
	if !library.canAuthorize() {
		return m.librarySelection()
	}
	switch library.notice {
	case libraryNoticeAuthFailed:
		return playerMarked(playerMarkFailure, m.text("Spotify unavailable. Enter: retry.",
			"Spotify no disponible. Enter: reintentar."))
	case libraryNoticeClientID:
		return playerMarked(playerMarkFailure, m.text("Restart Pulso: finish the Spotify step.",
			"Reinicia Pulso: falta el paso de Spotify."))
	}
	return m.librarySelection()
}

// sidebarRows lista una barra lateral que ninguna banda dibuja ya: solo la usan
// las pruebas, como fuente del título, de las filas de listas y de las filas de
// estado. La banda compacta y el preset estrecho no la usan: dibujan su selector
// con librarySwitcher, y libraryRows alimenta únicamente la caja de biblioteca de
// las bandas amplia y media y del preset panorámico.
func (m *playerModel) sidebarRows(styles playerStyles, width int) []playerRow {
	rows := []playerRow{{text: m.text("LIBRARY", "BIBLIOTECA"), style: styles.label}}
	return append(rows, m.libraryRows(styles, width)...)
}

// playingPlaylist informa si la lista es la que Soloist reporta como contexto
// en reproducción: por URI cuando está disponible y solo por nombre exacto
// cuando no. Nunca marca por coincidencia parcial ni dos listas a la vez.
func (m *playerModel) playingPlaylist(playlist libraryPlaylist) bool {
	if !m.loaded || !m.state.Connected {
		return false
	}
	if uri := playerText(m.state.PlaylistContextURI); uri != "" {
		return playerText(playlist.URI) == uri
	}
	name := playerText(m.state.PlaylistContext)
	return name != "" && playerText(playlist.Name) == name
}

// libraryRows lists playlists and ends in the state rows: loading, empty, error
// and unauthorized each read differently. La caja escribe el título en su
// borde, así que éstas son sus únicas filas interiores.
func (m *playerModel) libraryRows(styles playerStyles, width int) []playerRow {
	var rows []playerRow
	library := m.library
	for i, playlist := range library.playlists {
		playing := m.playingPlaylist(playlist)
		marker := "  "
		if i == library.sidebarSelected {
			marker = "> "
		}
		style := lipgloss.NewStyle()
		if playing {
			style = styles.accent
		} else if i == library.sidebarSelected && m.focus == playerFocusSidebar {
			style = styles.accent
		}
		name := playerText(playlist.Name)
		if name == "" {
			name = m.text("Untitled playlist", "Lista sin título")
		}
		text := marker + name
		if playing {
			text = marker + "♪ " + name
		}
		if owner := playerText(playlist.Owner); owner != "" && lipgloss.Width(text)+lipgloss.Width(owner)+3 <= width {
			text += " · " + owner
		}
		rows = append(rows, playerRow{text: text, style: style})
	}
	return append(rows, m.libraryStateRows(styles)...)
}

// libraryStateRows explains an unavailable library with the same localized
// sentence the other panels use for that concept. Cada fila es una frase de
// estado: la caja la dibuja entera o la promueve a todo el ancho.
func (m *playerModel) libraryStateRows(styles playerStyles) []playerRow {
	library := m.library
	state := func(text string, style lipgloss.Style) playerRow {
		return playerRow{text: text, style: style, state: true}
	}
	muted := func(text string) playerRow { return state(text, styles.muted) }
	switch {
	case library.canAuthorize():
		switch {
		case library.authURL != "":
			// El enlace es un dato, no una frase: se queda en la caja, recortado
			// como hasta ahora, para no mostrar su consulta a todo el ancho.
			return []playerRow{{text: "  " + library.authURL, style: styles.muted}}
		case library.authorizing():
			return []playerRow{muted(playerMarked(playerMarkNotice, m.text("Waiting for Spotify…", "Esperando a Spotify…")))}
		case library.notice == libraryNoticeAuthFailed:
			return []playerRow{state(playerMarked(playerMarkFailure, m.text("Spotify unavailable; playback works. Enter: retry.",
				"Spotify no disponible; la reproducción funciona. Enter: reintentar.")), styles.failure)}
		case library.notice == libraryNoticeClientID:
			return []playerRow{state(playerMarked(playerMarkFailure, m.text("Restart Pulso and complete the Spotify step.",
				"Reinicia Pulso y completa el paso de Spotify.")), styles.failure)}
		default:
			return []playerRow{muted(m.markUnauthorized())}
		}
	case library.source == nil:
		return []playerRow{muted(m.markEmpty())}
	case library.playlistErr != nil && len(library.playlists) == 0:
		return []playerRow{state(m.markError(), styles.failure)}
	case library.playlistErr != nil:
		return []playerRow{state(m.text("More playlists unavailable · <↓> to retry", "Faltan listas · <↓> para reintentar"), styles.failure)}
	case library.loadingPlaylists || !library.loadedPlaylists:
		return []playerRow{muted(m.markLoading())}
	case library.loadedPlaylists && len(library.playlists) == 0:
		return []playerRow{muted(m.markEmpty())}
	}
	return nil
}

func (m *playerModel) mainTitle() string {
	if m.saveTo.phase != saveIdle {
		return m.saveTitle()
	}
	if m.focus == playerFocusCollection && !playerGuidedEligible(m.width, m.height) {
		return m.text("2 Library", "2 Biblioteca")
	}
	if m.search.active {
		return m.searchTitle()
	}
	if m.collection.kind != 0 {
		return m.collectionTitle()
	}
	if m.library.open() {
		title := playerText(m.library.playlist.Name)
		if title == "" {
			title = m.text("Playlist", "Lista")
		}
		total := max(m.library.trackTotal, len(m.library.tracks))
		if total > 0 {
			title += " · " + fmt.Sprintf(m.text("%d tracks", "%d canciones"), total)
		}
		return title
	}
	title := m.text("Playback", "Reproducción")
	if m.loaded && m.state.Connected {
		title += " · " + fmt.Sprintf(m.text("%d tracks", "%d canciones"), len(m.state.Queue))
	}
	return title
}

// searchTitle names the submitted query and its total, so the table never
// shows an unlabelled list of results.
func (m *playerModel) searchTitle() string {
	title := m.text("Search", "Búsqueda") + ": " + playerText(m.search.query)
	total := max(m.search.total, len(m.search.tracks))
	if total > 0 {
		title += " · " + fmt.Sprintf(m.text("%d tracks", "%d canciones"), total)
	}
	return title
}

type playerColumn struct {
	kind  int
	label string
	width int
}

const (
	playerColumnNumber = iota
	playerColumnTitle
	playerColumnArtist
	playerColumnDuration
)

// tableColumns drops whole columns instead of squeezing them, so no header or
// value ever overflows the region. Below the narrow breakpoint the table keeps
// only the number, the title and a short duration column.
func (m *playerModel) tableColumns(width int) []playerColumn {
	if width <= 0 {
		return nil
	}
	title, artist := m.text("Title", "Título"), m.text("Artist", "Artista")
	duration, short := m.text("Duration", "Duración"), m.text("Dur.", "Dur.")
	durationWidth, shortWidth := lipgloss.Width(duration), lipgloss.Width(short)
	switch {
	case width < 12:
		return []playerColumn{{kind: playerColumnTitle, label: title, width: width}}
	case width < playerShortTable:
		return []playerColumn{
			{kind: playerColumnNumber, label: "#", width: 2},
			{kind: playerColumnTitle, label: title, width: width - 3},
		}
	case width < playerNarrowWidth:
		return []playerColumn{
			{kind: playerColumnNumber, label: "#", width: 2},
			{kind: playerColumnTitle, label: title, width: width - 4 - shortWidth},
			{kind: playerColumnDuration, label: short, width: shortWidth},
		}
	default:
		rest := width - 5 - durationWidth
		return []playerColumn{
			{kind: playerColumnNumber, label: "#", width: 2},
			{kind: playerColumnTitle, label: title, width: rest / 2},
			{kind: playerColumnArtist, label: artist, width: rest - rest/2},
			{kind: playerColumnDuration, label: duration, width: durationWidth},
		}
	}
}

func (m *playerModel) mainRows(width int, styles playerStyles, room int) []playerRow {
	if width <= 0 {
		return nil
	}
	rows := []playerRow{{text: m.mainTitle(), style: styles.label}}
	return append(rows, m.tableZoneRows(width, styles, max(1, room-1))...)
}

// tableZoneRows son las filas interiores de la caja de la tabla: su encabezado,
// su propia regla y las pistas que quepan. El nombre de la lista vive en el
// borde de la caja, así que aquí no se repite.
func (m *playerModel) tableZoneRows(width int, styles playerStyles, room int) []playerRow {
	if width <= 0 || room <= 0 {
		return nil
	}
	rows := []playerRow{
		{text: m.tableHeader(width), style: playerLabel},
		{text: strings.Repeat("─", width), style: styles.muted},
	}
	return append(rows, m.tableRows(width, styles, max(0, room-2))...)
}

func (m *playerModel) tableHeader(width int) string {
	columns := m.tableColumns(width)
	cells := make([]string, len(columns))
	for i, column := range columns {
		cells[i] = playerPad(column.label, column.width)
	}
	return strings.Join(cells, " ")
}

// queueStateRow explica por qué la cola no tiene filas que listar: la misma
// frase en la tabla y en la caja de la cola.
func (m *playerModel) queueStateRow(styles playerStyles) (playerRow, bool) {
	switch {
	case !m.loaded:
		return playerRow{text: m.markLoading(), style: styles.muted}, true
	case !m.state.Connected:
		return playerRow{text: m.text("Queue unavailable", "Cola no disponible"), style: styles.muted}, true
	case len(m.state.Queue) == 0:
		return playerRow{text: m.markEmpty(), style: styles.muted}, true
	}
	return playerRow{}, false
}

func (m *playerModel) tableRows(width int, styles playerStyles, room int) []playerRow {
	if m.saveTo.phase != saveIdle {
		return m.saveRows(styles, room)
	}
	if m.focus == playerFocusCollection && !playerGuidedEligible(m.width, m.height) {
		return m.collectionMenuRows(styles, room)
	}
	if m.search.active {
		return m.searchTableRows(width, styles, room)
	}
	if m.collection.kind != 0 {
		return m.collectionRows(styles, room)
	}
	if m.library.open() {
		return m.libraryTableRows(width, styles, room)
	}
	return m.queueTableRows(width, styles, room)
}

func (m *playerModel) queueTableRows(width int, styles playerStyles, room int) []playerRow {
	if state, ok := m.queueStateRow(styles); ok {
		return []playerRow{state}
	}
	columns := m.tableColumns(width)
	start := max(0, m.tableSelected-room+1)
	rows := make([]playerRow, 0, room)
	for i := start; i < len(m.state.Queue) && len(rows) < room; i++ {
		rows = append(rows, m.tableRow(columns, i, i == m.tableSelected && !m.search.active, m.state.Queue[i], styles))
	}
	return rows
}

// libraryTableRows renders the open playlist, including its own states.
func (m *playerModel) libraryTableRows(width int, styles playerStyles, room int) []playerRow {
	library := m.library
	switch {
	case library.notice == libraryNoticeUnavailable:
		// La frase nombra `Enter` y no cabe en todas las cajas: se promueve como
		// cualquier otra frase de estado.
		return []playerRow{{text: m.markRestricted(), style: styles.failure, state: true}}
	case library.notice == libraryNoticeLoadFailed && len(library.tracks) == 0:
		return []playerRow{{text: m.markError(), style: styles.failure}}
	case !library.loadedTracks || (library.loadingTracks && len(library.tracks) == 0):
		return []playerRow{{text: m.markLoading(), style: styles.muted}}
	case len(library.tracks) == 0:
		return []playerRow{{text: m.markEmpty(), style: styles.muted}}
	}
	columns := m.tableColumns(width)
	start := max(0, library.tableSelected-room+1)
	rows := make([]playerRow, 0, room)
	for i := start; i < len(library.tracks) && len(rows) < room; i++ {
		track := library.tracks[i]
		rows = append(rows, m.tableRow(columns, i, i == library.tableSelected,
			playerTrack{Title: track.Name, Artist: track.Artist, DurationMS: track.DurationMS, URI: track.URI}, styles))
	}
	if len(rows) < room {
		switch {
		case library.loadingTracks:
			rows = append(rows, playerRow{text: m.markLoading(), style: styles.muted})
		case library.notice == libraryNoticeLoadFailed:
			rows = append(rows, playerRow{text: m.text("More tracks unavailable · <↓> to retry", "Faltan canciones · <↓> para reintentar"), style: styles.failure})
		}
	}
	return rows
}

// searchTableRows renders the results, including one shared localized row for
// each loading, empty, error and unauthorized state.
func (m *playerModel) searchTableRows(width int, styles playerStyles, room int) []playerRow {
	search := m.search
	switch {
	case m.library.source == nil:
		return []playerRow{{text: m.markUnauthorized(), style: styles.muted}}
	case search.loading && len(search.tracks) == 0:
		return []playerRow{{text: m.markLoading(), style: styles.muted}}
	case search.err != nil && len(search.tracks) == 0:
		return []playerRow{{text: m.markError(), style: styles.failure}}
	case search.loaded && len(search.tracks) == 0:
		return []playerRow{{text: m.markEmpty(), style: styles.muted}}
	}
	columns := m.tableColumns(width)
	start := max(0, search.cursor-room+1)
	rows := make([]playerRow, 0, room)
	for i := start; i < len(search.tracks) && len(rows) < room; i++ {
		track := search.tracks[i]
		rows = append(rows, m.tableRow(columns, i, i == search.cursor,
			playerTrack{Title: track.Name, Artist: track.Artist, DurationMS: track.DurationMS, URI: track.URI}, styles))
	}
	if len(rows) < room {
		switch {
		case search.loading:
			rows = append(rows, playerRow{text: m.markLoading(), style: styles.muted})
		case search.err != nil:
			rows = append(rows, playerRow{text: m.markError(), style: styles.failure})
		}
	}
	return rows
}

func (m *playerModel) tableRow(columns []playerColumn, index int, selected bool, track playerTrack, styles playerStyles) playerRow {
	if styles.guided != nil {
		width := len(columns) - 1
		for _, column := range columns {
			width += column.width
		}
		return m.guidedTrackRow(width, index, selected, track, styles)
	}
	number := fmt.Sprintf(" %d", index+1)
	if selected {
		number = fmt.Sprintf(">%d", index+1)
	}
	title := playerText(track.Title)
	if title == "" {
		title = m.text("Unknown track", "Pista desconocida")
	}
	duration := ""
	if track.DurationMS > 0 {
		duration = playerElapsed(track.DurationMS)
	}
	cells := make([]string, len(columns))
	for i, column := range columns {
		value := ""
		switch column.kind {
		case playerColumnNumber:
			value = number
		case playerColumnTitle:
			value = title
		case playerColumnArtist:
			value = playerText(track.Artist)
		case playerColumnDuration:
			value = duration
		}
		cells[i] = playerPad(value, column.width)
	}
	style := lipgloss.NewStyle()
	if selected && m.focus == playerFocusTable {
		style = styles.accent
	}
	return playerRow{text: strings.Join(cells, " "), style: style}
}

// shuffleWanted and repeatWanted prefer the value the human just asked for, so
// a toggle never sticks while Soloist's event is in flight or missing.
func (m *playerModel) shuffleWanted() bool {
	if m.wantShuffle != nil {
		return *m.wantShuffle
	}
	return m.state.Shuffle
}

func (m *playerModel) repeatWanted() string {
	if m.wantRepeat != "" {
		return m.wantRepeat
	}
	return m.state.Repeat
}

// reconcileModes drops an intent once Soloist reports it, and drops both when
// the session changes or disconnects, because the intent no longer applies.
func (m *playerModel) reconcileModes() {
	if !m.state.Connected || m.state.SessionID != m.modeSession {
		m.wantShuffle, m.wantRepeat = nil, ""
		m.modeSession = m.state.SessionID
		return
	}
	if m.wantShuffle != nil && m.state.OptionsKnown && m.state.Shuffle == *m.wantShuffle {
		m.wantShuffle = nil
	}
	if m.wantRepeat != "" && m.state.OptionsKnown && m.state.Repeat == m.wantRepeat {
		m.wantRepeat = ""
	}
}
