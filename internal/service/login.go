package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/lavralex/sso/internal/domain"
	"github.com/lavralex/sso/internal/secret"
)

func Login(
	ctx context.Context,
	accountRepo AccountRepository,
	sessionRepo SessionRepository,
	email string,
	password,
	secretToken string,
	now time.Time,
) (accessToken, refreshToken string, err error) {
	account, err := accountRepo.FindByEmail(ctx, email)
	if errors.Is(err, domain.ErrAccountNotFound) {
		return "", "", ErrInvalidCredentials
	}
	if err != nil {
		return "", "", fmt.Errorf("Login find account: %w", err)
	}
	isPasswordCorrect, err := secret.CheckPassword(account.PasswordHash, password)
	if err != nil {
		return "", "", fmt.Errorf("Login check password: %w", err)
	}
	if !isPasswordCorrect || account.IsBanned {
		return "", "", ErrInvalidCredentials
	}
	refreshToken, err = secret.NewRawToken()
	if err != nil {
		return "", "", fmt.Errorf("Login new raw token: %w", err)
	}
	session := domain.NewSession(
		account.ID,
		secret.HashToken(refreshToken),
		now,
	)
	err = sessionRepo.Create(ctx, session)
	if err != nil {
		return "", "", fmt.Errorf("Login create session: %w", err)
	}
	accessToken, err = secret.MakeSignedJWT(
		secret.Claims{
			SessionID: session.ID,
			IsAdmin:   account.IsAdmin,
			IsBanned:  account.IsBanned,
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   account.ID.String(),
				ExpiresAt: jwt.NewNumericDate(session.ExpiresAt),
				IssuedAt:  jwt.NewNumericDate(session.CreatedAt),
			},
		},
		secretToken,
	)
	if err != nil {
		return "", "", fmt.Errorf("Login make signed jwt: %w", err)
	}
	return accessToken, refreshToken, nil
}
