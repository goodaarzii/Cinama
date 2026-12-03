package application

import (
	"strings"
	"unicode/utf8"

	"github.com/goodaarzii/Cinama/internal/modules/profiles/domain"
)

func normalizeProfileName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if !utf8.ValidString(name) {
		return "", domain.ErrInvalidProfileName
	}

	nameLength := utf8.RuneCountInString(name)
	if nameLength < 1 || nameLength > 50 {
		return "", domain.ErrInvalidProfileName
	}

	return name, nil
}
