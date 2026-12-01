package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lavralex/sso/internal/domain"
	"github.com/lavralex/sso/internal/service"
)

// SessionRepo persists sessions in PostgreSQL.
type SessionRepo struct {
	pool *pgxpool.Pool
}

// NewSessionRepo creates SessionRepo.
func NewSessionRepo(pool *pgxpool.Pool) *SessionRepo {
	return &SessionRepo{pool: pool}
}

// Create inserts session into storage.
func (r *SessionRepo) Create(ctx context.Context, session domain.Session) error {
	_, err := r.pool.Exec(
		ctx,
		`INSERT INTO sessions (id, account_id, refresh_token_hash, created_at, expires_at, revoked_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		session.ID,
		session.AccountID,
		string(session.RefreshTokenHash),
		session.CreatedAt,
		session.ExpiresAt,
		session.RevokedAt,
	)
	return err
}

// FindByTokenHash returns session by refresh token hash.
func (r *SessionRepo) FindByTokenHash(ctx context.Context, hash domain.RefreshTokenHash) (domain.Session, error) {
	var session domain.Session
	var tokenHash string
	var revokedAt *time.Time
	err := r.pool.QueryRow(
		ctx,
		`SELECT id, account_id, refresh_token_hash, created_at, expires_at, revoked_at
		 FROM sessions WHERE refresh_token_hash = $1`,
		string(hash),
	).Scan(
		&session.ID,
		&session.AccountID,
		&tokenHash,
		&session.CreatedAt,
		&session.ExpiresAt,
		&revokedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Session{}, service.ErrSessionNotFound
	}
	if err != nil {
		return domain.Session{}, err
	}
	session.RefreshTokenHash = domain.RefreshTokenHash(tokenHash)
	session.RevokedAt = revokedAt
	return session, nil
}

// Update updates existing session.
func (r *SessionRepo) Update(ctx context.Context, session domain.Session) error {
	result, err := r.pool.Exec(
		ctx,
		`UPDATE sessions
		 SET account_id = $1, refresh_token_hash = $2, created_at = $3, expires_at = $4, revoked_at = $5
		 WHERE id = $6`,
		session.AccountID,
		string(session.RefreshTokenHash),
		session.CreatedAt,
		session.ExpiresAt,
		session.RevokedAt,
		session.ID,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("Update session: %w", service.ErrSessionNotFound)
	}
	return nil
}
