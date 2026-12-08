package jsend

import (
	"net/http"

	"github.com/bajankristof/goweb"
	"github.com/go-chi/render"
)

type Data interface {
	JSendKey() string
}

type Response struct {
	Status string   `json:"status"`
	Data   render.M `json:"data"`
}

func NewResponse(data ...Data) Response {
	resp := Response{Status: "success", Data: make(render.M, len(data))}
	for _, d := range data {
		resp.Data[d.JSendKey()] = d
	}
	return resp
}

func (resp Response) Render(w http.ResponseWriter, r *http.Request) error {
	render.Status(r, http.StatusOK)
	return nil
}

type ErrorResponse struct {
	Status     string `json:"status"`
	StatusCode int    `json:"-"`
	Error      Error  `json:"error"`
}

func NewErrorResponse(statusCode int, code goweb.ErrorCode, message string) ErrorResponse {
	status := "fail"
	if statusCode >= http.StatusInternalServerError {
		status = "error"
	}

	return ErrorResponse{
		Status:     status,
		StatusCode: statusCode,
		Error:      Error{Code: code, Message: message},
	}
}

func (resp ErrorResponse) Render(w http.ResponseWriter, r *http.Request) error {
	render.Status(r, resp.StatusCode)
	return nil
}

type Error struct {
	Code    goweb.ErrorCode `json:"code"`
	Message string          `json:"message"`
}
