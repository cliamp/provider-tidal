package main

import "testing"

func TestTrackFromAPIArtist(t *testing.T) {
	for name, in := range map[string]apiTrack{
		"artist":  {ID: "1", Artist: apiArtist{ID: "7", Name: "A"}},
		"artists": {ID: "1", Artists: []apiArtist{{ID: "7", Name: "A"}, {ID: "8", Name: "B"}}},
	} {
		meta := trackFromAPI(in, nil).ProviderMeta
		if meta[metaArtistID] != "7" || meta[metaArtistName] != "A" {
			t.Errorf("%s: meta = %v, want artist 7 A", name, meta)
		}
	}
}
