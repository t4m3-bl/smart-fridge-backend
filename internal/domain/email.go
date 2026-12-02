package domain

import (
	"fmt"
	"net/mail"
	"strings"
)

type Email string

const MaxEmailLen = 254

func NewEmail(raw string) (Email, error) {
	raw = strings.ToLower(strings.TrimSpace(raw))
	if raw == "" || len(raw) > MaxEmailLen {
		return "", NewValidationErr("email", fmt.Sprintf("string is empty or longer than %v characters", MaxEmailLen))
	}

	addr, err := mail.ParseAddress(raw)
	if err != nil || addr.Address != raw || !strings.Contains(addr.Address, ".") {
		return "", NewValidationErr("email", "string is not an email address")
	}

	return Email(raw), nil
}
