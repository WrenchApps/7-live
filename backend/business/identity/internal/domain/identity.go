package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

var Invalid = errors.New("invalid input")
var Unauthorized = errors.New("unauthorized")

type Account struct {
	ID           int64
	Salt, Digest []byte
}
type Session struct {
	Email     string    `json:"email"`
	ExpiresAt time.Time `json:"expiresAt"`
}

var emailPattern = regexp.MustCompile(`^[a-z0-9_+%-]+(\.[a-z0-9_+%-]+)*@[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)

func Email(raw string) (string, error) {
	e := strings.ToLower(strings.TrimSpace(raw))
	if len(e) > 254 || !emailPattern.MatchString(e) {
		return "", Invalid
	}
	return e, nil
}
func derive(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, 32)
}
func NewAccount(password, confirmation string) (Account, error) {
	n := utf8.RuneCountInString(password)
	if n < 15 || n > 128 || password != confirmation {
		return Account{}, Invalid
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return Account{}, err
	}
	return Account{Salt: salt, Digest: derive(password, salt)}, nil
}
func (a Account) Matches(password string) bool {
	// Keep the expensive step even when the account was not found.
	if a.ID == 0 {
		a.Salt = make([]byte, 16)
	}
	return subtle.ConstantTimeCompare(derive(password, a.Salt), a.Digest) == 1 && a.ID != 0
}
func TokenHash(raw string) []byte { sum := sha256.Sum256([]byte(raw)); return sum[:] }
