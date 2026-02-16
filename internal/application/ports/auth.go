package ports

import "context"

type AuthClaims struct {
	UID         string
	DisplayName string
	Email       string
}

type AuthVerifier interface {
	VerifyToken(ctx context.Context, bearerToken string) (AuthClaims, error)
}
