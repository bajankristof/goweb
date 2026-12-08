package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var ErrTokenExpired = jwt.ErrTokenExpired

var (
	WithAudience            = jwt.WithAudience
	WithAllAudiences        = jwt.WithAllAudiences
	WithIssuedAt            = jwt.WithIssuedAt
	WithIssuer              = jwt.WithIssuer
	WithSubject             = jwt.WithSubject
	WithoutClaimsValidation = jwt.WithoutClaimsValidation
)

var (
	ParsePublicKeyFromPEM  = jwt.ParseECPublicKeyFromPEM
	ParsePrivateKeyFromPEM = jwt.ParseECPrivateKeyFromPEM
)

type (
	Time             = jwt.NumericDate
	Claims           = jwt.Claims
	RegisteredClaims = jwt.RegisteredClaims
	VerifyOption     = jwt.ParserOption
)

func Now() *Time {
	return jwt.NewNumericDate(time.Now())
}

func After(d time.Duration) *Time {
	return jwt.NewNumericDate(time.Now().Add(d))
}
