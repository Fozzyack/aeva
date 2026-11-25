package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSensitiveHashesAreExcludedFromJSON(t *testing.T) {
	for name, model := range map[string]any{
		"user":    User{ID: "15840cea-64ca-4a7d-a1bd-ff28d8442df8", Email: "member@example.com", PasswordHash: "secret-password-hash"},
		"session": Session{ID: "15840cea-64ca-4a7d-a1bd-ff28d8442df8", UserID: "15840cea-64ca-4a7d-a1bd-ff28d8442df8", TokenHash: "secret-token-hash"},
	} {
		t.Run(name, func(t *testing.T) {
			data, err := json.Marshal(model)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(data), "hash") || strings.Contains(string(data), "secret") {
				t.Fatalf("JSON exposes a sensitive hash: %s", data)
			}
		})
	}
}
