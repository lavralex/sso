package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/lavralex/sso/internal/secret"
)

var ErrInvalidRefreshToken = errors.New("invalid refresh token")
// перенести в пакет базы данных
var ErrSessionNotFound = errors.New("session not found")

func RefreshTokens(
	ctx context.Context,
	accountRepo AccountRepository,
	sessionRepo SessionRepository,
	refreshToken,
	secretToken string,
	now time.Time,
) (accessToken, newRefreshToken string, err error) {
	refreshTokenHash := secret.HashToken(refreshToken)
	session, err := sessionRepo.FindByTokenHash(ctx, refreshTokenHash)
	if errors.Is(err, ErrSessionNotFound) {
		return "", "", ErrInvalidRefreshToken
	}
	if err != nil {
		return "", "", fmt.Errorf("RefreshTokens find session: %w", err)
	}
	if session.IsRevoked() || session.IsExpired(now) {
		return "", "", ErrInvalidRefreshToken
	}
	account, err := accountRepo.FindByID(ctx, session.AccountID)
	if err != nil {
		return "", "", fmt.Errorf("RefreshTokens find account: %w", err)
	}
	if account.IsBanned {
		return "", "", ErrInvalidRefreshToken
	}
	newRefreshToken, err = secret.NewRawToken()
	if err != nil {
		return "", "", fmt.Errorf("RefreshTokens new raw token: %w", err)
	}
	session.RefreshTokenHash = secret.HashToken(newRefreshToken)
	session.Extend(now)
	if err := sessionRepo.Update(ctx, session); err != nil {
		return "", "", fmt.Errorf("RefreshTokens update session: %w", err)
	}
	accessToken, err = secret.MakeSignedJWT(
		secret.Claims{
			SessionID: session.ID,
			IsAdmin:   account.IsAdmin,
			IsBanned:  account.IsBanned,
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   account.ID.String(),
				ExpiresAt: jwt.NewNumericDate(session.ExpiresAt),
				IssuedAt:  jwt.NewNumericDate(now),
			},
		},
		secretToken,
	)
	if err != nil {
		return "", "", fmt.Errorf("RefreshTokens make signed jwt: %w", err)
	}
	return accessToken, newRefreshToken, nil
}
