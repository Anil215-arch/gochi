package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/sriniously/referral-system/internal/middleware"
	"github.com/sriniously/referral-system/internal/server"
	"github.com/sriniously/referral-system/internal/validation"
)

type Handler struct {
	server *server.Server
}

func NewHandler(s *server.Server) Handler { return Handler{server: s} }

type HandlerFunc[Req validation.Validatable, Res any] func(http.ResponseWriter, *http.Request, Req) (Res, error)
type HandlerFuncNoContent[Req validation.Validatable] func(http.ResponseWriter, *http.Request, Req) error

type ResponseHandler interface {
	Handle(http.ResponseWriter, interface{}) error
	GetOperation() string
}

type JSONResponseHandler struct{ status int }

func (h JSONResponseHandler) Handle(w http.ResponseWriter, result interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(h.status)
	return json.NewEncoder(w).Encode(result)
}
func (JSONResponseHandler) GetOperation() string { return "handler" }

type NoContentResponseHandler struct{ status int }

func (h NoContentResponseHandler) Handle(w http.ResponseWriter, _ interface{}) error {
	w.WriteHeader(h.status)
	return nil
}
func (NoContentResponseHandler) GetOperation() string { return "handler_no_content" }

type FileResponseHandler struct {
	status      int
	filename    string
	contentType string
}

func (h FileResponseHandler) Handle(w http.ResponseWriter, result interface{}) error {
	data, ok := result.([]byte)
	if !ok {
		return errors.New("file response result must be []byte")
	}
	w.Header().Set("Content-Disposition", "attachment; filename=\""+h.filename+"\"")
	w.Header().Set("Content-Type", h.contentType)
	w.WriteHeader(h.status)
	_, err := w.Write(data)
	return err
}
func (FileResponseHandler) GetOperation() string { return "handler_file" }

func handleRequest[Req validation.Validatable](
	s *server.Server,
	w http.ResponseWriter,
	r *http.Request,
	req Req,
	handler func(http.ResponseWriter, *http.Request, Req) (interface{}, error),
	responseHandler ResponseHandler,
) {
	path := r.URL.Path

	logger := middleware.GetHTTPLogger(r).With().
		Str("operation", responseHandler.GetOperation()).
		Str("method", r.Method).
		Str("path", path).
		Logger()
	logger.Info().Msg("handling request")

	validationStart := time.Now()
	if err := validation.BindAndValidate(r, req); err != nil {
		logger.Error().Err(err).Dur("validation_duration", time.Since(validationStart)).Msg("request validation failed")
		middleware.NewGlobalMiddlewares(s).WriteError(w, r, err)
		return
	}

	handlerStart := time.Now()
	result, err := handler(w, r, req)
	handlerDuration := time.Since(handlerStart)
	if err != nil {
		logger.Error().Err(err).Dur("handler_duration", handlerDuration).Msg("handler execution failed")
		middleware.NewGlobalMiddlewares(s).WriteError(w, r, err)
		return
	}

	if err := responseHandler.Handle(w, result); err != nil {
		logger.Error().Err(err).Msg("failed to write response")
	}
}

func Handle[Req validation.Validatable, Res any](
	h Handler,
	handler HandlerFunc[Req, Res],
	status int,
	req Req,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		handleRequest(h.server, w, r, req, func(w http.ResponseWriter, r *http.Request, req Req) (interface{}, error) {
			return handler(w, r, req)
		}, JSONResponseHandler{status: status})
	}
}

func HandleFile[Req validation.Validatable](
	h Handler,
	handler HandlerFunc[Req, []byte],
	status int,
	req Req,
	filename string,
	contentType string,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		handleRequest(h.server, w, r, req, func(w http.ResponseWriter, r *http.Request, req Req) (interface{}, error) {
			return handler(w, r, req)
		}, FileResponseHandler{status: status, filename: filename, contentType: contentType})
	}
}

func HandleNoContent[Req validation.Validatable](
	h Handler,
	handler HandlerFuncNoContent[Req],
	status int,
	req Req,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		handleRequest(h.server, w, r, req, func(w http.ResponseWriter, r *http.Request, req Req) (interface{}, error) {
			return nil, handler(w, r, req)
		}, NoContentResponseHandler{status: status})
	}
}
