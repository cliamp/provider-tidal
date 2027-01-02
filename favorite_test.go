package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/cliamp/provider-tidal/playlist"
)

func TestSetTrackFavorite(t *testing.T) {
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = append(got, r.Method+" "+r.URL.Path+" "+string(body))
	}))
	defer srv.Close()

	c := testClient(srv)
	p := &TidalProvider{client: c, trackCache: map[string][]playlist.Track{favoriteTracksID: nil}}
	track := playlist.Track{ProviderMeta: map[string]string{"tidal.id": "42"}}
	for _, favorite := range []bool{true, false} {
		if err := p.SetTrackFavorite(context.Background(), track, favorite); err != nil {
			t.Fatalf("SetTrackFavorite(%v): %v", favorite, err)
		}
	}

	base := "/users/" + c.user() + "/favorites/tracks"
	want := []string{"POST " + base + " trackIds=42", "DELETE " + base + "/42 "}
	if !slices.Equal(got, want) {
		t.Errorf("requests = %q, want %q", got, want)
	}
	if _, ok := p.trackCache[favoriteTracksID]; ok {
		t.Error("favorite tracks are still cached")
	}
}
