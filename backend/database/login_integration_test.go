//go:build integration

package database

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Fozzyack/m/internal/api"
	"github.com/Fozzyack/m/internal/models"
	"github.com/Fozzyack/m/internal/router/middleware"
	"github.com/Fozzyack/m/internal/seed"
	"github.com/Fozzyack/m/internal/store"
)

func TestIntegrationSeedLoginAndCheckSession(t *testing.T) {
	db := integrationDB(t)
	if _, err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	users := store.NewUserStore(db)
	user, err := seed.SeedUser(t.Context(), users, "Test Member", "member@example.com", "password123")
	if err != nil {
		t.Fatal(err)
	}
	sessions := store.NewSessionStore(db)
	auth := api.NewAuthHandler(users, sessions)
	login := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		auth.Login(w, req)
		return w
	}
	bad := login(`{"email":"member@example.com","password":"wrong"}`)
	if bad.Code != http.StatusUnauthorized || bad.Header().Get("Set-Cookie") != "" {
		t.Fatalf("expected 401 without a session cookie, got %d", bad.Code)
	}

	// The profile includes name and role, but neither is a login credential.
	w := login(`{"email":"MEMBER@example.com","password":"password123"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("login returned %d", w.Code)
	}
	var got models.User
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.ID != user.ID || got.Name != "Test Member" || got.Email != user.Email || got.Role != "member" {
		t.Fatal("login did not return the seeded member")
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "__Host-session" || !cookies[0].HttpOnly || !cookies[0].Secure {
		t.Fatal("login did not issue a secure session cookie")
	}
	req := httptest.NewRequest(http.MethodGet, "/api/session", nil)
	req.AddCookie(cookies[0])
	w = httptest.NewRecorder()
	middleware.RequireSession(sessions)(http.HandlerFunc(auth.CheckSession)).ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("session lookup after login returned %d", w.Code)
	}
}
