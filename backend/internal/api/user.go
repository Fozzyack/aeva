package api

import (
	"database/sql"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/Fozzyack/m/internal/helper"
	"github.com/Fozzyack/m/internal/router/middleware"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type userCredentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userProfileInput struct {
	userCredentials
	Name string `json:"name"`
}

func (h *AuthHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var input userProfileInput
	if !readJSON(w, r, &input) || !validateCredentials(w, &input) {
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		sendUserWriteError(w, err)
		return
	}
	user, err := h.userStore.CreateUser(r.Context(), input.Name, input.Email, string(hash))
	if err != nil {
		sendUserWriteError(w, err)
		return
	}
	helper.SendJSONStatus(w, http.StatusCreated, user)
}

func (h *AuthHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var input struct {
		userProfileInput
		CurrentPassword string `json:"current_password"`
	}
	if !readJSON(w, r, &input) {
		return
	}

	ctx := r.Context()
	userID, ok := middleware.UserID(ctx)
	if !ok {
		helper.SendError(w, "authentication required", http.StatusUnauthorized)
		return
	}

	if input.CurrentPassword == "" || len(input.CurrentPassword) > 72 {
		helper.SendError(w, "current password is required and must be at most 72 bytes", http.StatusBadRequest)
		return
	}
	if !validateCredentials(w, &input.userProfileInput) {
		return
	}
	user, err := h.userStore.GetUserByID(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		helper.SendError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	if err != nil {
		sendUserWriteError(w, err)
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.CurrentPassword)); err != nil {
		helper.SendError(w, "current password is incorrect", http.StatusForbidden)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		sendUserWriteError(w, err)
		return
	}
	updated, err := h.userStore.UpdateUser(ctx, userID, input.Name, input.Email, string(hash))
	if errors.Is(err, sql.ErrNoRows) {
		helper.SendError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	if err != nil {
		sendUserWriteError(w, err)
		return
	}
	helper.SendJSON(w, updated)
}

func validateCredentials(w http.ResponseWriter, input *userProfileInput) bool {
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		helper.SendError(w, "name is required", http.StatusBadRequest)
		return false
	}
	input.Email = strings.TrimSpace(input.Email)
	address, err := mail.ParseAddress(input.Email)
	if len(input.Email) > 254 || err != nil || address.Address != input.Email {
		helper.SendError(w, "valid email is required", http.StatusBadRequest)
		return false
	}
	if utf8.RuneCountInString(input.Password) < 12 || len(input.Password) > 72 {
		helper.SendError(w, "password must be at least 12 characters and at most 72 bytes", http.StatusBadRequest)
		return false
	}
	return true
}

func sendUserWriteError(w http.ResponseWriter, err error) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_unique" {
		helper.SendError(w, "email is already in use", http.StatusConflict)
		return
	}
	helper.SendError(w, "unable to save user", http.StatusInternalServerError)
}
