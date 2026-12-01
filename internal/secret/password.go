package secret

import (
	"errors"
	"fmt"

	"github.com/lavralex/sso/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

// HashPassword hashes a raw password.
func HashPassword(raw string) (domain.PasswordHash, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)
	if err != nil {
		return domain.PasswordHash(""), fmt.Errorf("hash password: %w", err)
	}
	return domain.PasswordHash(hash), nil
}

// CheckPassword reports whether a password match a hash.
func CheckPassword(hash domain.PasswordHash, password string) (bool, error) {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return false, nil
		}
		return false, fmt.Errorf("check password: %w", err)
	}
	return true, nil
}
