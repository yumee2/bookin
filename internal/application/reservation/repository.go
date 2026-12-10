package reservation

import (
	"context"
	"time"

	"yumee/booking/internal/domain/house"
	"yumee/booking/internal/domain/reservation"
)

type CreateParams struct {
	Stay             reservation.Stay
	HouseType        house.Type
	GuestPhoneNumber string
}

type Filters struct {
	Status  reservation.Status
	HouseID int
	From    *time.Time
	To      *time.Time
	Limit   int
	Offset  int
}

type ListResult struct {
	Reservations []reservation.Reservation
	Total        int64
	Limit        int
	Offset       int
}

type Repository interface {
	GetAvailability(ctx context.Context, stay reservation.Stay) (reservation.Availability, error)
	Create(ctx context.Context, params CreateParams) (*reservation.Reservation, error)
	Cancel(ctx context.Context, reservationID int) (*reservation.Reservation, error)
	List(ctx context.Context, filters Filters) (*ListResult, error)
}
