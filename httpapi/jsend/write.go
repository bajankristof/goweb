package jsend

import (
	"log/slog"
	"net/http"

	"github.com/bajankristof/goweb"
	"github.com/go-chi/render"
)

var statusCodes = map[goweb.ErrorCode]int{
	goweb.ErrorCodeNotFound:        http.StatusNotFound,
	goweb.ErrorCodeInvalid:         http.StatusBadRequest,
	goweb.ErrorCodeUnauthenticated: http.StatusUnauthorized,
	goweb.ErrorCodeForbidden:       http.StatusForbidden,
	goweb.ErrorCodeConflict:        http.StatusConflict,
	goweb.ErrorCodeInternal:        http.StatusInternalServerError,
}

func Write(w http.ResponseWriter, r *http.Request, data ...Data) {
	render.Render(w, r, NewResponse(data...))
}

func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	code := goweb.ErrorCodeOf(err)
	status, ok := statusCodes[code]
	if !ok {
		status = http.StatusInternalServerError
	}

	if status >= http.StatusInternalServerError {
		slog.ErrorContext(r.Context(), "request failed", "err", err)
	} else {
		slog.DebugContext(r.Context(), "request rejected", "err", err, "error.code", code)
	}

	render.Render(w, r, NewErrorResponse(status, code, goweb.ErrorMessageOf(err)))
}
