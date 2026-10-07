package domain

import (
	"time"

	"github.com/google/uuid"
)

const expireDuration = 30 * 24 * time.Hour

type RefreshTokenHash string

type Session struct {
	ID               uuid.UUID
	AccountID        uuid.UUID
	RefreshTokenHash RefreshTokenHash
	CreatedAt        time.Time
	ExpiresAt        time.Time
	RevokedAt        *time.Time
}

func GetExpireDate(date time.Time) time.Time {
	return date.Add(expireDuration)
}

func (s *Session) IsExpired(checkTime time.Time) bool {
	return s.ExpiresAt.Before(checkTime)
}

func (s *Session) IsRevoked() bool {
	return s.RevokedAt != nil
}

func (s *Session) Logout(now time.Time) {
	s.RevokedAt = &now
}

func (s *Session) Extend(now time.Time) {
	s.ExpiresAt = GetExpireDate(now)
}

func NewSession(accountID uuid.UUID, refreshToken RefreshTokenHash, now time.Time) Session {
	session := Session{
		ID:               uuid.New(),
		AccountID:        accountID,
		RefreshTokenHash: refreshToken,
		CreatedAt:        now,
		RevokedAt:        nil,
	}
	session.ExpiresAt = GetExpireDate(session.CreatedAt)
	return session
}
