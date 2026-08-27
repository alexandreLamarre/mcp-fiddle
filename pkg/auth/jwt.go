package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/auth0/go-jwt-middleware/v3/jwks"
	"github.com/auth0/go-jwt-middleware/v3/validator"
	sdkauth "github.com/modelcontextprotocol/go-sdk/auth"
)

// NewJWTVerifier returns a TokenVerifier that validates RS256 JWT access tokens
// against the authorization server's JWKS. Signature verification, key caching
// and rotation, and registered-claim validation are handled by go-jwt-middleware.
func NewJWTVerifier(jwksURI, issuer, audience string) (sdkauth.TokenVerifier, error) {
	issuerURL, err := url.Parse(issuer)
	if err != nil {
		return nil, fmt.Errorf("parse JWT issuer: %w", err)
	}
	jwksURL, err := url.Parse(jwksURI)
	if err != nil {
		return nil, fmt.Errorf("parse JWKS URI: %w", err)
	}

	provider, err := jwks.NewCachingProvider(
		jwks.WithIssuerURL(issuerURL),
		jwks.WithCustomJWKSURI(jwksURL),
	)
	if err != nil {
		return nil, fmt.Errorf("create JWKS provider: %w", err)
	}

	jwtValidator, err := validator.New(
		validator.WithKeyFunc(provider.KeyFunc),
		validator.WithAlgorithm(validator.RS256),
		validator.WithIssuer(issuer),
		validator.WithAudience(audience),
		validator.WithCustomClaims(func() validator.CustomClaims { return &accessTokenClaims{} }),
		validator.WithRegisteredClaimsValidator(func(claims validator.RegisteredClaims) error {
			if claims.Expiry == 0 {
				return errors.New("expiry is required")
			}
			return nil
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("create JWT validator: %w", err)
	}

	return tokenVerifier(jwtValidator), nil
}

type accessTokenClaims struct {
	Scope string `json:"scope"`
}

func (*accessTokenClaims) Validate(context.Context) error { return nil }

type tokenValidator interface {
	ValidateToken(context.Context, string) (any, error)
}

func tokenVerifier(v tokenValidator) sdkauth.TokenVerifier {
	return func(ctx context.Context, token string, _ *http.Request) (*sdkauth.TokenInfo, error) {
		result, err := v.ValidateToken(ctx, token)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", sdkauth.ErrInvalidToken, err)
		}

		claims, ok := result.(*validator.ValidatedClaims)
		if !ok {
			return nil, fmt.Errorf("%w: unexpected validated claims type %T", sdkauth.ErrInvalidToken, result)
		}
		custom, ok := claims.CustomClaims.(*accessTokenClaims)
		if !ok {
			return nil, fmt.Errorf("%w: unexpected custom claims type %T", sdkauth.ErrInvalidToken, claims.CustomClaims)
		}

		return &sdkauth.TokenInfo{
			Scopes:     strings.Fields(custom.Scope),
			Expiration: time.Unix(claims.RegisteredClaims.Expiry, 0),
			UserID:     claims.RegisteredClaims.Subject,
		}, nil
	}
}
