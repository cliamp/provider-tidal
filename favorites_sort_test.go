package main

import "testing"

func TestFavoritesOrder(t *testing.T) {
	for sort, want := range map[string]string{
		"":        "order=DATE&orderDirection=DESC",
		"oldest":  "order=DATE&orderDirection=ASC",
		" Title ": "order=NAME&orderDirection=ASC",
		"artist":  "order=ARTIST&orderDirection=ASC",
		"album":   "order=ALBUM&orderDirection=ASC",
		"unknown": "order=DATE&orderDirection=DESC",
	} {
		if got := favoritesOrder(sort).Encode(); got != want {
			t.Errorf("favoritesOrder(%q) = %q, want %q", sort, got, want)
		}
	}
}
