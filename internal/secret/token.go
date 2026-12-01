package secret

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"

	"github.com/lavralex/sso/internal/domain"
)

// NewRawToken generates a raw token.
func NewRawToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("new row token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// HashToken hashes a raw token.
func HashToken(raw string) domain.RefreshTokenHash {
	sum := sha256.Sum256([]byte(raw))
	return domain.RefreshTokenHash(hex.EncodeToString(sum[:]))
}
