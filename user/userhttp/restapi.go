package userhttp

import (
	"github.com/bajankristof/goweb/restapi"
	"github.com/bajankristof/goweb/user"
)

func newAPIUser(u user.User) restapi.User {
	return restapi.User{
		ID:          u.ID,
		Email:       u.Email,
		DisplayName: u.DisplayName,
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
	}
}
