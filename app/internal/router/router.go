package router

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
	"github.com/sriniously/referral-system/internal/handler"
	"github.com/sriniously/referral-system/internal/middleware"
	"github.com/sriniously/referral-system/internal/server"
	"github.com/sriniously/referral-system/internal/service"
)

func NewRouter(s *server.Server, h *handler.Handlers, services *service.Services) *chi.Mux {
	_ = services
	middlewares := middleware.NewMiddlewares(s)
	r := chi.NewRouter()

	r.Use(middlewares.Global.Recover())
	r.Use(chimw.RealIP)
	r.Use(chimw.RequestID)
	r.Use(chimw.Timeout(30 * time.Second))
	r.Use(httprate.Limit(
		20,
		time.Second,
		httprate.WithKeyFuncs(httprate.KeyByRealIP),
		httprate.WithLimitHandler(func(w http.ResponseWriter, req *http.Request) {
			s.Logger.Warn().
				Str("request_id", middleware.GetRequestID(req)).
				Str("path", req.URL.Path).
				Str("method", req.Method).
				Str("ip", req.RemoteAddr).
				Msg("rate limit exceeded")
			http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
		}),
	))
	r.Use(middlewares.Global.CORS())
	r.Use(middlewares.Global.Secure())
	r.Use(middlewares.ContextEnhancer.EnhanceHTTPContext())
	r.Use(middlewares.Global.RequestLogger())

	registerSystemRoutes(r, h)
	r.Route("/api/v1", func(r chi.Router) {
		// Register versioned API routes here.
	})
	return r
}
