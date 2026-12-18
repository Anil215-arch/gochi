package handler

import (
	"net/http"
	"os"

	"github.com/sriniously/referral-system/internal/server"

)

type OpenAPIHandler struct {
	Handler
}

func NewOpenAPIHandler(s *server.Server) *OpenAPIHandler {
	return &OpenAPIHandler{
		Handler: NewHandler(s),
	}
}

func (h *OpenAPIHandler) ServeOpenAPIUI(w http.ResponseWriter, r *http.Request) {
	templateBytes, err := os.ReadFile("static/openapi.html")
	if err != nil {
		h.server.Logger.Error().Err(err).Msg("failed to read OpenAPI UI template")
		http.Error(w, "Unable to load API documentation", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(templateBytes); err != nil {
		h.server.Logger.Error().Err(err).Msg("failed to write OpenAPI UI response")
	}
}
