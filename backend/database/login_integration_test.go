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

	profileRequest := func(method, body string, handler http.HandlerFunc) models.User {
		t.Helper()
		req := httptest.NewRequest(method, "/api/users/me", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(cookies[0])
		w := httptest.NewRecorder()
		middleware.RequireSession(sessions)(handler).ServeHTTP(w, req)
		if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s /api/users/me returned %d, Cache-Control %q: %s", method, w.Code, w.Header().Get("Cache-Control"), w.Body)
		}
		var got models.User
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.ID != user.ID || got.Role != user.Role || !got.CreatedAt.Equal(user.CreatedAt) || strings.Contains(w.Body.String(), user.PasswordHash) {
			t.Fatal("profile must return the signed-in user with unchanged metadata and no password hash")
		}
		return got
	}

	if got := profileRequest(http.MethodGet, "", auth.GetCurrentUser); got.Name != user.Name || got.Email != user.Email {
		t.Fatal("profile did not return the seeded name and email")
	}
	const update = `{"name":"Updated Member","email":"updated@example.com","current_password":"password123"}`
	if got := profileRequest(http.MethodPut, update, auth.UpdateUser); got.Name != "Updated Member" || got.Email != "updated@example.com" {
		t.Fatal("profile update did not return the new name and email")
	}
	if got := profileRequest(http.MethodGet, "", auth.GetCurrentUser); got.Name != "Updated Member" || got.Email != "updated@example.com" {
		t.Fatal("profile update did not persist")
	}
	if w := login(`{"email":"updated@example.com","password":"password123"}`); w.Code != http.StatusOK {
		t.Fatalf("profile-only update should preserve the password; login returned %d", w.Code)
	}
}
