package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lavralex/sso/internal/domain"
)

// AccountRepo persists accounts in PostgreSQL.
type AccountRepo struct {
	pool *pgxpool.Pool
}

// NewAccountRepo creates AccountRepo.
func NewAccountRepo(pool *pgxpool.Pool) *AccountRepo {
	return &AccountRepo{pool: pool}
}

// Create inserts account into storage.
func (r *AccountRepo) Create(ctx context.Context, account domain.Account) error {
	_, err := r.pool.Exec(
		ctx,
		`INSERT INTO accounts (id, name, email, password_hash, created_at, is_banned, is_admin)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		account.ID,
		account.Name,
		account.Email,
		string(account.PasswordHash),
		account.CreatedAt,
		account.IsBanned,
		account.IsAdmin,
	)
	return err
}

// FindByEmail returns account by email.
func (r *AccountRepo) FindByEmail(ctx context.Context, email string) (domain.Account, error) {
	var account domain.Account
	var passwordHash string
	err := r.pool.QueryRow(
		ctx,
		`SELECT id, name, email, password_hash, created_at, is_banned, is_admin
		 FROM accounts WHERE email = $1`,
		email,
	).Scan(
		&account.ID,
		&account.Name,
		&account.Email,
		&passwordHash,
		&account.CreatedAt,
		&account.IsBanned,
		&account.IsAdmin,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Account{}, domain.ErrAccountNotFound
	}
	if err != nil {
		return domain.Account{}, err
	}
	account.PasswordHash = domain.PasswordHash(passwordHash)
	return account, nil
}

// FindByID returns account by ID.
func (r *AccountRepo) FindByID(ctx context.Context, id uuid.UUID) (domain.Account, error) {
	var account domain.Account
	var passwordHash string
	err := r.pool.QueryRow(
		ctx,
		`SELECT id, name, email, password_hash, created_at, is_banned, is_admin
		 FROM accounts WHERE id = $1`,
		id,
	).Scan(
		&account.ID,
		&account.Name,
		&account.Email,
		&passwordHash,
		&account.CreatedAt,
		&account.IsBanned,
		&account.IsAdmin,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Account{}, domain.ErrAccountNotFound
	}
	if err != nil {
		return domain.Account{}, err
	}
	account.PasswordHash = domain.PasswordHash(passwordHash)
	return account, nil
}
