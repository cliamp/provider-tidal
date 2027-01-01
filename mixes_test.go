package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cliamp/provider-tidal/playlist"
	"github.com/cliamp/provider-tidal/provider"
)

func TestUserMixesParsesMixListAndHandlesEmpty(t *testing.T) {
	tests := []struct {
		name      string
		payload   string
		wantIDs   []string
		wantNames []string
	}{
		{
			name: "extracts mixes from MIX_LIST and deduplicates",
			payload: `{
				"rows": [
					{"modules": [
						{"type": "TEXT_BLOCK"},
						{"type": "MIX_LIST", "pagedList": {"items": [
							{"id": "mix-1", "title": "My Daily Discovery", "subTitle": "Fresh tracks"},
							{"id": "mix-2", "title": "", "subTitle": "Chill Vibes"},
							{"id": "mix-1", "title": "Duplicate"},
							{"id": "", "title": "Missing ID"}
						]}}
					]}
				]
			}`,
			wantIDs:   []string{"mix-1", "mix-2"},
			wantNames: []string{"My Daily Discovery", ""},
		},
		{
			name:    "account with no mixes returns TEXT_BLOCK",
			payload: `{"rows": [{"modules": [{"type": "TEXT_BLOCK"}]}]}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/pages/my_collection_my_mixes" {
					t.Errorf("path = %q", r.URL.Path)
				}
				if got := r.URL.Query().Get("deviceType"); got != "BROWSER" {
					t.Errorf("deviceType = %q, want BROWSER", got)
				}
				_, _ = w.Write([]byte(tc.payload))
			}))
			defer srv.Close()

			mixes, err := testClient(srv).userMixes(context.Background())
			if err != nil {
				t.Fatalf("userMixes() error = %v", err)
			}
			if len(mixes) != len(tc.wantIDs) {
				t.Fatalf("len(mixes) = %d, want %d: %+v", len(mixes), len(tc.wantIDs), mixes)
			}
			for i, wantID := range tc.wantIDs {
				if mixes[i].ID != wantID {
					t.Errorf("mixes[%d].ID = %q, want %q", i, mixes[i].ID, wantID)
				}
				if mixes[i].Title != tc.wantNames[i] {
					t.Errorf("mixes[%d].Title = %q, want %q", i, mixes[i].Title, tc.wantNames[i])
				}
			}
		})
	}
}

func TestPlaylistsIncludesMixesAndDegradesGracefully(t *testing.T) {
	t.Run("lists mixes under Mixes section and loads mix tracks", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/users/42/playlistsAndFavoritePlaylists":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"items": []map[string]any{
						{"playlist": map[string]any{"uuid": "pl-1", "title": "Roadtrip", "numberOfTracks": 10}},
					},
					"totalNumberOfItems": 1,
				})
			case "/pages/my_collection_my_mixes":
				_, _ = w.Write([]byte(`{"rows":[{"modules":[{"type":"MIX_LIST","pagedList":{"items":[
					{"id":"m1","title":"My Mix 1"},
					{"id":"m2","title":"","subTitle":"Daily Mix"}
				]}}]}]}`))
			case "/mixes/m1/items":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"items": []map[string]any{
						{"type": "track", "item": map[string]any{"id": 101, "title": "Song A", "duration": 180, "allowStreaming": true, "streamReady": true, "artist": map[string]any{"name": "Artist A"}}},
						{"type": "video", "item": map[string]any{"id": 102, "title": "Music Video", "duration": 200}},
						{"type": "track", "item": map[string]any{"id": 103, "title": "Song B", "duration": 210, "allowStreaming": true, "streamReady": true, "artist": map[string]any{"name": "Artist B"}}},
					},
					"totalNumberOfItems": 3,
				})
			default:
				http.NotFound(w, r)
			}
		}))
		defer srv.Close()

		p := New("lossless", "id", "secret")
		p.client = testClient(srv)

		lists, err := p.Playlists()
		if err != nil {
			t.Fatalf("Playlists() error = %v", err)
		}
		if len(lists) != 4 {
			t.Fatalf("len(lists) = %d, want 4: %+v", len(lists), lists)
		}
		if lists[1].ID != "mix/m1" || lists[1].Name != "My Mix 1" || lists[1].Section != "Mixes" {
			t.Errorf("lists[1] = %+v", lists[1])
		}
		if lists[2].ID != "mix/m2" || lists[2].Name != "Daily Mix" || lists[2].Section != "Mixes" {
			t.Errorf("lists[2] = %+v", lists[2])
		}
		if lists[3].ID != "pl-1" || lists[3].Section != "Your playlists" {
			t.Errorf("lists[3] = %+v", lists[3])
		}

		tracks, err := p.Tracks("mix/m1")
		if err != nil {
			t.Fatalf("Tracks(mix/m1) error = %v", err)
		}
		if len(tracks) != 2 || tracks[0].Path != "tidal://track/101" || tracks[1].Path != "tidal://track/103" {
			t.Fatalf("mix tracks = %+v, want only the 2 track items", tracks)
		}
	})

	t.Run("mixes endpoint failure does not hide playlists", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/users/42/playlistsAndFavoritePlaylists":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"items":              []map[string]any{{"playlist": map[string]any{"uuid": "pl-1", "title": "Roadtrip"}}},
					"totalNumberOfItems": 1,
				})
			case "/pages/my_collection_my_mixes":
				w.WriteHeader(http.StatusNotFound)
			default:
				http.NotFound(w, r)
			}
		}))
		defer srv.Close()

		p := New("lossless", "id", "secret")
		p.client = testClient(srv)

		lists, err := p.Playlists()
		if err != nil {
			t.Fatalf("Playlists() error = %v, want graceful fallback", err)
		}
		if len(lists) != 2 || lists[1].ID != "pl-1" {
			t.Fatalf("lists = %+v", lists)
		}
	})
}

func TestTrackRadioRelatedTracks(t *testing.T) {
	p := New("lossless", "id", "secret")

	// CanRelate checks all valid Tidal track representations without network access.
	canTests := []struct {
		name  string
		track playlist.Track
		want  bool
	}{
		{"metadata", playlist.Track{ProviderMeta: map[string]string{provider.MetaTidalID: "123"}}, true},
		{"tidal uri", playlist.Track{Path: "tidal://track/123"}, true},
		{"plugin uri", playlist.Track{Path: "plugin://tidal/123"}, true},
		{"invalid path traversal", playlist.Track{Path: "plugin://tidal/123%2F456"}, false},
		{"other provider", playlist.Track{Path: "spotify:track:abc"}, false},
	}
	for _, tc := range canTests {
		t.Run(tc.name, func(t *testing.T) {
			if got := p.CanRelate(tc.track); got != tc.want {
				t.Errorf("CanRelate(%+v) = %v, want %v", tc.track, got, tc.want)
			}
		})
	}

	// Non-positive limit and unrelated tracks return nothing without calling the API.
	if got, err := p.RelatedTracks(context.Background(), playlist.Track{Path: "tidal://track/100"}, 0); err != nil || len(got) != 0 {
		t.Fatalf("limit 0: got %v, %v", got, err)
	}
	if got, err := p.RelatedTracks(context.Background(), playlist.Track{Path: "https://example.org/a.mp3"}, 5); err != nil || len(got) != 0 {
		t.Fatalf("unrelated: got %v, %v", got, err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/tracks/100/radio" {
			t.Errorf("path = %q, want /tracks/100/radio", r.URL.Path)
		}
		if got := r.URL.Query().Get("limit"); got != "3" {
			t.Errorf("limit = %q, want 3 (limit+1 to allow skipping seed)", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"items": []map[string]any{
				{"id": 100, "title": "Seed Track", "duration": 180, "allowStreaming": true, "streamReady": true},
				{"id": 200, "title": "Related 1", "duration": 190, "allowStreaming": true, "streamReady": true, "artist": map[string]any{"name": "A"}},
				{"id": 200, "title": "Related 1 Dup", "duration": 190, "allowStreaming": true, "streamReady": true},
				{"id": 300, "title": "Related 2", "duration": 200, "allowStreaming": true, "streamReady": true, "artist": map[string]any{"name": "B"}},
				{"id": 400, "title": "Related 3", "duration": 210, "allowStreaming": true, "streamReady": true},
			},
			"totalNumberOfItems": 5,
		})
	}))
	defer srv.Close()
	p.client = testClient(srv)

	tracks, err := p.RelatedTracks(context.Background(), playlist.Track{Path: "plugin://tidal/100"}, 2)
	if err != nil {
		t.Fatalf("RelatedTracks() error = %v", err)
	}
	if len(tracks) != 2 || tracks[0].Path != "tidal://track/200" || tracks[1].Path != "tidal://track/300" {
		t.Fatalf("RelatedTracks() = %+v, want tracks 200 and 300 without seed 100", tracks)
	}
}
