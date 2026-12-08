package oidc

import (
	"errors"

	"github.com/bajankristof/goweb"
)

var (
	ErrProviderNotFound     = goweb.Errorf(goweb.ErrorCodeNotFound, "provider not found")
	ErrAuthorizationExpired = goweb.Errorf(goweb.ErrorCodeInvalid, "authorization expired")
	ErrAuthorizationDenied  = goweb.Errorf(goweb.ErrorCodeForbidden, "authorization denied")
	ErrInvalidFlow          = goweb.Errorf(goweb.ErrorCodeInvalid, "invalid flow")
	ErrEmailNotVerified     = goweb.Errorf(goweb.ErrorCodeForbidden, "email not verified")
	ErrEmailNotAllowed      = goweb.Errorf(goweb.ErrorCodeForbidden, "email not allowed")

	ErrDiscovery      = errors.New("discovery failed")
	ErrCodeExchange   = errors.New("code exchange failed")
	ErrInvalidIDToken = errors.New("invalid id token")
	ErrNonceMismatch  = errors.New("nonce mismatch")
	ErrInvalidClaims  = errors.New("invalid claims")
)

type Identity struct {
	Issuer        string `json:"iss"`
	Subject       string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	DisplayName   string `json:"name"`
	Picture       string `json:"picture"`
	Timezone      string `json:"zoneinfo"`
	Locale        string `json:"locale"`
}
