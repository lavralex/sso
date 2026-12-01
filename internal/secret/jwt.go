// Package secret handles password hashing and refresh token generation and hashing,
// jwt signs and verifies HS256-signed JSON Web Tokens.
package secret

import (
	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Claims represents the data necessary for session.
type Claims struct {
	SessionID uuid.UUID `json:"sid"`
	IsAdmin   bool      `json:"adm"`
	IsBanned  bool      `json:"bn"`
	jwt.RegisteredClaims
}

// MakeSignedJWT makes a new token using the HS256 method.
func MakeSignedJWT(claims Claims, secret string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", err
	}
	return signedToken, nil
}

// CheckJWT verifies the token's signature, algorithm, and expiration,
// and returns the parsed token with its claims.
func CheckJWT(tokenString string, secret string) (*jwt.Token, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&Claims{},
		func(_ *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil {
		return nil, err
	}
	return token, nil
}
