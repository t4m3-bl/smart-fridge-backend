package domain

import (
	"uuid"
)

type UserID uuid.UUID

type User struct {
	ID           UserID
	Email        Email
	PasswordHash string
	Identities   []Identity
}

func NewUser(email Email) *User {
	return &User{
		ID:         UserID(uuid.NewV7()),
		Email:      email,
		Identities: make([]Identity, 0),
	}
}

func (u *User) SetPasswordHash(hash string) error {
	if u.PasswordHash == "" {
		return NewValidationErr("password_hash", "must not be empty")
	}

	u.PasswordHash = hash
	return nil
}

func (u *User) HasPassword() bool {
	return u.PasswordHash != ""
}

func (u *User) HasIdentity(p Provider) bool {
	for _, identity := range u.Identities {
		if p == identity.Provider {
			return true
		}
	}

	return false
}

func (u *User) AddIdentity(p Provider, providerUserID string) error {
	if !p.IsValid() {
		return NewValidationErr("identity", "invalid provider")
	}

	if u.HasIdentity(p) {
		return ErrAlreadyExists
	}

	identity, err := NewIdentity(p, providerUserID)
	if err != nil {
		return err
	}

	u.Identities = append(u.Identities, *identity)
	return nil
}
