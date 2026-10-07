package secret

import (
	"errors"
	"fmt"

	"github.com/lavralex/sso/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

func HashPassword(raw string) (domain.PasswordHash, error){
	hash, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)
	if err != nil {
		return domain.PasswordHash(""), fmt.Errorf("hash password: %w", err)
	}
	return domain.PasswordHash(hash), nil
}

func CheckPassword(hash domain.PasswordHash, password string) (bool, error) {
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password));
	err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return false, nil
		}
		return false, fmt.Errorf("check password: %w", err)
	} 
	return true, nil
}