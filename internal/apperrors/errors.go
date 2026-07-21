package apperrors

import "errors"

var (
	ErrNotFound           = errors.New("not found")
	ErrForbidden          = errors.New("forbidden")
	ErrConflict           = errors.New("conflict")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrBadRequest         = errors.New("bad request")
	ErrUsernameTaken      = errors.New("username taken")
	ErrDisplayNameTaken   = errors.New("display name taken")
	ErrUserDoesNotExist   = errors.New("user does not exist")
)
