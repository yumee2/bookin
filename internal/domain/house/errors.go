package house

import "errors"

var (
	ErrDoesNotExist    = errors.New("house does not exist")
	ErrInvalidData     = errors.New("provided house data is invalid")
	ErrHasReservations = errors.New("house has reservations and cannot be changed")
)
