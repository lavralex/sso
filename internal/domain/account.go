package domain

import (
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

type PasswordHash string

type Account struct {
	ID uuid.UUID
	Name string
	Email string 
	PasswordHash PasswordHash
	CreatedAt time.Time
	IsBanned bool
	IsAdmin bool
}

var ErrIncorrectName = errors.New("incorrect name")
var ErrIncorrectEmail = errors.New("incorrect email")
var ErrIncorrectPasswordHash = errors.New("incorrect password hash")

var reName = regexp.MustCompile(`^[\p{L}\p{N}]([\p{L}\p{N} .'-]*[\p{L}\p{N}])?$`)
var reEmail = regexp.MustCompile(`^[a-z0-9._%+-]+@[a-z0-9-]+(\.[a-z0-9-]+)*\.[a-z]{2,}$`)

func isNameNotValid(name string) bool {
	nameLength := utf8.RuneCountInString(name)
	return !reName.MatchString(name) || nameLength > 64 || nameLength < 1
}

func isEmailNotValid(email string) bool {
	emailLength := utf8.RuneCountInString(email)
	return !reEmail.MatchString(email) || emailLength > 254
}

func NewAccount(
	name string,
	email string,
	passwordHash PasswordHash,
	now time.Time,
) (Account, error) {
	if isNameNotValid(name){
		return Account{}, ErrIncorrectName
	}
	email = strings.ToLower(email)
	if isEmailNotValid(email){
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
