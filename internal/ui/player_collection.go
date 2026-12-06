package ui

import (
	"context"
	"errors"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/dcaceresc/pulso/internal/spotify"
)

type collectionSource interface {
	SavedLibrary(context.Context, spotify.SavedLibraryKind, string, string) (spotify.SavedLibraryPage, error)
}

type collectionSection struct {
	kind  spotify.SavedLibraryKind
	label string
}

type playerCollection struct {
	source     collectionSource
	section    spotify.SavedLibraryKind
	kind       spotify.SavedLibraryKind
	parent     spotify.Item
	items      []spotify.Item
	selected   int
	next       string
	err        error
	cancel     context.CancelFunc
	generation uint64
}

type collectionPageMsg struct {
	generation uint64
	page       spotify.SavedLibraryPage
	err        error
}

func (m *playerModel) collectionSections() []collectionSection {
	sections := []collectionSection{
		{0, m.text("Discover", "Descubrir")},
		{spotify.SavedTracks, m.text("Liked songs", "Canciones que me gustan")},
		{spotify.SavedShows, m.text("Podcasts", "Pódcasts")},
		{spotify.FollowedArtists, m.text("Followed artists", "Artistas que sigo")},
		{spotify.SavedAlbums, m.text("Albums", "Álbumes")},
		{spotify.RecentlyPlayed, m.text("Recently played", "Reproducidos recientemente")},
	}
	normalize := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u")
	sort.Slice(sections, func(i, j int) bool {
		return normalize.Replace(strings.ToLower(sections[i].label)) < normalize.Replace(strings.ToLower(sections[j].label))
	})
	return sections
}

func (m *playerModel) collectionMenuRows(styles playerStyles, room int) []playerRow {
	sections := m.collectionSections()
	rows := make([]playerRow, 0, len(sections))
	for i, section := range sections {
		style, marker := styles.muted, "  "
		if i == m.collectionCursor {
			marker = "› "
			if m.focus == playerFocusCollection {
				style = styles.accent
			}
		}
		rows = append(rows, playerRow{text: marker + section.label, style: style})
	}
	return playerLibraryViewport(rows, m.collectionCursor, room)
}

func (m *playerModel) activateCollection() tea.Cmd {
	section := m.collectionSections()[m.collectionCursor]
	if section.kind == 0 {
		return m.discoverTracks()
	}
	if m.collection.source == nil && m.library.canAuthorize() {
		return m.activatePlaylist()
	}
	m.search.close()
	if m.library.open() {
		m.library.closePlaylist()
	}
	m.focus = playerFocusTable
	m.clearCollection()
	m.collection.section, m.collection.kind = section.kind, section.kind
	return m.loadCollection("")
}

func (m *playerModel) clearCollection() {
	c := &m.collection
	if c.cancel != nil {
		c.cancel()
	}
	m.collection = playerCollection{source: c.source, generation: c.generation + 1}
}

func (m *playerModel) loadCollection(cursor string) tea.Cmd {
	c := &m.collection
	if c.source == nil || c.cancel != nil {
		return nil
	}
	ctx, cancel := context.WithCancel(m.ctx)
	c.cancel, c.err = cancel, nil
	c.generation++
	source, kind, parent, generation := c.source, c.kind, c.parent.URI, c.generation
	return func() tea.Msg {
		page, err := source.SavedLibrary(ctx, kind, parent, cursor)
		return collectionPageMsg{generation, page, err}
	}
}

func (m *playerModel) updateCollection(msg collectionPageMsg) {
	c := &m.collection
	if c.generation != msg.generation || c.cancel == nil {
		return
	}
	c.cancel()
	c.cancel, c.err = nil, msg.err
	if msg.err == nil {
		c.items = append(c.items, msg.page.Items...)
		c.next = msg.page.Next
	}
}

func (m *playerModel) activateCollectionItem() tea.Cmd {
	c := &m.collection
	if c.selected == len(c.items) && c.next != "" {
		return m.loadCollection(c.next)
	}
	if len(c.items) == 0 && c.err != nil {
		if errors.Is(c.err, spotify.ErrLibraryReadScope) {
			return nil
		}
		return m.loadCollection("")
	}
	if c.selected >= len(c.items) {
		return nil
	}
	item := c.items[c.selected]
	switch c.kind {
	case spotify.SavedShows, spotify.FollowedArtists:
		kind := spotify.ShowEpisodes
		if c.kind == spotify.FollowedArtists {
			kind = spotify.ArtistAlbums
		}
		section := c.section
		m.clearCollection()
		c.kind, c.section, c.parent = kind, section, item
		return m.loadCollection("")
	default:
		m.playURI(item.URI)
		return nil
	}
}

func (m *playerModel) collectionTitle() string {
	if m.collection.parent.Name != "" {
		return playerText(m.collection.parent.Name)
	}
	for _, section := range m.collectionSections() {
		if section.kind == m.collection.section {
			return section.label
		}
	}
	return ""
}

func (m *playerModel) collectionRows(styles playerStyles, room int) []playerRow {
	c := &m.collection
	rows := make([]playerRow, 0, len(c.items)+1)
	for i, item := range c.items {
		style := styles.muted
		if i == c.selected && m.focus == playerFocusTable {
			style = styles.accent
		}
		text := playerText(item.Name)
		if detail := playerText(item.Detail); detail != "" {
			text += " · " + detail
		}
		rows = append(rows, playerRow{text: text, style: style})
	}
	switch {
	case c.cancel != nil:
		rows = append(rows, playerRow{text: m.text("Loading…", "Cargando…")})
	case errors.Is(c.err, spotify.ErrLibraryReadScope):
		rows = append(rows, playerRow{text: m.text("Spotify denied access to this section", "Spotify denegó el acceso a esta sección")})
	case c.err != nil:
		rows = append(rows, playerRow{text: m.text("Unavailable · Enter: retry", "No disponible · Enter: reintentar")})
	case c.source == nil:
		rows = append(rows, playerRow{text: m.text("Spotify library unavailable", "Biblioteca de Spotify no disponible")})
	case c.next != "":
		style := styles.muted
		if c.selected == len(c.items) && m.focus == playerFocusTable {
			style = styles.accent
		}
		rows = append(rows, playerRow{text: m.text("Enter: load more", "Enter: cargar más"), style: style})
	case len(c.items) == 0:
		rows = append(rows, playerRow{text: m.text("No items", "Sin elementos")})
	}
	return playerLibraryViewport(rows, c.selected, room)
}
