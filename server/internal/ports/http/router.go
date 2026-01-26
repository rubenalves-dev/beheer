package http

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rs/cors"
	"github.com/rubenalves-dev/beheer/internal/auth"
	"github.com/rubenalves-dev/beheer/internal/membership"
	"github.com/rubenalves-dev/beheer/internal/config"
	"github.com/rubenalves-dev/beheer/internal/domain"
	"net/http"
)

func NewRouter(cfg *config.Config, authSvc auth.Service, memberSvc membership.Service) http.Handler {
	r := chi.NewRouter()

	// Standard Middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger) // In production, we might want a custom slog middleware
	r.Use(middleware.Recoverer)

	// CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"}, // Adjust as needed
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	})
	r.Use(c.Handler)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		domain.RenderJSON(w, http.StatusOK, map[string]string{"status": "OK"})
	})

	// Auth
	authHandler := NewAuthHandler(authSvc)
	r.Post("/login", authHandler.Login)

	// Membership
	memberHandler := NewMembershipHandler(memberSvc)
	r.Group(func(r chi.Router) {
		r.Use(AuthMiddleware(cfg.JWTSecret))
		
		r.Route("/api/v1/members", func(r chi.Router) {
			r.Post("/", memberHandler.Create)
			r.Get("/", memberHandler.List)
			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", memberHandler.Get)
				r.Put("/", memberHandler.Update)
				r.Delete("/", memberHandler.Archive)
				r.Get("/profile", memberHandler.GetFullProfile)
			})
		})
	})

	return r
}
