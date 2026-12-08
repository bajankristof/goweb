package authhttp

import (
	"net/http"
	"time"

	"github.com/bajankristof/goweb/httpapi/cookieutil"
	"github.com/bajankristof/goweb/httpapi/urlutil"
	"github.com/bajankristof/goweb/session"
)

const (
	cookieFlow        = "auth_flow"
	cookieReturnTo    = "auth_return_to"
	cookieSession     = "auth_session"
	cookieMaxLifetime = 400 * 24 * time.Hour
)

func readSessionCookie(r *http.Request) string {
	return cookieutil.Read(r, cookieSession, "/")
}

func setSessionCookie(w http.ResponseWriter, token string, sess session.Session) {
	expires := time.Now().Add(cookieMaxLifetime)
	if sess.ExpiresAt.Valid {
		expires = sess.ExpiresAt.Time
	}

	cookieutil.Set(w, &http.Cookie{
		Name:     cookieSession,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Expires:  expires,
	})
}

func clearSessionCookie(w http.ResponseWriter) {
	cookieutil.Clear(w, cookieSession, "/")
}

func readFlowCookie(r *http.Request) string {
	return cookieutil.Read(r, cookieFlow, PathCallback)
}

func readReturnToCookie(r *http.Request) string {
	return urlutil.SafePath(cookieutil.Read(r, cookieReturnTo, PathCallback), pathDefault)
}

func setFlowCookies(w http.ResponseWriter, flowToken, returnTo string, ttl time.Duration) {
	setCallbackCookie(w, cookieFlow, flowToken, ttl)
	setCallbackCookie(w, cookieReturnTo, returnTo, ttl)
}

func clearFlowCookies(w http.ResponseWriter) {
	cookieutil.Clear(w, cookieFlow, PathCallback)
	cookieutil.Clear(w, cookieReturnTo, PathCallback)
}

func setCallbackCookie(w http.ResponseWriter, name, value string, ttl time.Duration) {
	cookieutil.Set(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     PathCallback,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(ttl.Seconds()),
	})
}
