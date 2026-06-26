package models

import "github.com/google/uuid"

type User struct {
	ID    uuid.UUID
	Email string
}

func NewUser(email string) User {
	return User{
		ID:    uuid.New(),
		Email: email,
	}
}
