package ui

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"sync"

	tea "charm.land/bubbletea/v2"

	"github.com/dcaceresc/pulso/internal/spotify"
)

// librarySource is the paginated Spotify library the workspace reads. Offsets
// advance by the endpoint page size, regardless of filtered rows.
type librarySource interface {
	PlaylistPage(ctx context.Context, offset int) ([]libraryPlaylist, int, bool, error)
	// PlaylistItems reads one page of a browsed playlist with the snapshot of the
	// listing it came from, so a removal can name the version the person saw.
	PlaylistItems(ctx context.Context, uri string, offset int) (spotify.PlaylistItemsPage, error)
	SearchPage(ctx context.Context, query string, offset int) ([]libraryTrack, int, bool, error)
}

// librarySourceOf accepts the setup handoff only when the catalog can serve
// library pages; a typed nil catalog stays absent.
func librarySourceOf(api CatalogAPI) librarySource {
	if api == nil {
		return nil
	}
	source, ok := api.(librarySource)
	if !ok {
		return nil
	}
	if value := reflect.ValueOf(source); value.Kind() == reflect.Pointer && value.IsNil() {
		return nil
	}
	return source
}

type libraryNotice uint8

const (
	libraryNoticeNone libraryNotice = iota
	libraryNoticeLoadFailed
	libraryNoticeUnavailable
	libraryNoticeAuthFailed
	// libraryNoticeClientID means the wizard never stored a Spotify Client ID,
	// so the on-demand authorization cannot start.
	libraryNoticeClientID
)

// libraryPageMsg carries one completed page fetch, fenced by its generation.
type libraryPageMsg struct {
	generation   uint64
	playlists    []libraryPlaylist
	tracks       []libraryTrack
	offset       int
	total        int
	more         bool
	playlistPage bool
	err          error
}

// libraryAuthMsg reports the authorization URL and its eventual result.
type libraryAuthMsg struct {
	generation uint64
	url        string
	api        CatalogAPI
	done       bool
}

// libraryState guarda las páginas ya visibles. Las listas de la cuenta y las
// canciones de la lista abierta llevan generaciones independientes, para que
// navegar entre listas no cancele la carga de la barra lateral.
type libraryState struct {
	ctx       context.Context
	source    librarySource
	authorize func(context.Context, string, func(string)) (CatalogAPI, error)
	clientID  string

	playlists []libraryPlaylist
	tracks    []libraryTrack
	playlist  libraryPlaylist

	playlistTotal, trackTotal      int
	playlistMore, trackMore        bool
	playlistOffset, trackOffset    int
	sidebarSelected, tableSelected int

	loadingPlaylists, loadingTracks bool
	loadedPlaylists, loadedTracks   bool
	notice                          libraryNotice
	restricted                      bool
	err                             error
	authURL                         string

	work       context.Context
	cancel     context.CancelFunc
	authEvents <-chan libraryAuthMsg
	generation uint64
	started    bool

	playlistCancel     context.CancelFunc
	playlistGeneration uint64
	playlistErr        error
}

func newLibraryState(ctx context.Context, source librarySource, authorize func(context.Context, string, func(string)) (CatalogAPI, error), clientID string) *libraryState {
	return &libraryState{ctx: ctx, source: source, authorize: authorize, clientID: strings.TrimSpace(clientID)}
}

// open reports whether the table shows a playlist instead of the Soloist queue.
func (l *libraryState) open() bool {
	return l != nil && l.playlist.URI != ""
}

// canAuthorize reports whether the sidebar offers the one-line call to action.
func (l *libraryState) canAuthorize() bool {
	return l != nil && l.source == nil && l.authorize != nil
}

// authorizing reports whether the authorization flow owns the sidebar.
func (l *libraryState) authorizing() bool {
	return l != nil && l.source == nil && l.work != nil
}

// init loads the first playlist page when the setup handoff already supplied a
// library source.
func (l *libraryState) init() tea.Cmd {
	if l == nil || l.source == nil || l.started || l.ctx.Err() != nil {
		return nil
	}
	l.started = true
	return l.fetchPlaylists(0)
}

// stopWork cancela la autorización o la lectura de la lista abierta.
func (l *libraryState) stopWork() {
	if l.cancel != nil {
		l.cancel()
	}
	l.work, l.cancel, l.authEvents = nil, nil, nil
	l.generation++
	l.loadingTracks = false
}

func (l *libraryState) begin() (context.Context, uint64) {
	l.stopWork()
	l.work, l.cancel = context.WithCancel(l.ctx)
	return l.work, l.generation
}

func (l *libraryState) current(generation uint64) bool {
	return l.work != nil && l.generation == generation && l.ctx.Err() == nil
}

