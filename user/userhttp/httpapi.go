package userhttp

import (
	"github.com/bajankristof/goweb/httpapi"
	"github.com/bajankristof/goweb/user"
)

func newAPIUser(u user.User) httpapi.User {
	return httpapi.User{
		ID:          u.ID,
		Email:       u.Email,
		DisplayName: u.DisplayName,
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
	}
}
