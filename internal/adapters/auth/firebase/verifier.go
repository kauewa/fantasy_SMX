package firebase

import (
	"context"
	"errors"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"

	"crossxhub_project/services/games-api/internal/application/ports"
)

type Verifier struct {
	client *auth.Client
}

func NewVerifier(projectID string, credentialsFile string) (*Verifier, error) {
	if projectID == "" {
		return nil, errors.New("firebase project id is required")
	}
	if credentialsFile == "" {
		return nil, errors.New("firebase credentials file is required")
	}

	app, err := firebase.NewApp(context.Background(), &firebase.Config{ProjectID: projectID}, option.WithCredentialsFile(credentialsFile))
	if err != nil {
		return nil, err
	}

	client, err := app.Auth(context.Background())
	if err != nil {
		return nil, err
	}

	return &Verifier{client: client}, nil
}

func (v *Verifier) VerifyToken(ctx context.Context, bearerToken string) (ports.AuthClaims, error) {
	decoded, err := v.client.VerifyIDToken(ctx, bearerToken)
	if err != nil {
		return ports.AuthClaims{}, err
	}

	claims := ports.AuthClaims{UID: decoded.UID}
	if name, ok := decoded.Claims["name"].(string); ok {
		claims.DisplayName = name
	}
	if email, ok := decoded.Claims["email"].(string); ok {
		claims.Email = email
	}

	return claims, nil
}

type UnavailableVerifier struct {
	err error
}

func NewUnavailableVerifier(err error) *UnavailableVerifier {
	return &UnavailableVerifier{err: err}
}

func (u *UnavailableVerifier) VerifyToken(context.Context, string) (ports.AuthClaims, error) {
	return ports.AuthClaims{}, u.err
}
