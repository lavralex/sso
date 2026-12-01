package service

import (
	"context"
	"fmt"
	"time"

	"github.com/lavralex/sso/internal/secret"
)

func Logout(
	ctx context.Context,
	sessionRepo SessionRepository,
	refreshToken string,
	now time.Time,
) error {
	refreshTokenHash := secret.HashToken(refreshToken)
	session, err := sessionRepo.FindByTokenHash(ctx, refreshTokenHash)
	if err != nil {
		return fmt.Errorf("Logout find session: %w", err)
	}
	if session.IsRevoked() || session.IsExpired(now) {
		return nil
	}
	session.Logout(now)
	err = sessionRepo.Update(ctx, session)
	if err != nil {
		return fmt.Errorf("Logout update session: %w", err)
	}
	return nil
}
