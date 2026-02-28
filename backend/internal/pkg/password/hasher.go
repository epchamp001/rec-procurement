package password

import (
	"errors"
	"fmt"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/text/unicode/norm"
)

type PasswordHasher interface {
	Hash(password string) (string, error)
	Check(hashedPassword, password string) (bool, error)
}

type BCryptHasher struct {
	cost   int
	pepper string
}

func NewBCryptHasher(cost int, pepper string) PasswordHasher {
	if cost <= 0 {
		cost = bcrypt.DefaultCost
	}
	return &BCryptHasher{cost: cost, pepper: pepper}
}

const maxBcryptLen = 72

func (h *BCryptHasher) normalize(p string) string {
	return norm.NFC.String(p)
}

func (h *BCryptHasher) Hash(password string) (string, error) {
	p := h.normalize(password)
	if utf8.RuneCountInString(p) == 0 {
		return "", errors.New("password cannot be empty")
	}
	if len(p) > maxBcryptLen {
		return "", errors.New("password too long")
	}
	pep := p + h.pepper
	hashed, err := bcrypt.GenerateFromPassword([]byte(pep), h.cost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hashed), nil
}

func (h *BCryptHasher) Check(hash, password string) (bool, error) {
	p := h.normalize(password) + h.pepper
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(p))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return false, nil
	}
	return err == nil, err
}
