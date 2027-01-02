// The host owns the configuration, credentials and playback engine.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"strings"

	"github.com/cliamp/provider-tidal/playlist"
	"github.com/cliamp/provider-tidal/provider"
	cliamp "github.com/cliamp/provider-tidal/sdk"
)

type settings map[string]string

func connect() (playlist.Provider, error) {
	c := settings{}
	if err := cliamp.Call("config", nil, &c); err != nil {
		return nil, err
	}
	if c == nil {
		c = settings{}
	}
	for _, k := range []string{"client_secret"} {
		var v string
		if err := cliamp.Call("credentials.get", map[string]string{"key": k}, &v); err != nil {
			return nil, err
		}
		if v != "" {
			c[k] = v
		}
	}
	return New(c["quality"], c["client_id"], c["client_secret"]), nil
}

func main() {}

var service playlist.Provider

func init() { cliamp.Handle = handle }

// Track metadata travels with the stable ID through the queue, history and favorites.
func rows(tracks []playlist.Track, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(tracks))
	for _, t := range tracks {
		path, id := t.Path, ""
		if strings.HasPrefix(path, TrackURIPrefix) {
			id = strings.TrimPrefix(path, TrackURIPrefix)
			path = ""
		}
		out = append(out, map[string]any{
			"title": t.Title, "artist": t.Artist, "album": t.Album, "genre": t.Genre,
			"year": t.Year, "track_number": t.TrackNumber, "duration": t.DurationSecs,
			"album_art_url": t.AlbumArtURL, "id": id, "path": path, "meta": t.ProviderMeta,
			"unplayable": t.Unplayable, "restricted": t.Restricted, "rating": t.UserRating, "favorite": t.Bookmark, "live": t.Realtime,
		})
	}
	return out, nil
}

func handle(method string, data json.RawMessage) (result any, err error) {
	defer func() {
		if errors.Is(err, playlist.ErrNeedsAuth) {
			err = errors.New("auth_required")
		}
	}()
	if method == "command.check" {
		return "tidal", nil
	}
	if method == "app.quit" {
		if v, ok := service.(provider.Closer); ok {
			v.Close()
		}
		return nil, nil
	}
	if service == nil {
		service, err = connect()
		if err != nil {
			return nil, err
		}
	}
	var a struct {
		ID, Name, Query, Sort, View, Stream, Code string
		Limit, Offset, Rating                     int
		Track                                     playlist.Track
		Tracks                                    []playlist.Track
		Favorite, Seekable                        bool
		Position, Elapsed, Duration               float64
	}
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, err
	}
	ctx := context.Background()
	p := service
	switch method {
	case "provider.playlists":
		return p.Playlists()
	case "provider.tracks":
		return rows(p.Tracks(a.ID))
	case "provider.search":
		return rows(p.(provider.Searcher).SearchTracks(ctx, a.Query, a.Limit))
	case "provider.related":
		return rows(p.(provider.Relater).RelatedTracks(ctx, a.Track, a.Limit))
	case "provider.favorite":
		return true, p.(interface {
			SetTrackFavorite(context.Context, playlist.Track, bool) error
		}).SetTrackFavorite(ctx, a.Track, a.Favorite)
	case "provider.artists":
		return p.(provider.ArtistBrowser).Artists()
	case "provider.artist_albums":
		return p.(provider.ArtistBrowser).ArtistAlbums(a.ID)
	case "provider.album_tracks":
		return rows(p.(provider.AlbumTrackLoader).AlbumTracks(a.ID))
	case "provider.albums":
		b := p.(provider.AlbumBrowser)
		if a.Sort == "name" || a.Sort == "" {
			a.Sort = b.DefaultAlbumSort()
		}
		return b.AlbumList(a.Sort, a.Offset, a.Limit)
	case "provider.refresh":
		p.(playlist.Refresher).Refresh()
		return true, nil
	case "provider.authenticate":
		return true, p.(playlist.Authenticator).Authenticate()
	case "provider.resolve":
		u, segs, err := p.(interface {
			ResolveSource(string) (string, []string, error)
		}).ResolveSource(TrackURIPrefix + a.ID)
		return map[string]any{"url": u, "segments": segs, "buffered": true}, err
	}
	return nil, fmt.Errorf("unsupported method %q", method)
}
