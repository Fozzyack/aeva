package api

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Fozzyack/m/internal/helper"
	"github.com/Fozzyack/m/internal/models"
	"github.com/Fozzyack/m/internal/router/middleware"
	"github.com/Fozzyack/m/internal/store"
	"golang.org/x/crypto/bcrypt"
)

type loginUsers struct {
	store.UserStore
	get func(context.Context, string) (*models.User, error)
}

func (s loginUsers) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	return s.get(ctx, email)
}

type loginSessions struct {
	store.SessionStore
	create func(context.Context, string, string, time.Time) (*models.Session, error)
}

func (s loginSessions) CreateSession(ctx context.Context, id string, hash string, expires time.Time) (*models.Session, error) {
	return s.create(ctx, id, hash, expires)
}

type sessionLookup struct {
	store.SessionStore
	lookup func(string) (*models.Session, error)
}

func (s sessionLookup) GetSessionByTokenHash(_ context.Context, hash string) (*models.Session, error) {
	return s.lookup(hash)
}

func TestCheckSession(t *testing.T) {
	for _, tc := range []struct {
		name, token string
		err         error
		want        int
	}{
		{"missing cookie", "", nil, http.StatusUnauthorized},
		{"active", "token", nil, http.StatusNoContent},
		{"expired or unknown", "token", sql.ErrNoRows, http.StatusUnauthorized},
		{"store unavailable", "token", errors.New("unavailable"), http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lookedUp := false
			sessions := sessionLookup{lookup: func(hash string) (*models.Session, error) {
				lookedUp = true
				if hash != helper.HashToken(tc.token) {
					t.Fatal("lookup did not use the token hash")
				}
				return &models.Session{}, tc.err
			}}
			r := httptest.NewRequest(http.MethodGet, "/api/session", nil)
			if tc.token != "" {
				r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: tc.token})
			}
			w := httptest.NewRecorder()
			handler := middleware.RequireSession(sessions)(http.HandlerFunc(NewAuthHandler(nil, sessions).CheckSession))
			handler.ServeHTTP(w, r)
			if w.Code != tc.want || lookedUp != (tc.token != "") || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("status=%d, lookedUp=%t, headers=%v", w.Code, lookedUp, w.Header())
			}
		})
	}
}

func TestLogin(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("correct password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	user := &models.User{ID: "08a5037e-a1d3-4f65-b5be-f9478e2b9ca2", Email: "member@example.com", PasswordHash: string(hash)}
	const valid = `{"email":" member@example.com ","password":"correct password"}`
	dbErr := errors.New("database unavailable")
	for _, tc := range []struct {
		name, body, contentType string
		lookupErr, sessionErr   error
		status                  int
		lookup, create          bool
	}{
		{name: "success", body: valid, status: 200, lookup: true, create: true},
		{name: "unknown user", body: valid, lookupErr: fmt.Errorf("lookup: %w", sql.ErrNoRows), status: 401, lookup: true},
		{name: "wrong password", body: `{"email":"member@example.com","password":"wrong"}`, status: 401, lookup: true},
		{name: "lookup failure", body: valid, lookupErr: dbErr, status: 500, lookup: true},
		{name: "session failure", body: valid, sessionErr: dbErr, status: 500, lookup: true, create: true},
		{name: "missing password", body: `{"email":"member@example.com"}`, status: 400},
		{name: "too long password", body: `{"email":"member@example.com","password":"` + strings.Repeat("x", 73) + `"}`, status: 400},
		{name: "oversize body", body: valid + strings.Repeat(" ", 4096), status: 400},
		{name: "trailing JSON", body: valid + ` {}`, status: 400},
		{name: "wrong content type", body: valid, contentType: "text/plain", status: 415},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lookedUp, created := false, false
			var savedHash string
			var savedExpiry time.Time
			users := loginUsers{get: func(_ context.Context, email string) (*models.User, error) {
				lookedUp = true
				if email != user.Email {
					t.Fatalf("unexpected lookup email: %q", email)
				}
				if tc.lookupErr != nil {
					return nil, tc.lookupErr
				}
				return user, nil
			}}
			sessions := loginSessions{create: func(_ context.Context, id string, hash string, expires time.Time) (*models.Session, error) {
				created = true
				if id != user.ID {
					t.Fatalf("session user ID = %s; want %s", id, user.ID)
				}
				if tc.sessionErr != nil {
					return nil, tc.sessionErr
				}
				savedHash, savedExpiry = hash, expires
				return &models.Session{UserID: id, TokenHash: hash, ExpiresAt: expires}, nil
			}}

			req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(tc.body))
			contentType := tc.contentType
			if contentType == "" {
				contentType = "application/json"
			}
			req.Header.Set("Content-Type", contentType)
			w := httptest.NewRecorder()
			NewAuthHandler(users, sessions).Login(w, req)
			if w.Code != tc.status || lookedUp != tc.lookup || created != tc.create {
				t.Fatalf("status = %d, lookup = %t, create = %t", w.Code, lookedUp, created)
			}
			if w.Header().Get("Content-Type") != "application/json" || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("expected JSON with caching disabled")
			}
			if tc.status == http.StatusUnauthorized && w.Body.String() != "{\"msg\":\"invalid email or password\"}\n" {
				t.Fatal("expected a generic credential error")
			}
			if tc.status == http.StatusInternalServerError && strings.Contains(w.Body.String(), dbErr.Error()) {
				t.Fatal("response exposes a database error")
			}
			res := w.Result()
			defer res.Body.Close()
			cookies := res.Cookies()
			if tc.status != http.StatusOK {
				if len(cookies) != 0 {
					t.Fatal("failed login set a session cookie")
				}
				return
			}
			if len(cookies) != 1 {
				t.Fatal("expected one session cookie")
			}
			cookie := cookies[0]
			if cookie.Name != "__Host-session" || !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" || cookie.Domain != "" {
				t.Fatal("invalid session cookie configuration")
			}
			token, err := base64.RawURLEncoding.DecodeString(cookie.Value)
			if err != nil || len(token) != 32 {
				t.Fatal("cookie does not contain a generated token")
			}
			sum := sha256.Sum256([]byte(cookie.Value))
			if savedHash != hex.EncodeToString(sum[:]) || !cookie.Expires.Equal(savedExpiry) || time.Until(savedExpiry) < 23*time.Hour {
				t.Fatal("stored session hash or expiry does not match the cookie")
			}
			if strings.Contains(w.Body.String(), user.PasswordHash) || strings.Contains(w.Body.String(), "password_hash") || strings.Contains(w.Body.String(), cookie.Value) {
				t.Fatal("response body contains a credential")
			}
		})
	}
}