func (l *libraryState) fetchPlaylists(offset int) tea.Cmd {
	if l.source == nil || l.ctx.Err() != nil || l.loadingPlaylists {
		return nil
	}
	ctx, cancel := context.WithCancel(l.ctx)
	l.playlistCancel = cancel
	l.playlistGeneration++
	generation, source := l.playlistGeneration, l.source
	l.playlistErr, l.loadingPlaylists = nil, true
	return func() tea.Msg {
		if ctx.Err() != nil {
			return nil
		}
		playlists, total, more, err := source.PlaylistPage(ctx, offset)
		return libraryPageMsg{generation: generation, playlistPage: true, playlists: playlists, offset: offset, total: total, more: more, err: err}
	}
}

func (l *libraryState) fetchTracks(offset int) tea.Cmd {
	if l.source == nil || l.playlist.URI == "" || l.ctx.Err() != nil {
		return nil
	}
	ctx, generation := l.begin()
	source, uri := l.source, l.playlist.URI
	l.loadingTracks = true
	return func() tea.Msg {
		if ctx.Err() != nil {
			return nil
		}
		page, err := source.PlaylistItems(ctx, uri, offset)
		return libraryPageMsg{generation: generation, tracks: libraryTracksOf(page), offset: offset,
			total: page.Total, more: page.More, err: err}
	}
}

// libraryTracksOf entrega las filas con el snapshot de la lectura que las
// produjo: una retirada nombra esa versión de la lista y no adivina.
func libraryTracksOf(page spotify.PlaylistItemsPage) []libraryTrack {
	if len(page.Tracks) == 0 {
		return nil
	}
	tracks := make([]libraryTrack, 0, len(page.Tracks))
	for _, track := range page.Tracks {
		track.Snapshot = page.Snapshot
		tracks = append(tracks, track)
	}
	return tracks
}

// startAuth requests authorization and publishes the URL before the result.
func (l *libraryState) startAuth() tea.Cmd {
	if l.authorize == nil || l.source != nil || l.ctx.Err() != nil {
		return nil
	}
	// Without a remembered Client ID the browser flow cannot start; the
	// workspace explains how to finish the Spotify step instead.
	if l.clientID == "" {
		l.notice, l.authURL = libraryNoticeClientID, ""
		return nil
	}
	ctx, generation := l.begin()
	authorize, clientID := l.authorize, l.clientID
	l.notice, l.authURL = libraryNoticeNone, ""
	// One URL and one completion fit without blocking the OAuth callback.
	events := make(chan libraryAuthMsg, 2)
	l.authEvents = events
	return func() tea.Msg {
		if ctx.Err() != nil {
			return nil
		}
		go func() {
			var published sync.Once
			api, err := authorize(ctx, clientID, func(raw string) {
				if link := catalogBrowserURL(raw); link != "" && ctx.Err() == nil {
					published.Do(func() { events <- libraryAuthMsg{generation: generation, url: link} })
				}
			})
			if err != nil {
				api = nil
			}
			events <- libraryAuthMsg{generation: generation, api: api, done: true}
		}()
		return libraryAwaitAuth(ctx, events)()
	}
}

// libraryAwaitAuth reads the next authorization event without blocking the
// Bubble Tea program.
func libraryAwaitAuth(ctx context.Context, events <-chan libraryAuthMsg) tea.Cmd {
	return func() tea.Msg {
		select {
		case <-ctx.Done():
			return nil
		case msg := <-events:
			return msg
		}
	}
}

// update applies a fenced library reply and returns any follow-up request.
func (l *libraryState) update(msg tea.Msg) tea.Cmd {
	if l == nil {
		return nil
	}
	switch msg := msg.(type) {
	case libraryAuthMsg:
		if !l.current(msg.generation) {
			return nil
		}
		if !msg.done {
			l.authURL = msg.url
			return libraryAwaitAuth(l.work, l.authEvents)
		}
		l.stopWork()
		source := librarySourceOf(msg.api)
		if source == nil {
			l.notice = libraryNoticeAuthFailed
			return nil
		}
		l.source, l.authURL, l.notice, l.started = source, "", libraryNoticeNone, true
		return l.fetchPlaylists(0)
	case libraryPageMsg:
		if msg.playlistPage {
			if !l.loadingPlaylists || msg.generation != l.playlistGeneration || l.ctx.Err() != nil {
				return nil
			}
			l.playlistCancel()
			l.playlistCancel, l.loadingPlaylists = nil, false
			l.applyPlaylistPage(msg)
			if msg.err == nil && msg.more {
				return l.fetchPlaylists(l.playlistOffset)
			}
			return nil
		}
		if !l.current(msg.generation) {
			return nil
		}
		l.stopWork()
		l.applyTrackPage(msg)
		if msg.err == nil && msg.more {
			return l.fetchTracks(l.trackOffset)
		}
	}
	return nil
}

