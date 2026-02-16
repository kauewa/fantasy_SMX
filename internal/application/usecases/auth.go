package usecases

import (
	"context"

	"crossxhub_project/services/games-api/internal/application/ports"
)

type AuthUseCase struct {
	verifier ports.AuthVerifier
}

func NewAuthUseCase(verifier ports.AuthVerifier) *AuthUseCase {
	return &AuthUseCase{verifier: verifier}
}

func (u *AuthUseCase) VerifyToken(ctx context.Context, token string) (ports.AuthClaims, error) {
	return u.verifier.VerifyToken(ctx, token)
}
