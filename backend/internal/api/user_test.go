package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Fozzyack/m/internal/helper"
	"github.com/Fozzyack/m/internal/models"
	"github.com/Fozzyack/m/internal/router/middleware"
	"github.com/Fozzyack/m/internal/store"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type accountTestUsers struct {
	store.UserStore
	create func(string, string, string) (*models.User, error)
	get    func(string) (*models.User, error)
	update func(string, string, string, string) (*models.User, error)
}

func (s accountTestUsers) CreateUser(_ context.Context, name, email, hash string) (*models.User, error) {
	return s.create(name, email, hash)
}

func (s accountTestUsers) GetUserByID(_ context.Context, id string) (*models.User, error) {
	return s.get(id)
}

func (s accountTestUsers) UpdateUser(_ context.Context, id string, name, email, hash string) (*models.User, error) {
	return s.update(id, name, email, hash)
}

type accountTestSessions struct {
	store.SessionStore
	lookup func(string) (*models.Session, error)
}

func (s accountTestSessions) GetSessionByTokenHash(_ context.Context, hash string) (*models.Session, error) {
	return s.lookup(hash)
}

func TestCreateUser(t *testing.T) {
	const password = "a long password"
	for _, tc := range []struct {
		name, body string
		status     int
		writeErr   error
	}{
		{"success", `{"name":" Test Member ","email":" member@example.com ","password":"a long password"}`, http.StatusCreated, nil},
		{"duplicate email", `{"name":"Test Member","email":"member@example.com","password":"a long password"}`, http.StatusConflict, duplicateEmailError()},
		{"invalid email", `{"name":"Test Member","email":"no-at-sign","password":"a long password"}`, http.StatusBadRequest, nil},
		{"short password", `{"name":"Test Member","email":"member@example.com","password":"short"}`, http.StatusBadRequest, nil},
		{"blank name", `{"name":"  ","email":"member@example.com","password":"a long password"}`, http.StatusBadRequest, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var savedHash string
			users := accountTestUsers{create: func(name, email, hash string) (*models.User, error) {
				if tc.status == http.StatusBadRequest {
					t.Fatal("invalid request reached the user store")
				}
				if name != "Test Member" || email != "member@example.com" || bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
					t.Fatal("expected trimmed name, email, and bcrypt hash")
				}
				savedHash = hash
				return &models.User{ID: "08a5037e-a1d3-4f65-b5be-f9478e2b9ca2", Name: name, Email: email, PasswordHash: hash}, tc.writeErr
			}}
			w := accountRequest(NewAuthHandler(users, nil).CreateUser, http.MethodPost, "/api/users", tc.body, "")
			if w.Code != tc.status {
				t.Fatalf("status = %d; want %d: %s", w.Code, tc.status, w.Body)
			}
			if tc.status == http.StatusCreated {
				assertPublicUser(t, w, "Test Member", "member@example.com", savedHash)
			}
		})
	}
}

func TestUpdateUser(t *testing.T) {
	const valid = `{"name":"Updated Member","email":"updated@example.com","password":"new long password","current_password":"current password"}`
	currentHash, err := bcrypt.GenerateFromPassword([]byte("current password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, body, token string
		status            int
		writeErr          error
	}{
		{"success", valid, "valid-token", http.StatusOK, nil},
		{"no cookie", valid, "", http.StatusUnauthorized, nil},
		{"expired or unknown token", valid, "invalid-token", http.StatusUnauthorized, nil},
		{"wrong current password", strings.Replace(valid, `"current password"`, `"wrong password"`, 1), "valid-token", http.StatusForbidden, nil},
		{"missing current password", strings.Replace(valid, `,"current_password":"current password"`, "", 1), "valid-token", http.StatusBadRequest, nil},
		{"short replacement password", strings.Replace(valid, `"new long password"`, `"short"`, 1), "valid-token", http.StatusBadRequest, nil},
		{"unsupported user ID", strings.Replace(valid, `{`, `{"id":99,`, 1), "valid-token", http.StatusBadRequest, nil},
		{"cannot assign role", strings.Replace(valid, `{`, `{"role":"organizer",`, 1), "valid-token", http.StatusBadRequest, nil},
		{"duplicate email", valid, "valid-token", http.StatusConflict, duplicateEmailError()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var savedHash string
			users := accountTestUsers{
				get: func(id string) (*models.User, error) {
					if tc.token != "valid-token" || id != "08a5037e-a1d3-4f65-b5be-f9478e2b9ca2" {
						t.Fatal("lookup must use the authenticated session's user ID")
					}
					return &models.User{ID: id, PasswordHash: string(currentHash)}, nil
				},
				update: func(id string, name, email, hash string) (*models.User, error) {
					if tc.status != http.StatusOK && tc.status != http.StatusConflict {
						t.Fatal("rejected request reached the user update")
					}
					if id != "08a5037e-a1d3-4f65-b5be-f9478e2b9ca2" || name != "Updated Member" || email != "updated@example.com" || bcrypt.CompareHashAndPassword([]byte(hash), []byte("new long password")) != nil {
						t.Fatal("expected the session's user ID, new name and email, and bcrypt hash")
					}
					savedHash = hash
					return &models.User{ID: id, Name: name, Email: email, PasswordHash: hash}, tc.writeErr
				},
			}
			sessions := accountTestSessions{lookup: func(hash string) (*models.Session, error) {
				if tc.token == "" || hash != helper.HashToken(tc.token) {
					t.Fatal("lookup must use the hash of the supplied cookie token")
				}
				if tc.token != "valid-token" {
					return nil, fmt.Errorf("lookup: %w", sql.ErrNoRows)
				}
				return &models.Session{UserID: "08a5037e-a1d3-4f65-b5be-f9478e2b9ca2"}, nil
			}}
			handler := middleware.RequireSession(sessions)(http.HandlerFunc(NewAuthHandler(users, sessions).UpdateUser))
			w := accountRequest(handler.ServeHTTP, http.MethodPut, "/api/users/me", tc.body, tc.token)
			if w.Code != tc.status {
				t.Fatalf("status = %d; want %d: %s", w.Code, tc.status, w.Body)
			}
			if tc.status == http.StatusOK {
				assertPublicUser(t, w, "Updated Member", "updated@example.com", savedHash)
			}
		})
	}
}

func accountRequest(handler http.HandlerFunc, method, path, body, token string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	if token != "" {
		r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	}
	w := httptest.NewRecorder()
	handler(w, r)
	return w
}

func assertPublicUser(t *testing.T, w *httptest.ResponseRecorder, name, email, hash string) {
	t.Helper()
	var response models.User
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.ID != "08a5037e-a1d3-4f65-b5be-f9478e2b9ca2" || response.Name != name || response.Email != email {
		t.Fatalf("expected the saved user as JSON: %v", err)
	}
	if hash == "" || strings.Contains(w.Body.String(), hash) || strings.Contains(w.Body.String(), "password_hash") {
		t.Fatal("password hash was missing from the store or leaked in the response")
	}
}

func duplicateEmailError() error {
	return fmt.Errorf("user store: %w", &pgconn.PgError{Code: "23505", ConstraintName: "users_email_unique"})
}
