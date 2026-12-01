package service

import (
	"context"
	"fmt"
	"time"

	"github.com/lavralex/sso/internal/domain"
	"github.com/lavralex/sso/internal/secret"
)

func Register(
	ctx context.Context,
	repo AccountRepository,
	name string,
	email string,
	password string,
) (domain.Account, error) {
	passwordHash, err := secret.HashPassword(password)
	if err != nil {
		return domain.Account{}, fmt.Errorf("Register hash password: %w", err)
	}
	account, err := domain.NewAccount(name, email, passwordHash, time.Now())
	if err != nil {
		return domain.Account{}, fmt.Errorf("Register domain account: %w", err)
	}
	err = repo.Create(ctx, account)
	if err != nil {
		return domain.Account{}, fmt.Errorf("Register repo account: %w", err)
	}
	return account, nil
}
