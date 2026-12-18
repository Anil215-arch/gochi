package middleware

import (
	"net/http"

	chimw "github.com/go-chi/chi/v5/middleware"
)

const RequestIDHeader = "X-Request-ID"

func RequestID() func(http.Handler) http.Handler { return chimw.RequestID }

func GetRequestID(r *http.Request) string { return chimw.GetReqID(r.Context()) }
