// Package routes contains all the API routes
package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/jlargs64/yap/internal/handlers"
)

func Health(r chi.Router) {
	r.Get("/health", handlers.Health)
}
