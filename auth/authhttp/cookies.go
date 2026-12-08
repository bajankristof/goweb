package authhttp

import (
	"net/http"
	"time"

	"github.com/bajankristof/goweb/httpapi/urlutil"
	"github.com/bajankristof/goweb/session"
	"github.com/bajankristof/trustedproxy"
)

const (
	cookieFlow          = "auth_flow"
	cookieReturnTo      = "auth_return_to"
	cookieSessionSecure = "__Host-auth_session"
	cookieSession       = "auth_session"
	cookieMaxLifetime   = 400 * 24 * time.Hour
)

func readSessionCookie(r *http.Request) string {
	c, err := r.Cookie(sessionCookieName(r))
	if err != nil {
		return ""
	}
	return c.Value
}

func setSessionCookie(w http.ResponseWriter, r *http.Request, token string, sess session.Session) {
	expires := time.Now().Add(cookieMaxLifetime)
	if sess.ExpiresAt.Valid {
		expires = sess.ExpiresAt.Time
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName(r),
		Value:    token,
		Path:     "/",
		Secure:   trustedproxy.IsSecure(r),
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Expires:  expires,
	})
}

func clearSessionCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName(r),
		Value:    "",
		Path:     "/",
		Secure:   trustedproxy.IsSecure(r),
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	})
}

func sessionCookieName(r *http.Request) string {
	if trustedproxy.IsSecure(r) {
		return cookieSessionSecure
	}
	return cookieSession
}

func readReturnToCookie(r *http.Request) string {
	c, err := r.Cookie(cookieReturnTo)
	if err != nil {
		return pathDefault
	}
	return urlutil.SafePath(c.Value, pathDefault)
}

func setFlowCookies(w http.ResponseWriter, r *http.Request, flowToken, returnTo string, ttl time.Duration) {
	setCallbackCookie(w, r, cookieFlow, flowToken, int(ttl.Seconds()))
	setCallbackCookie(w, r, cookieReturnTo, returnTo, int(ttl.Seconds()))
}

func clearFlowCookies(w http.ResponseWriter, r *http.Request) {
	setCallbackCookie(w, r, cookieFlow, "", -1)
	setCallbackCookie(w, r, cookieReturnTo, "", -1)
}

func setCallbackCookie(w http.ResponseWriter, r *http.Request, name, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     PathCallback,
		Secure:   trustedproxy.IsSecure(r),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   maxAge,
	})
}
