package authhttp

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/bajankristof/goweb"
	"github.com/bajankristof/goweb/auth"
	"github.com/bajankristof/goweb/httpapi/jsend"
	"github.com/bajankristof/goweb/httpapi/middleware"
	"github.com/bajankristof/goweb/httpapi/urlutil"
	"github.com/bajankristof/goweb/oidc"
	"github.com/bajankristof/goweb/principal"
	"github.com/go-chi/chi/v5"
	"github.com/guregu/null/v6"
)

const (
	queryReturnTo      = "return_to"
	maxUserAgentLength = 512
)

func Authenticate(svc auth.Authenticator) func(http.Handler) http.Handler {
	return middleware.Authenticate(readSessionCookie, svc)
}

func SignInHandler(oidcFlow *oidc.Flow, publicURL *url.URL) http.HandlerFunc {
	redirectURL := publicURL.JoinPath(PathCallback).String()

	return func(w http.ResponseWriter, r *http.Request) {
		returnTo := urlutil.SafePath(r.URL.Query().Get(queryReturnTo), pathDefault)
		if _, ok := principal.FromContext(r.Context()); ok {
			http.Redirect(w, r, returnTo, http.StatusFound)
			return
		}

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
		switch e := q.Get("error"); e {
		case "":
		case "access_denied":
			failSignIn(w, r, fmt.Errorf("provider returned %q: %w", e, oidc.ErrAuthorizationDenied), returnTo)
			return
		default:
			failSignIn(w, r, fmt.Errorf("provider returned %q", e), returnTo)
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
			UserAgent:   truncateUserAgent(r.UserAgent()),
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

func truncateUserAgent(ua string) string {
	if len(ua) > maxUserAgentLength {
		ua = ua[:maxUserAgentLength]
	}
	return strings.ToValidUTF8(ua, "")
}

func failSignIn(w http.ResponseWriter, r *http.Request, err error, returnTo string) {
	reason := "FAILED"
	switch {
	case errors.Is(err, oidc.ErrAuthorizationExpired):
		reason = "EXPIRED"
	case errors.Is(err, oidc.ErrAuthorizationDenied):
		reason = "DENIED"
	case errors.Is(err, auth.ErrUserDeleted),
		errors.Is(err, oidc.ErrEmailNotVerified),
		errors.Is(err, oidc.ErrEmailNotAllowed):
		reason = "NOT_ALLOWED"
	}

	code := goweb.ErrorCodeOf(err)
	switch {
	case reason == "NOT_ALLOWED":
		slog.WarnContext(r.Context(), "sign-in not allowed", "err", err)
	case code == goweb.ErrorCodeInternal:
		slog.ErrorContext(r.Context(), "sign-in failed", "err", err)
	default:
		slog.DebugContext(r.Context(), "sign-in rejected", "err", err, "error.code", code)
	}

	q := url.Values{"error": {reason}}
	if returnTo != pathDefault {
		q.Set(queryReturnTo, returnTo)
	}

	http.Redirect(w, r, pathSignInPage+"?"+q.Encode(), http.StatusFound)
}
