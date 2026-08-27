package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/auth0/go-jwt-middleware/v3/validator"
	sdkauth "github.com/modelcontextprotocol/go-sdk/auth"
)

type stubValidator struct {
	result any
	err    error
}

func (s stubValidator) ValidateToken(context.Context, string) (any, error) {
	return s.result, s.err
}

func TestTokenVerifierMapsClaims(t *testing.T) {
	expires := time.Now().Add(time.Hour).Unix()
	verify := tokenVerifier(stubValidator{result: &validator.ValidatedClaims{
		RegisteredClaims: validator.RegisteredClaims{Subject: "user-123", Expiry: expires},
		CustomClaims:     &accessTokenClaims{Scope: "read  write"},
	}})

	info, err := verify(context.Background(), "token", nil)
	if err != nil {
		t.Fatalf("verify token: %v", err)
	}
	if info.UserID != "user-123" {
		t.Fatalf("UserID = %q, want %q", info.UserID, "user-123")
	}
	if !info.Expiration.Equal(time.Unix(expires, 0)) {
		t.Fatalf("Expiration = %v, want %v", info.Expiration, time.Unix(expires, 0))
	}
	if len(info.Scopes) != 2 || info.Scopes[0] != "read" || info.Scopes[1] != "write" {
		t.Fatalf("Scopes = %v, want [read write]", info.Scopes)
	}
}

func TestTokenVerifierWrapsValidationErrors(t *testing.T) {
	verify := tokenVerifier(stubValidator{err: errors.New("bad signature")})

	_, err := verify(context.Background(), "token", nil)
	if !errors.Is(err, sdkauth.ErrInvalidToken) {
		t.Fatalf("error = %v, want ErrInvalidToken", err)
	}
}

func TestNewJWTVerifierRejectsInvalidConfiguration(t *testing.T) {
	_, err := NewJWTVerifier("://bad", "https://issuer.example/", "api")
	if err == nil {
		t.Fatal("NewJWTVerifier succeeded with an invalid JWKS URI")
	}
}
