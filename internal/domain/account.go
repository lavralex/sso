// Package domain contains the Account and Session entities and their business rules.
package domain

import (
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// PasswordHash is a bcrypt hash of an account's password
type PasswordHash string

// Account represents a registered user with credentials and access flags.
type Account struct {
	ID           uuid.UUID
	Name         string
	Email        string
	PasswordHash PasswordHash
	CreatedAt    time.Time
	IsBanned     bool
	IsAdmin      bool
}

// ErrAccountNotFound is returned when no account matches the given email.
var ErrAccountNotFound = errors.New("account not found")

// ErrIncorrectName is returned when the account name fails validation.
var ErrIncorrectName = errors.New("incorrect name")

// ErrIncorrectEmail is returned when the account email fails validation.
var ErrIncorrectEmail = errors.New("incorrect email")

// ErrIncorrectPasswordHash is returned when the account's password hash is empty.
var ErrIncorrectPasswordHash = errors.New("incorrect password hash")

// reName - name: 1-64 characters [L]/[N], period, period-dash; no leading or trailing separator.
var reName = regexp.MustCompile(`^[\p{L}\p{N}]([\p{L}\p{N} .'-]*[\p{L}\p{N}])?$`)

// reEmail - email: local part + domain consisting of letters, numbers, hyphens, TLD ≥ 2 letters.
var reEmail = regexp.MustCompile(`^[a-z0-9._%+-]+@[a-z0-9-]+(\.[a-z0-9-]+)*\.[a-z]{2,}$`)

func isNameValid(name string) bool {
	nameLength := utf8.RuneCountInString(name)
	return reName.MatchString(name) && nameLength <= 64 && nameLength >= 1
}

func isEmailValid(email string) bool {
	emailLength := utf8.RuneCountInString(email)
	return reEmail.MatchString(email) && emailLength <= 254
}

// NewAccount creates an account after validating the name, email, and password hash.
func NewAccount(
	name string,
	email string,
	passwordHash PasswordHash,
	now time.Time,
) (Account, error) {
	if !isNameValid(name) {
		return Account{}, ErrIncorrectName
	}
	email = strings.ToLower(email)
	if !isEmailValid(email) {
		return Account{}, ErrIncorrectEmail
	}
	if len(passwordHash) == 0 {
		return Account{}, ErrIncorrectPasswordHash
	}
	return Account{
		ID:           uuid.New(),
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    now,
		IsBanned:     false,
		IsAdmin:      false,
	}, nil
}
