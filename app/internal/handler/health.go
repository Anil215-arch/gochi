package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/sriniously/referral-system/internal/middleware"
	"github.com/sriniously/referral-system/internal/response"
	"github.com/sriniously/referral-system/internal/server"
)

type HealthHandler struct{ Handler }

func NewHealthHandler(s *server.Server) *HealthHandler {
	return &HealthHandler{Handler: NewHandler(s)}
}

func (h *HealthHandler) CheckHealth(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	logger := middleware.GetHTTPLogger(r).With().Str("operation", "health_check").Logger()
	checks := make(map[string]interface{})
	status := "healthy"

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	dbStarted := time.Now()
	err := h.server.DB.Pool.Ping(ctx)
	cancel()
	checks["database"] = healthCheckResult(dbStarted, err)
	if err != nil {
		status = "unhealthy"
		logger.Error().Err(err).Dur("response_time", time.Since(dbStarted)).Msg("database health check failed")
	} else {
		logger.Info().Dur("response_time", time.Since(dbStarted)).Msg("database health check passed")
	}

	healthResponse := map[string]interface{}{
		"status":      status,
		"timestamp":   time.Now().UTC(),
		"environment": h.server.Config.Primary.Env,
		"checks":      checks,
	}
	code := http.StatusOK
	if status != "healthy" {
		code = http.StatusServiceUnavailable
		logger.Warn().Dur("total_duration", time.Since(started)).Msg("health check failed")
	} else {
		logger.Info().Dur("total_duration", time.Since(started)).Msg("health check passed")
	}
	if err := response.WriteJSON(w, code, healthResponse); err != nil {
		logger.Error().Err(err).Msg("failed to write health response")
	}
}

func healthCheckResult(started time.Time, err error) map[string]interface{} {
	result := map[string]interface{}{"response_time": time.Since(started).String()}
	if err != nil {
		result["status"] = "unhealthy"
		result["error"] = err.Error()
		return result
	}
	result["status"] = "healthy"
	return result
}
