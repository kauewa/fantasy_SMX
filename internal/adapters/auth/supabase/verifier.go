package supabase

import (
	"context"
	"errors"
	"fmt"

	"github.com/golang-jwt/jwt/v5"

	"crossxhub_project/services/games-api/internal/application/ports"
)

// Verifier validates Supabase JWTs (HS256) using the project JWT secret.
type Verifier struct {
	secret []byte
}

func NewVerifier(jwtSecret string) (*Verifier, error) {
	if jwtSecret == "" {
		return nil, errors.New("SUPABASE_JWT_SECRET is required")
	}
	return &Verifier{secret: []byte(jwtSecret)}, nil
}

type supabaseClaims struct {
	Email        string                 `json:"email"`
	UserMetadata map[string]interface{} `json:"user_metadata"`
	jwt.RegisteredClaims
}

func (v *Verifier) VerifyToken(_ context.Context, bearerToken string) (ports.AuthClaims, error) {
	token, err := jwt.ParseWithClaims(bearerToken, &supabaseClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return v.secret, nil
	})
	if err != nil {
		return ports.AuthClaims{}, err
	}

	c, ok := token.Claims.(*supabaseClaims)
	if !ok || !token.Valid {
		return ports.AuthClaims{}, errors.New("invalid token claims")
	}

	claims := ports.AuthClaims{
		UID:   c.Subject,
		Email: c.Email,
	}
	if name, ok := c.UserMetadata["full_name"].(string); ok && name != "" {
		claims.DisplayName = name
	} else if name, ok := c.UserMetadata["name"].(string); ok && name != "" {
		claims.DisplayName = name
	}

	return claims, nil
}

// UnavailableVerifier is returned when the JWT secret is missing.
type UnavailableVerifier struct {
	err error
}

func NewUnavailableVerifier(err error) *UnavailableVerifier {
	return &UnavailableVerifier{err: err}
}

func (u *UnavailableVerifier) VerifyToken(context.Context, string) (ports.AuthClaims, error) {
	return ports.AuthClaims{}, u.err
}
