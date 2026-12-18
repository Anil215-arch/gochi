package middleware

import (
	"errors"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/sriniously/referral-system/internal/errs"
	"github.com/sriniously/referral-system/internal/response"
	"github.com/sriniously/referral-system/internal/server"
	"github.com/sriniously/referral-system/internal/sqlerr"
)

type GlobalMiddlewares struct{ server *server.Server }

func NewGlobalMiddlewares(s *server.Server) *GlobalMiddlewares {
	return &GlobalMiddlewares{server: s}
}

func (global *GlobalMiddlewares) CORS() func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(global.server.Config.Server.CORSAllowedOrigins))
	for _, origin := range global.server.Config.Server.CORSAllowedOrigins {
		allowed[origin] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			_, ok := allowed[origin]
			if origin != "" && ok {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Add("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type, X-Request-ID")
			}
			if r.Method == http.MethodOptions && origin != "" {
				if !ok {
					http.Error(w, "Origin is not allowed", http.StatusForbidden)
					return
				}
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (global *GlobalMiddlewares) RequestLogger() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			started := time.Now()
			requestID := GetRequestID(r)
			w.Header().Set(RequestIDHeader, requestID)
			writer := &responseRecorder{ResponseWriter: w}
			logger := GetHTTPLogger(r)
			logger.Info().Msg("Incoming request")

			defer func() {
				if recovered := recover(); recovered != nil {
					logger.Error().
						Str("host", r.Host).
						Str("uri", r.URL.RequestURI()).
						Str("user_agent", r.UserAgent()).
						Int("status", http.StatusInternalServerError).
						Dur("latency", time.Since(started)).
						Interface("panic", recovered).
						Msg("Failed request")
					panic(recovered)
				}

				status := writer.status
				if status == 0 {
					status = http.StatusOK
				}
				event := logger.Info()
				if status >= http.StatusInternalServerError {
					event = logger.Error()
				} else if status >= http.StatusBadRequest {
					event = logger.Warn()
				}
				event.Str("host", r.Host).
					Str("uri", r.URL.RequestURI()).
					Str("user_agent", r.UserAgent()).
					Int("status", status).
					Dur("latency", time.Since(started)).
					Msg("Completed request")
			}()

			next.ServeHTTP(writer, r)
		})
	}
}

func (global *GlobalMiddlewares) Recover() func(http.Handler) http.Handler {
	return global.RecoverHandler
}

func (global *GlobalMiddlewares) Secure() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "SAMEORIGIN")
			w.Header().Set("X-XSS-Protection", "0")
			w.Header().Set("Referrer-Policy", "no-referrer")
			next.ServeHTTP(w, r)
		})
	}
}

func (global *GlobalMiddlewares) WriteError(w http.ResponseWriter, r *http.Request, err error) {
	originalErr := err
	var httpErr *errs.HTTPError
	if !errors.As(err, &httpErr) {
		err = sqlerr.HandleError(err)
	}
	if !errors.As(err, &httpErr) || httpErr == nil {
		httpErr = errs.NewInternalServerError()
	}

	logger := GetHTTPLogger(r)
	logger.Error().Stack().Err(originalErr).
		Int("status", httpErr.Status).
		Str("error_code", httpErr.Code).
		Msg(httpErr.Message)

	if encodeErr := response.WriteJSON(w, httpErr.Status, httpErr); encodeErr != nil {
		logger.Error().Err(encodeErr).Msg("failed to write HTTP error response")
	}
}

type responseRecorder struct {
	http.ResponseWriter
	status int
}

func (w *responseRecorder) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *responseRecorder) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(data)
}

func (w *responseRecorder) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (global *GlobalMiddlewares) RecoverHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				GetHTTPLogger(r).Error().Interface("panic", recovered).Bytes("stack", debug.Stack()).Msg("panic recovered")
				global.WriteError(w, r, errs.NewInternalServerError())
			}
		}()
		next.ServeHTTP(w, r)
	})
}