func (l *libraryState) applyPlaylistPage(msg libraryPageMsg) {
	if msg.err != nil {
		l.playlistErr = msg.err
		return
	}
	if msg.offset == 0 {
		l.playlists = nil
	}
	l.playlists = append(l.playlists, msg.playlists...)
	l.playlistTotal, l.playlistMore = msg.total, msg.more
	l.playlistOffset = msg.offset + spotify.PlaylistPageSize
	l.loadedPlaylists, l.playlistErr = true, nil
	l.sidebarSelected = playerIndex(l.sidebarSelected, len(l.playlists))
}

func (l *libraryState) applyTrackPage(msg libraryPageMsg) {
	if msg.err != nil {
		l.err = msg.err
		if msg.offset == 0 && errors.Is(msg.err, errPlaylistUnavailable) {
			l.restricted, l.notice = true, libraryNoticeUnavailable
		} else {
			l.notice = libraryNoticeLoadFailed
		}
		l.clamp()
		return
	}
	l.loadedTracks = true
	if msg.offset == 0 {
		l.tracks = nil
	}
	l.tracks = append(l.tracks, msg.tracks...)
	if msg.total > 0 {
		l.trackTotal = msg.total
	}
	l.trackMore = msg.more
	l.trackOffset = msg.offset + spotify.PlaylistPageSize
	l.notice, l.err, l.restricted = libraryNoticeNone, nil, false
	l.clamp()
}

// openPlaylist loads the first track page of the playlist under the cursor.
func (l *libraryState) openPlaylist() tea.Cmd {
	if l == nil || len(l.playlists) == 0 {
		return nil
	}
	l.stopWork()
	l.playlist = l.playlists[playerIndex(l.sidebarSelected, len(l.playlists))]
	l.tracks = nil
	l.trackTotal, l.trackMore = l.playlist.Total, false
	l.trackOffset, l.tableSelected = 0, 0
	l.loadedTracks, l.restricted = false, false
	l.notice, l.err, l.authURL = libraryNoticeNone, nil, ""
	return l.fetchTracks(0)
}

// moveSidebar moves the library cursor and pages in more playlists.
func (l *libraryState) moveSidebar(delta int) tea.Cmd {
	if l == nil || (len(l.playlists) == 0 && !l.playlistMore) {
		return nil
	}
	last := len(l.playlists) - 1
	if l.playlistMore {
		last++
	}
	l.sidebarSelected = min(max(0, l.sidebarSelected+delta), last)
	if l.sidebarSelected > len(l.playlists)-1 && l.playlistMore && !l.loadingPlaylists {
		return l.fetchPlaylists(l.playlistOffset)
	}
	return nil
}

// moveTracks moves the table cursor and pages in more tracks. A cursor that
// reaches the first unloaded row lands on it once its page arrives.
func (l *libraryState) moveTracks(delta int) tea.Cmd {
	if l == nil || !l.open() || (len(l.tracks) == 0 && !l.trackMore) {
		return nil
	}
	last := len(l.tracks) - 1
	if l.trackMore {
		last++
	}
	l.tableSelected = min(max(0, l.tableSelected+delta), last)
	if l.tableSelected > len(l.tracks)-1 && l.trackMore && !l.loadingTracks {
		return l.fetchTracks(l.trackOffset)
	}
	return nil
}

func (l *libraryState) clamp() {
	if l == nil {
		return
	}
	l.sidebarSelected = playerIndex(l.sidebarSelected, len(l.playlists))
	l.tableSelected = playerIndex(l.tableSelected, len(l.tracks))
}

// selectedPlaylist is the playlist under the sidebar cursor.
func (l *libraryState) selectedPlaylist() (libraryPlaylist, bool) {
	if l == nil || len(l.playlists) == 0 {
		return libraryPlaylist{}, false
	}
	return l.playlists[playerIndex(l.sidebarSelected, len(l.playlists))], true
}

// selectedTrack is the track under the table cursor.
// selectedTrackURI es la URI de la fila resaltada, vacía cuando no hay fila:
// Enter comprueba que haya algo que reproducir antes de arrancar la lista.
func (l *libraryState) selectedTrackURI() string {
	if track, ok := l.selectedTrack(); ok {
		return track.URI
	}
	return ""
}

func (l *libraryState) selectedTrack() (libraryTrack, bool) {
	if l == nil || l.tableSelected < 0 || l.tableSelected >= len(l.tracks) {
		return libraryTrack{}, false
	}
	return l.tracks[l.tableSelected], true
}
