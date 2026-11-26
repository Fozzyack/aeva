package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/Fozzyack/m/internal/helper"
	"github.com/Fozzyack/m/internal/router/middleware"
	"github.com/Fozzyack/m/internal/store"
	"golang.org/x/crypto/bcrypt"
)

const (
	sessionTTL        = 24 * time.Hour
	sessionCookieName = middleware.SessionCookieName
)

type AuthHandler struct {
	userStore    store.UserStore
	sessionStore store.SessionStore
}

func NewAuthHandler(userStore store.UserStore, sessionStore store.SessionStore) *AuthHandler {
	return &AuthHandler{userStore: userStore, sessionStore: sessionStore}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var input userCredentials
	if !readJSON(w, r, &input) {
		return
	}
	input.Email = strings.TrimSpace(input.Email)
	if input.Email == "" || input.Password == "" || len(input.Password) > 72 {
		helper.SendError(w, "email and password are required; password must be at most 72 bytes", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	user, err := h.userStore.GetUserByEmail(ctx, input.Email)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		helper.SendError(w, "unable to log in", http.StatusInternalServerError)
		return
	}
	if err != nil || user == nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)) != nil {
		helper.SendError(w, "invalid email or password", http.StatusUnauthorized)
		return
	}

	token, err := helper.GenerateToken()
	if err != nil {
		helper.SendError(w, "unable to log in", http.StatusInternalServerError)
		return
	}
	expiresAt := time.Now().UTC().Add(sessionTTL).Truncate(time.Second)
	if _, err := h.sessionStore.CreateSession(ctx, user.ID, helper.HashToken(token), expiresAt); err != nil {
		helper.SendError(w, "unable to log in", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
	helper.SendJSON(w, user)
}

// CheckSession confirms authentication without returning user data.
func (h *AuthHandler) CheckSession(w http.ResponseWriter, r *http.Request) {
	if _, ok := middleware.UserID(r.Context()); !ok {
		helper.SendError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mediaType != "application/json" {
		helper.SendError(w, "expected application/json", http.StatusUnsupportedMediaType)
		return false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
		helper.SendError(w, "invalid JSON request", http.StatusBadRequest)
		return false
	}
	return true
}
