package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Fozzyack/m/internal/api"
	"github.com/Fozzyack/m/internal/app"
)

func TestRoutesWithoutSession(t *testing.T) {
	r := SetupRouter(&app.Application{AuthHandler: api.NewAuthHandler(nil, nil), ServerHandler: api.NewServerHandler()})
	// Public POSTs reach JSON validation; protected routes reject the request first.
	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/health", http.StatusOK},
		{http.MethodPost, "/api/login", http.StatusUnsupportedMediaType},
		{http.MethodPost, "/api/users", http.StatusUnsupportedMediaType},
		{http.MethodGet, "/api/session", http.StatusUnauthorized},
		{http.MethodGet, "/api/users/me", http.StatusUnauthorized},
		{http.MethodPut, "/api/users/me", http.StatusUnauthorized},
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.want {
			t.Errorf("%s %s: got %d, want %d", tc.method, tc.path, w.Code, tc.want)
		}
	}
}
