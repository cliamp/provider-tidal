package provider

import (
	"context"

	"github.com/cliamp/provider-tidal/playlist"
)

type BrowseMode uint8

// Searcher is implemented by providers that support searching for tracks.
type Searcher interface {
	SearchTracks(ctx context.Context, query string, limit int) ([]playlist.Track, error)
}

// Relater is implemented by providers that can return songs related to a seed
// track (for example Tidal Track Radio).
type Relater interface {
	CanRelate(track playlist.Track) bool
	RelatedTracks(ctx context.Context, seed playlist.Track, n int) ([]playlist.Track, error)
}

// ArtistBrowser is implemented by providers that support listing artists
// and their albums.
type ArtistBrowser interface {
	Artists() ([]ArtistInfo, error)
	ArtistAlbums(artistID string) ([]AlbumInfo, error)
}

const (
	BrowseAlbums BrowseMode = iota + 1
	BrowseArtists
	BrowseArtistAlbums
	BrowseGenres
)

// BrowseEntry is a provider-pane shortcut into the hierarchical browser.
type BrowseEntry struct {
	ID      string
	Name    string
	Section string
	Mode    BrowseMode
	// AfterID places this entry group immediately after a provider list item.
	// AfterSection is used as a fallback when the item is absent.
	AfterID string
	// AfterSection places this entry group after the last provider list in the
	// named section. If that section is absent and Section == AfterSection, the
	// entry is omitted rather than creating a section with no provider content.
	// Other entries with a missing anchor remain at the top.
	AfterSection string
	// OpenInPlaylist makes the route's final track result replace the main
	// playlist and close the browser instead of opening its track screen.
	OpenInPlaylist bool
}

// BrowseEntryProvider is implemented by providers that want their principal
// hierarchical browse routes advertised in the provider playlist pane.
type BrowseEntryProvider interface {
	BrowseEntries() []BrowseEntry
}

// AlbumBrowser is implemented by providers that support paginated album
// listing with configurable sort order.
type AlbumBrowser interface {
	AlbumList(sortType string, offset, size int) ([]AlbumInfo, error)
	AlbumSortTypes() []SortType
	DefaultAlbumSort() string
}

// AlbumTrackLoader is implemented by providers that can return the tracks
// of a specific album (as opposed to a playlist).
type AlbumTrackLoader interface {
	AlbumTracks(albumID string) ([]playlist.Track, error)
}

// Closer is implemented by providers that hold resources (sessions,
// connections) that should be released on shutdown.
type Closer interface {
	Close()
}
