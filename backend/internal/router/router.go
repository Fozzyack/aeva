package router

import (
	"github.com/Fozzyack/m/internal/app"
	auth "github.com/Fozzyack/m/internal/router/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func SetupRouter(app *app.Application) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)

	r.Post("/api/login", app.AuthHandler.Login)
	r.Post("/api/users", app.AuthHandler.CreateUser)
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireSession(app.SessionStore))
		r.Get("/api/session", app.AuthHandler.CheckSession)
		r.Get("/api/users/me", app.AuthHandler.GetCurrentUser)
		r.Put("/api/users/me", app.AuthHandler.UpdateUser)
	})
	r.Get("/health", app.ServerHandler.HealthCheck)
	return r
}
