package reservation

import (
	"time"

	"yumee/booking/internal/domain/house"
)

type Status string

const (
	StatusConfirmed Status = "confirmed"
	StatusCancelled Status = "cancelled"
	StatusPending   Status = "pending"
)

type Reservation struct {
	ID               int
	HouseID          int
	GuestPhoneNumber string
	CheckIn          time.Time
	CheckOut         time.Time
	GuestCount       int
	Status           Status
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (r *Reservation) Cancel() error {
	if r.Status != StatusPending && r.Status != StatusConfirmed {
		return ErrInvalidTransition
	}
	r.Status = StatusCancelled
	return nil
}

// Stay uses date-only values. Check-in is inclusive; check-out is exclusive.
type Stay struct {
	CheckIn    time.Time
	CheckOut   time.Time
	GuestCount int
}

type Availability map[house.Type]int
