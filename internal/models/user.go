package models

import (
	"time"
)

type UserRole string

const (
	RoleAdmin UserRole = "admin"
	RoleUser  UserRole = "user"
)

type User struct {
	ID           int
	Username     string
	DisplayName  string
	PasswordHash string
	Role         UserRole
	UpdatedAt    time.Time
	CreatedAt    time.Time
}

type PasswordUpdateError struct {
	IncorrectPassword   bool
	ConfirmDoesNotMatch bool
	PasswordTooShort    bool
}

func (vErr PasswordUpdateError) Error() string {
	return "errors updating password"
}

func (err PasswordUpdateError) HasErrors() bool {
	return err != (PasswordUpdateError{})
}

type DisplayNameUpdateErr struct {
	DisplayNameTaken                 bool
	DisplayNameNotBetween1And64Chars bool
}

func (err DisplayNameUpdateErr) Error() string {
	return "errors updating display name"
}

func (err DisplayNameUpdateErr) HasErrors() bool {
	return err != (DisplayNameUpdateErr{})
}

type CreateUserError struct {
	UsernameMissing                  bool
	UsernameTaken                    bool
	DisplayNameNotBetween1And64Chars bool
	DisplayNameTaken                 bool
	PasswordTooShort                 bool
	ConfirmDoesNotMatch              bool
	RoleInvalid                      bool
}

func (err CreateUserError) Error() string {
	return "errors creating user"
}

func (err CreateUserError) HasErrors() bool {
	return err != (CreateUserError{})
}
