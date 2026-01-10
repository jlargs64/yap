package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/jlargs64/yap/internal/handlers"
)

func MountUserRouter(r chi.Router, h *handlers.UserHandler) {
	getUser(r, h)
}

func getUser(r chi.Router, h *handlers.UserHandler) {
	r.Get("/", h.GetUser)
}
