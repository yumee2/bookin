package reservation

import "errors"

var (
	ErrInvalidData       = errors.New("invalid reservation data")
	ErrInvalidQuery      = errors.New("invalid reservation list filters")
	ErrNoHouseAvailable  = errors.New("no house is available for the requested type, dates and guest count")
	ErrDoesNotExist      = errors.New("reservation does not exist")
	ErrInvalidTransition = errors.New("reservation cannot transition to the requested status")
)
