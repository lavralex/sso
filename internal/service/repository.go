package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/lavralex/sso/internal/domain"
)

// ErrEmailTaken returns when email is already registered.
var ErrEmailTaken = errors.New("email is already taken")

// ErrInvalidCredentials returns when email or password is incorrect.
var ErrInvalidCredentials = errors.New("invalid credentials")

// AccountRepository persists and retrieves accounts.
type AccountRepository interface {
	Create(context.Context, domain.Account) error
	FindByEmail(context.Context, string) (domain.Account, error)
	FindByID(context.Context, uuid.UUID) (domain.Account, error)
}

// SessionRepository persists, retrieves, and updates sessions.
type SessionRepository interface {
	Create(context.Context, domain.Session) error
	FindByTokenHash(context.Context, domain.RefreshTokenHash) (domain.Session, error)
	Update(context.Context, domain.Session) error
}
