package application

import (
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/goodaarzii/Cinama/internal/modules/identity/domain"
)

func normalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || len(email) > 254 || !utf8.ValidString(email) {
		return "", domain.ErrInvalidEmail
	}

	parsedEmail, err := mail.ParseAddress(email)
	if err != nil || parsedEmail.Address != email {
		return "", domain.ErrInvalidEmail
	}

	return email, nil
}

func validatePassword(password string) error {
	passwordLength := utf8.RuneCountInString(password)
	if !utf8.ValidString(password) || passwordLength < 12 || passwordLength > 128 {
		return domain.ErrInvalidPassword
	}

	return nil
}
