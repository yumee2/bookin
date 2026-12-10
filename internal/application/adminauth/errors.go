package adminauth

import "errors"

var (
	ErrSessionNotFound    = errors.New("session not found")
	ErrInvalidCredentials = errors.New("invalid admin credentials")
)
