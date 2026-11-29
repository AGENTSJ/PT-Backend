package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"

	"pt/core/apperror"
)

// Auth0 access tokens are verified against the tenant's public keys (JWKS).
// InitAuth0 is called once at startup.
var (
	auth0Keys     keyfunc.Keyfunc
	auth0Issuer   string
	auth0Audience string
)

// InitAuth0 starts fetching the tenant's signing keys. It doesn't fail when
// Auth0 is unreachable: the keys are fetched again in the background and when
// a token names a key that isn't cached yet.
func InitAuth0(ctx context.Context, domain, audience string) error {
	if domain == "" || audience == "" {
		return errors.New("AUTH0_DOMAIN and AUTH0_AUDIENCE are required")
	}
	keys, err := keyfunc.NewDefaultCtx(ctx, []string{"https://" + domain + "/.well-known/jwks.json"})
	if err != nil {
		return fmt.Errorf("auth0 jwks: %w", err)
	}
	auth0Keys = keys
	auth0Issuer = "https://" + domain + "/"
	auth0Audience = audience
	return nil
}

// SubjectFromRequest verifies the request's "Authorization: Bearer <token>"
// header and returns the token's subject (the user's Auth0 ID, e.g.
// "google-oauth2|1098..."). A missing, expired or invalid token is
// Unauthorized.
func SubjectFromRequest(r *http.Request) (string, error) {
	rawToken, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !found || rawToken == "" {
		return "", apperror.Unauthorized("Missing bearer token")
	}

	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(rawToken, &claims, auth0Keys.KeyfuncCtx(r.Context()),
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithIssuer(auth0Issuer),
		jwt.WithAudience(auth0Audience),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return "", apperror.Unauthorized("Token expired").Wrap(err)
		}
		return "", apperror.Unauthorized("Invalid token").Wrap(err)
	}
	if claims.Subject == "" {
		return "", apperror.Unauthorized("Invalid token")
	}
	return claims.Subject, nil
}

type subjectKey struct{}

// WithSubject returns a copy of ctx that carries the verified token subject,
// for routes that need a valid token but no registered user. Only auth
// middleware should call it.
func WithSubject(ctx context.Context, subject string) context.Context {
	return context.WithValue(ctx, subjectKey{}, subject)
}

// SubjectFromContext returns the subject set by WithSubject, or an
// Unauthorized AppError if the route isn't behind that middleware.
func SubjectFromContext(ctx context.Context) (string, error) {
	subject, ok := ctx.Value(subjectKey{}).(string)
	if !ok || subject == "" {
		return "", apperror.Unauthorized("Not signed in")
	}
	return subject, nil
}
