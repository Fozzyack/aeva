package middleware

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/Fozzyack/m/internal/helper"
	"github.com/Fozzyack/m/internal/store"
)

const SessionCookieName = "__Host-session"

type userIDKey struct{}

func UserID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(userIDKey{}).(string)
	return id, ok
}

func RequireSession(sessions store.SessionStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			cookie, err := r.Cookie(SessionCookieName)
			if err != nil || cookie.Value == "" {
				helper.SendError(w, "authentication required", http.StatusUnauthorized)
				return
			}
			session, err := sessions.GetSessionByTokenHash(r.Context(), helper.HashToken(cookie.Value))
			if errors.Is(err, sql.ErrNoRows) {
				helper.SendError(w, "authentication required", http.StatusUnauthorized)
				return
			}
			if err != nil || session == nil {
				helper.SendError(w, "unable to verify session", http.StatusInternalServerError)
				return
			}
			ctx := context.WithValue(r.Context(), userIDKey{}, session.UserID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
