package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sriniously/referral-system/internal/handler"
)

func registerSystemRoutes(r chi.Router, h *handler.Handlers) {
	r.Get("/status", h.Health.CheckHealth)

	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	r.Get("/docs", h.OpenAPI.ServeOpenAPIUI)
}
