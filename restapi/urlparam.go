package restapi

import (
	"fmt"
	"net/http"

	"github.com/bajankristof/goweb"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func URLParamUUID(r *http.Request, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, name))
	if err != nil {
		return uuid.Nil, fmt.Errorf("parse %s: %w: %w", name, goweb.Errorf(goweb.ErrorCodeInvalid, "invalid %s", name), err)
	}
	return id, nil
}
