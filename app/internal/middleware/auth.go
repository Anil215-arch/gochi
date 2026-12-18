package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/clerk/clerk-sdk-go/v2"
	clerkhttp "github.com/clerk/clerk-sdk-go/v2/http"
	"github.com/sriniously/referral-system/internal/errs"
	"github.com/sriniously/referral-system/internal/server"
)

type AuthMiddleware struct{ server *server.Server }

func NewAuthMiddleware(s *server.Server) *AuthMiddleware { return &AuthMiddleware{server: s} }

func (auth *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	failureHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeAuthError(w, errs.NewUnauthorizedError("Unauthorized", false))
		auth.server.Logger.Warn().
			Str("function", "RequireAuth").
			Str("request_id", GetRequestID(r)).
			Msg("request authentication failed")
	})

	clerkMiddleware := clerkhttp.WithHeaderAuthorization(
		clerkhttp.AuthorizationFailureHandler(failureHandler),
	)

	return clerkMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		claims, ok := clerk.SessionClaimsFromContext(r.Context())
		if !ok {
			writeAuthError(w, errs.NewUnauthorizedError("Unauthorized", false))
			auth.server.Logger.Warn().
				Str("function", "RequireAuth").
				Str("request_id", GetRequestID(r)).
				Dur("duration", time.Since(started)).
				Msg("could not get session claims from context")
			return
		}

		ctxRequest := withUserIdentity(r, claims.Subject, claims.ActiveOrganizationRole)
		ctx := context.WithValue(ctxRequest.Context(), PermissionsKey, claims.Claims.ActiveOrganizationPermissions)
		ctxRequest = ctxRequest.WithContext(ctx)
		next.ServeHTTP(w, ctxRequest)
		auth.server.Logger.Info().
			Str("function", "RequireAuth").
			Str("user_id", claims.Subject).
			Str("request_id", GetRequestID(r)).
			Dur("duration", time.Since(started)).
			Msg("user authenticated successfully")
	}))
}

func writeAuthError(w http.ResponseWriter, err *errs.HTTPError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(err.Status)
	_ = json.NewEncoder(w).Encode(err)
}
