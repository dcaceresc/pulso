package spotify

import (
	"context"
	"errors"
	"net/url"
	"strconv"
)

var ErrLibraryReadScope = errors.New("Spotify authorization cannot read this library section")

type SavedLibraryKind uint8

const (
	SavedTracks SavedLibraryKind = iota + 1
	SavedShows
	FollowedArtists
	SavedAlbums
	RecentlyPlayed
	ShowEpisodes
	ArtistAlbums
)

type SavedLibraryPage struct {
	Items []Item
	Next  string
}

type savedLibraryItem struct {
	Name string `json:"name"`
	URI  string `json:"uri"`
}

type savedLibraryEntry struct {
	savedLibraryItem
	Track *spotifyTrack     `json:"track"`
	Show  *savedLibraryItem `json:"show"`
	Album *savedLibraryItem `json:"album"`
}

// SavedLibrary lee una sección usando una ruta local y el cursor de esa ruta.
func (c *Catalog) SavedLibrary(ctx context.Context, kind SavedLibraryKind, parent, cursor string) (SavedLibraryPage, error) {
	params := url.Values{"limit": {strconv.Itoa(CatalogPageSize)}}
	var path, nextParam, uriKind string
	switch kind {
	case SavedTracks:
		path, nextParam, uriKind = "/v1/me/tracks", "offset", "track"
	case SavedShows:
		path, nextParam, uriKind = "/v1/me/shows", "offset", "show"
	case SavedAlbums:
		path, nextParam, uriKind = "/v1/me/albums", "offset", "album"
	case FollowedArtists:
		path, nextParam, uriKind = "/v1/me/following", "after", "artist"
		params.Set("type", "artist")
	case RecentlyPlayed:
		path, nextParam, uriKind = "/v1/me/player/recently-played", "before", "track"
	case ShowEpisodes:
		id := spotifyURIID(parent, "show")
		if id == "" {
			return SavedLibraryPage{}, ErrSpotifyCatalog
		}
		path, nextParam, uriKind = "/v1/shows/"+id+"/episodes", "offset", "episode"
	case ArtistAlbums:
		id := spotifyURIID(parent, "artist")
		if id == "" {
			return SavedLibraryPage{}, ErrSpotifyCatalog
		}
		path, nextParam, uriKind = "/v1/artists/"+id+"/albums", "offset", "album"
	default:
		return SavedLibraryPage{}, ErrSpotifyCatalog
	}
	if cursor != "" {
		params.Set(nextParam, cursor)
	}
	var response struct {
		spotifyPage[savedLibraryEntry]
		Artists spotifyPage[savedLibraryEntry] `json:"artists"`
	}
	if err := c.requestWith(ctx, path+"?"+params.Encode(), &response, ErrLibraryReadScope); err != nil {
		return SavedLibraryPage{}, err
	}
	page := response.spotifyPage
	if kind == FollowedArtists {
		page = response.Artists
	}
	out := SavedLibraryPage{}
	for _, entry := range page.Items {
		if entry == nil {
			continue
		}
		switch kind {
		case SavedTracks, RecentlyPlayed:
			out.Items = appendSpotifyTrack(out.Items, entry.Track)
		default:
			item := &entry.savedLibraryItem
			if kind == SavedShows {
				item = entry.Show
			} else if kind == SavedAlbums {
				item = entry.Album
			}
			if item != nil && spotifyURIID(item.URI, uriKind) != "" {
				out.Items = append(out.Items, Item{Name: item.Name, URI: item.URI})
			}
		}
	}
	// La URL remota solo indica el cursor. Ninguna petición usa su host o ruta.
	if next, err := url.Parse(page.Next); err == nil && len(page.Items) != 0 {
		value := next.Query().Get(nextParam)
		if value != cursor && len(value) <= 64 && spotifyID.MatchString(value) {
			out.Next = value
		}
	}
	return out, nil
}
