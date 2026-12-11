# 2. API key authentication

- **Status:** Proposed
- **Date:** 2026-12-08

## Context

Scripts and other non-browser clients need to call the API without the OIDC redirect flow or a session cookie. The design should reuse the authentication pipeline from [ADR 1](0001-application-architecture.md) rather than run alongside it.

## Decision

- **Keys belong to users.** They are personal access tokens: each key belongs to a user and acts as that user. Keys for machines with no user behind them are out of scope.
- **Packages:** a domain package `apikey` (`APIKey`, `Store`, `Service`) and `apikey/apikeyhttp` (handlers and an `APIKeyAuth` middleware), the same shape as `session`/`sessionhttp`.
  ```go
  type APIKey struct {
  	ID         uuid.UUID
  	UserID     uuid.UUID
  	Name       string
  	Prefix     string
  	TokenHash  string
  	CreatedAt  time.Time
  	LastUsedAt null.Time
  	ExpiresAt  null.Time
  	RevokedAt  null.Time
  }
  ```
- **Principal:** it becomes `Principal{UserID, SessionID, APIKeyID}`, and exactly one of the last two is set. Session-only operations (`auth.SignOut`, the sessions list's "current" marker) require `SessionID`. With an API key, `SignOut` returns an `INVALID` error.
- **Authentication:** `apikey.Service` implements `auth.Authenticator`. Like `authhttp`, `apikeyhttp` exports a middleware, `APIKeyAuth`, that reads its credential (the bearer token); the change that adds it extracts `authhttp.CredentialAuth(read, authenticator)`, which `authhttp.SessionAuth` (session cookie) and `apikeyhttp.APIKeyAuth` (bearer token) both call. The composition root chains it after the session one:
  ```go
  r.Use(authhttp.SessionAuth(p.AuthService))
  r.Use(apikeyhttp.APIKeyAuth(p.APIKeyService))
  ```
  Each middleware skips the request if a principal is already set, or if its reader finds no credential.
- **Transport:** the key is sent as `Authorization: Bearer <key>`. Because it travels in a header, it can't be used for CSRF.
- **Format:** `gwp_<random>`: two letters for the app plus `p` for "personal", following GitHub's `ghp_`. Projects generated from the template pick their own two letters. A CRC32 checksum suffix, as GitHub uses, is optional; it lets scanners reject random strings without a DB lookup.
- **Storage:** keys are stored as a SHA-256 hash, which is enough for high-entropy keys. The plaintext is shown once, at creation. A short public prefix is stored so the UI can tell keys apart.
- **Endpoints:** create, list and revoke your own keys under `/api/v1/api-keys`. Authorization works the same way as for sessions.

## Consequences

- No new authentication pipeline is needed: the generic middleware and `principal.Require` already cover it.
- `Principal` gains a field. Code that assumes every principal has a session has to check `SessionID`.
- The 30-day idle timeout doesn't apply to keys. They rely on `ExpiresAt` and explicit revocation instead.
