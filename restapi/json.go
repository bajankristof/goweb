package restapi

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"net/http"

	"github.com/go-chi/render"
)

func init() {
	render.Decode = Decode
	render.Respond = Respond
}

func Decode(r *http.Request, v any) error {
	defer io.Copy(io.Discard, r.Body) //nolint:errcheck
	return json.UnmarshalRead(r.Body, v, json.RejectUnknownMembers(true))
}

func Respond(w http.ResponseWriter, r *http.Request, v any) {
	body, err := json.Marshal(v, jsontext.EscapeForHTML(true))
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if status, ok := r.Context().Value(render.StatusCtxKey).(int); ok {
		w.WriteHeader(status)
	}
	w.Write(body) //nolint:errcheck
}
