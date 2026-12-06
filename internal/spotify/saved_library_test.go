package spotify

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestSavedLibraryUsesFixedEndpoints(t *testing.T) {
	tests := []struct {
		name, path, parent, cursorKey, response, uri string
		kind                                         SavedLibraryKind
	}{
		{"tracks", "/v1/me/tracks", "", "offset", `{"items":[{"track":{"name":"Song","uri":"spotify:track:A"}}]}`, "spotify:track:A", SavedTracks},
		{"shows", "/v1/me/shows", "", "offset", `{"items":[{"show":{"name":"Show","uri":"spotify:show:A"}}]}`, "spotify:show:A", SavedShows},
		{"albums", "/v1/me/albums", "", "offset", `{"items":[{"album":{"name":"Album","uri":"spotify:album:A"}}]}`, "spotify:album:A", SavedAlbums},
		{"artists", "/v1/me/following", "", "after", `{"artists":{"items":[{"name":"Artist","uri":"spotify:artist:A"}],"next":"https://foreign.invalid/path?after=next"}}`, "spotify:artist:A", FollowedArtists},
		{"history", "/v1/me/player/recently-played", "", "before", `{"items":[{"track":{"name":"Song","uri":"spotify:track:A"}}]}`, "spotify:track:A", RecentlyPlayed},
		{"episodes", "/v1/shows/A/episodes", "spotify:show:A", "offset", `{"items":[{"name":"Episode","uri":"spotify:episode:A"}]}`, "spotify:episode:A", ShowEpisodes},
		{"artist albums", "/v1/artists/A/albums", "spotify:artist:A", "offset", `{"items":[{"name":"Album","uri":"spotify:album:A"}]}`, "spotify:album:A", ArtistAlbums},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := spotifyFixtureCatalog(func(req *http.Request) (*http.Response, error) {
				if req.URL.Host != "api.spotify.com" || req.URL.Path != tt.path || req.URL.Query().Get(tt.cursorKey) != "10" {
					t.Fatalf("unexpected URL: %s", req.URL)
				}
				return spotifyFixtureResponse(http.StatusOK, tt.response), nil
			})
			page, err := c.SavedLibrary(context.Background(), tt.kind, tt.parent, "10")
			if err != nil || len(page.Items) != 1 || page.Items[0].URI != tt.uri {
				t.Fatalf("page = %#v, error = %v", page, err)
			}
			if tt.kind == FollowedArtists && page.Next != "next" {
				t.Fatalf("artist cursor = %q", page.Next)
			}
		})
	}
}

func TestSavedLibraryReportsMissingAccess(t *testing.T) {
	c := spotifyFixtureCatalog(func(*http.Request) (*http.Response, error) {
		return spotifyFixtureResponse(http.StatusForbidden, ""), nil
	})
	_, err := c.SavedLibrary(context.Background(), SavedTracks, "", "")
	if !errors.Is(err, ErrLibraryReadScope) {
		t.Fatalf("error = %v, want ErrLibraryReadScope", err)
	}
}
