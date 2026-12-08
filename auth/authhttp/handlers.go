package authhttp

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/bajankristof/goweb"
	"github.com/bajankristof/goweb/auth"
	"github.com/bajankristof/goweb/httpapi/jsend"
	"github.com/bajankristof/goweb/httpapi/middleware"
	"github.com/bajankristof/goweb/httpapi/urlutil"
	"github.com/bajankristof/goweb/oidc"
	"github.com/go-chi/chi/v5"
	"github.com/guregu/null/v6"
)

const queryReturnTo = "return_to"

func Authenticate(svc auth.Authenticator) func(http.Handler) http.Handler {
	return middleware.Authenticate(readSessionCookie, svc)
}

func SignInHandler(oidcFlow *oidc.Flow, publicURL *url.URL) http.HandlerFunc {
	redirectURL := publicURL.JoinPath(PathCallback).String()

	return func(w http.ResponseWriter, r *http.Request) {
		returnTo := urlutil.SafePath(r.URL.Query().Get(queryReturnTo), pathDefault)
		authURL, flowToken, err := oidcFlow.Begin(r.Context(), chi.URLParam(r, "provider"), redirectURL)
		if err != nil {
			failSignIn(w, r, err, returnTo)
			return
		}

		setFlowCookies(w, flowToken, returnTo, oidcFlow.TTL())
		http.Redirect(w, r, authURL, http.StatusFound)
	}
}

func CallbackHandler(oidcFlow *oidc.Flow, svc *auth.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		returnTo := readReturnToCookie(r)
		flowToken := readFlowCookie(r)
		if flowToken == "" {
			failSignIn(w, r, fmt.Errorf("read flow cookie: %w", oidc.ErrAuthorizationExpired), returnTo)
			return
		}

		clearFlowCookies(w)

		q := r.URL.Query()
		if e := q.Get("error"); e != "" {
			failSignIn(w, r, fmt.Errorf("provider returned %q: %w", e, oidc.ErrAuthorizationDenied), returnTo)
			return
		}

		identity, err := oidcFlow.Complete(r.Context(), flowToken, q.Get("state"), q.Get("code"))
		if err != nil {
			failSignIn(w, r, err, returnTo)
			return
		}

		_, sess, token, err := svc.SignIn(r.Context(), auth.SignInParams{
			Issuer:      identity.Issuer,
			Subject:     identity.Subject,
			Email:       identity.Email,
			DisplayName: null.NewString(identity.DisplayName, identity.DisplayName != ""),
			UserAgent:   r.UserAgent(),
		})
		if err != nil {
			failSignIn(w, r, err, returnTo)
			return
		}

		setSessionCookie(w, token, sess)
		http.Redirect(w, r, returnTo, http.StatusFound)
	}
}

func SignOutHandler(svc *auth.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := svc.SignOut(r.Context()); err != nil {
			jsend.WriteError(w, r, err)
			return
		}

		clearSessionCookie(w)
		w.WriteHeader(http.StatusNoContent)
	}
}

func failSignIn(w http.ResponseWriter, r *http.Request, err error, returnTo string) {
	code := goweb.ErrorCodeOf(err)
	if code == goweb.ErrorCodeInternal {
		slog.ErrorContext(r.Context(), "sign-in failed", "err", err)
	} else {
		slog.DebugContext(r.Context(), "sign-in rejected", "err", err, "error.code", code)
	}

	reason := "FAILED"
	switch {
	case errors.Is(err, oidc.ErrAuthorizationExpired):
		reason = "EXPIRED"
	case errors.Is(err, oidc.ErrAuthorizationDenied):
		reason = "DENIED"
	case errors.Is(err, auth.ErrUserDeleted):
		reason = "NOT_ALLOWED"
	}

	q := url.Values{"error": {reason}}
	if returnTo != pathDefault {
		q.Set(queryReturnTo, returnTo)
	}

	http.Redirect(w, r, pathSignInPage+"?"+q.Encode(), http.StatusFound)
}
