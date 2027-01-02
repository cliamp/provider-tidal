package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUserMixesHidesVideoMixes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"rows":[{"modules":[{"type":"MIX_LIST","pagedList":{"items":[
			{"id":"a","title":"My Mix","mixType":"DISCOVERY_MIX"},
			{"id":"v","title":"My Video Mix","mixType":"VIDEO_DAILY_MIX"}]}}]}]}`)
	}))
	defer srv.Close()

	mixes, err := testClient(srv).userMixes(context.Background())
	if err != nil {
		t.Fatalf("userMixes: %v", err)
	}
	if len(mixes) != 1 || mixes[0].ID != "a" {
		t.Errorf("mixes = %+v, want only the track mix", mixes)
	}
}
