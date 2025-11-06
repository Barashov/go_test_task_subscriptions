package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"subscription-service/crud"
)

func InitRoutes(h *crud.Handler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/api/v1/subscriptions", func(rt chi.Router) {
		h.Register(rt)
	})

	fs := http.FileServer(http.Dir("/app/swagger"))

	r.Handle("/swagger", fs)
	r.Handle("/swagger/*", http.StripPrefix("/swagger/", fs))

	return r
}
