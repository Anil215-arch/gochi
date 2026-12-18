package middleware

import (
	"context"
	"net/http"

	"github.com/rs/zerolog"
	"github.com/sriniously/referral-system/internal/server"
)

type contextKey string

const (
	UserIDKey      contextKey = "user_id"
	UserRoleKey    contextKey = "user_role"
	LoggerKey      contextKey = "logger"
	PermissionsKey contextKey = "permissions"
)

type ContextEnhancer struct{ server *server.Server }

func NewContextEnhancer(s *server.Server) *ContextEnhancer { return &ContextEnhancer{server: s} }

func (ce *ContextEnhancer) EnhanceHTTPContext() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestLogger := ce.server.Logger.With().
				Str("request_id", GetRequestID(r)).
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Str("ip", r.RemoteAddr)
			if userID := GetUserID(r); userID != "" {
				requestLogger = requestLogger.Str("user_id", userID)
			}
			if role, ok := r.Context().Value(UserRoleKey).(string); ok && role != "" {
				requestLogger = requestLogger.Str("user_role", role)
			}
			logger := requestLogger.Logger()
			ctx := context.WithValue(r.Context(), LoggerKey, &logger)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetHTTPLogger(r *http.Request) *zerolog.Logger {
	if logger, ok := r.Context().Value(LoggerKey).(*zerolog.Logger); ok && logger != nil {
		return logger
	}
	logger := zerolog.Nop()
	return &logger
}

func GetUserID(r *http.Request) string {
	userID, _ := r.Context().Value(UserIDKey).(string)
	return userID
}

func withUserIdentity(r *http.Request, userID, role string) *http.Request {
	ctx := context.WithValue(r.Context(), UserIDKey, userID)
	ctx = context.WithValue(ctx, UserRoleKey, role)
	return r.WithContext(ctx)
}
