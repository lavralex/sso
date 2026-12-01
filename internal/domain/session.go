package domain

import (
	"time"

	"github.com/google/uuid"
)

const expireDuration = 30 * 24 * time.Hour

// RefreshTokenHash is the SHA-256 hash of a session's raw refresh token.
type RefreshTokenHash string

// Session represents a single login (one per device) and is the source of
// truth for issuing, extending, and revoking access independently of other sessions.
type Session struct {
	ID               uuid.UUID
	AccountID        uuid.UUID
	RefreshTokenHash RefreshTokenHash
	CreatedAt        time.Time
	ExpiresAt        time.Time
	RevokedAt        *time.Time
}

// GetExpireDate returns the expiration time for a session created at the given date.
func GetExpireDate(date time.Time) time.Time {
	return date.Add(expireDuration)
}

// IsExpired reports whether the session's expiration time is before checkTime.
func (s *Session) IsExpired(checkTime time.Time) bool {
	return s.ExpiresAt.Before(checkTime)
}

// IsRevoked reports whether the session has been revoked.
func (s *Session) IsRevoked() bool {
	return s.RevokedAt != nil
}

// Logout revokes the session at the given time.
func (s *Session) Logout(now time.Time) {
	s.RevokedAt = &now
}

// Extend pushes the session's expiration time forward from now.
func (s *Session) Extend(now time.Time) {
	s.ExpiresAt = GetExpireDate(now)
}

// NewSession creates a session for the given account with the provided refresh token hash.
func NewSession(accountID uuid.UUID, refreshToken RefreshTokenHash, now time.Time) Session {
	session := Session{
		ID:               uuid.New(),
		AccountID:        accountID,
		RefreshTokenHash: refreshToken,
		CreatedAt:        now,
		RevokedAt:        nil,
		ExpiresAt:        GetExpireDate(now),
	}
	return session
}
