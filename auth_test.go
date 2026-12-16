package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDeviceAuthError(t *testing.T) {
	tests := []struct {
		name     string
		clientID string
		body     string
		want     []string
		notWant  string
	}{
		{
			name:     "developer portal app",
			clientID: "portal-app",
			body:     `{"status":400,"error":"unauthorized_client","sub_status":1002,"error_description":"Client is not a Limited Input Device client"}`,
			want:     []string{"Client is not a Limited Input Device client", "Clear client_id in `cliamp setup tidal`"},
			notWant:  "revoked",
		},
		{
			name:     "revoked built-in client",
			clientID: fallbackClientID,
			body:     `{"error":"invalid_client","error_description":"Client not found"}`,
			want:     []string{"Client not found", "revoked the built-in client"},
			notWant:  "Clear client_id",
		},
		{
			name:     "error code without description",
			clientID: "portal-app",
			body:     `{"error":"unauthorized_client"}`,
			want:     []string{"failed: unauthorized_client."},
		},
		{
			name:     "no device code and no error",
			clientID: fallbackClientID,
			body:     `{}`,
			want:     []string{"no device code in the response"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var da deviceAuth
			if err := json.Unmarshal([]byte(tt.body), &da); err != nil {
				t.Fatal(err)
			}
			got := deviceAuthError(tt.clientID, da).Error()
			if !strings.HasPrefix(got, "tidal: device authorization failed: ") {
				t.Errorf("error %q lacks the device authorization prefix", got)
			}
			for _, w := range tt.want {
				if !strings.Contains(got, w) {
					t.Errorf("error %q does not contain %q", got, w)
				}
			}
			if tt.notWant != "" && strings.Contains(got, tt.notWant) {
				t.Errorf("error %q contains %q", got, tt.notWant)
			}
		})
	}
}
