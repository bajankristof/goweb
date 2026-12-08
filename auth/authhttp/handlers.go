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

func SignInHandler(oidcFlow *oidc.Flow, opts ...SignInOption) http.HandlerFunc {
	var o signInOptions
	for _, opt := range opts {
		opt(&o)
	}

	return func(w http.ResponseWriter, r *http.Request) {
		returnTo := urlutil.SafePath(r.URL.Query().Get(queryReturnTo), pathDefault)
		redirectURL := urlutil.Absolute(o.publicURL, r, PathCallback)
		authURL, flowToken, err := oidcFlow.Begin(r.Context(), chi.URLParam(r, "provider"), redirectURL)
		if err != nil {
			failSignIn(w, r, err, returnTo)
			return
		}

		setFlowCookies(w, r, flowToken, returnTo, oidcFlow.TTL())
		http.Redirect(w, r, authURL, http.StatusFound)
	}
}

func CallbackHandler(oidcFlow *oidc.Flow, svc *auth.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		returnTo := readReturnToCookie(r)
		c, err := r.Cookie(cookieFlow)
		if err != nil {
			failSignIn(w, r, fmt.Errorf("read flow cookie: %w", oidc.ErrAuthorizationExpired), returnTo)
			return
		}

		clearFlowCookies(w, r)

		q := r.URL.Query()
		if e := q.Get("error"); e != "" {
			failSignIn(w, r, fmt.Errorf("provider returned %q: %w", e, oidc.ErrAuthorizationDenied), returnTo)
			return
		}

		identity, err := oidcFlow.Complete(r.Context(), c.Value, q.Get("state"), q.Get("code"))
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

		setSessionCookie(w, r, token, sess)
		http.Redirect(w, r, returnTo, http.StatusFound)
	}
}

func SignOutHandler(svc *auth.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := svc.SignOut(r.Context()); err != nil {
			jsend.WriteError(w, r, err)
			return
		}

		clearSessionCookie(w, r)
		w.WriteHeader(http.StatusNoContent)
	}
}

type signInOptions struct {
	publicURL *url.URL
}

type SignInOption func(*signInOptions)

func WithPublicURL(u *url.URL) SignInOption {
	return func(o *signInOptions) {
		o.publicURL = u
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
	}

	q := url.Values{"error": {reason}}
	if returnTo != pathDefault {
		q.Set(queryReturnTo, returnTo)
	}

	http.Redirect(w, r, pathSignInPage+"?"+q.Encode(), http.StatusFound)
}
