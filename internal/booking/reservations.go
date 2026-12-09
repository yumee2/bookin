package booking

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// Stay uses date-only values. Check-in is inclusive; check-out is exclusive.
type Stay struct {
	CheckIn    time.Time
	CheckOut   time.Time
	GuestCount int
}

type Availability map[HouseType]int

type ReservationRequest struct {
	HouseType        string `json:"house_type"`
	CheckIn          string `json:"check_in"`
	CheckOut         string `json:"check_out"`
	GuestCount       int    `json:"guest_count"`
	GuestPhoneNumber string `json:"guest_phone_number"`
}

// ReservationParams contains validated input for allocating an individual house.
type ReservationParams struct {
	Stay
	HouseType        HouseType
	GuestPhoneNumber string
}

// ReservationListParams contains raw admin query filters that still need validation.
type ReservationListParams struct {
	Status  string
	HouseID int
	From    string
	To      string
	Limit   int
	Offset  int
}

// ReservationFilters contains validated filters for a reservation listing.
type ReservationFilters struct {
	Status  ReservationStatus
	HouseID int
	From    *time.Time
	To      *time.Time
	Limit   int
	Offset  int
}

type ReservationList struct {
	Reservations []Reservation `json:"reservations"`
	Total        int64         `json:"total"`
	Limit        int           `json:"limit"`
	Offset       int           `json:"offset"`
}

type ReservationRepository interface {
	GetAvailability(ctx context.Context, stay Stay) (Availability, error)
	CreateReservation(ctx context.Context, params ReservationParams) (*Reservation, error)
	CancelReservation(ctx context.Context, reservationID int) (*Reservation, error)
	ListReservations(ctx context.Context, filters ReservationFilters) (*ReservationList, error)
}

func (b *BookingService) ListReservations(ctx context.Context, params ReservationListParams) (*ReservationList, error) {
	filters := ReservationFilters{Limit: params.Limit, Offset: params.Offset}
	if filters.Limit < 1 || filters.Limit > 100 || filters.Offset < 0 || params.HouseID < 0 {
		return nil, InvalidReservationQuery
	}
	if params.HouseID > 0 {
		filters.HouseID = params.HouseID
	}
	if params.Status != "" {
		filters.Status = ReservationStatus(strings.TrimSpace(params.Status))
		switch filters.Status {
		case Confirmed, Cancelled, Pending:
		default:
			return nil, fmt.Errorf("%w: status must be confirmed, cancelled, or pending", InvalidReservationQuery)
		}
	}
	if params.From != "" {
		from, err := time.Parse(time.DateOnly, params.From)
		if err != nil {
			return nil, fmt.Errorf("%w: from must be YYYY-MM-DD", InvalidReservationQuery)
		}
		filters.From = &from
	}
	if params.To != "" {
		to, err := time.Parse(time.DateOnly, params.To)
		if err != nil {
			return nil, fmt.Errorf("%w: to must be YYYY-MM-DD", InvalidReservationQuery)
		}
		filters.To = &to
	}
	if filters.From != nil && filters.To != nil && !filters.To.After(*filters.From) {
		return nil, fmt.Errorf("%w: to must be after from", InvalidReservationQuery)
	}
	return b.reservationRepo.ListReservations(ctx, filters)
}

func (b *BookingService) CancelReservation(ctx context.Context, reservationID int) (*Reservation, error) {
	if reservationID <= 0 {
		return nil, ReservationDoesNotExist
	}
	return b.reservationRepo.CancelReservation(ctx, reservationID)
}

func (b *BookingService) GetAvailability(ctx context.Context, checkIn, checkOut string, guests int) (Availability, error) {
	stay, err := b.parseStay(checkIn, checkOut, guests)
	if err != nil {
		return nil, err
	}
	return b.reservationRepo.GetAvailability(ctx, stay)
}

func (b *BookingService) CreateReservation(ctx context.Context, request ReservationRequest) (*Reservation, error) {
	houseType, err := ParseHouseType(request.HouseType)
	if err != nil {
		return nil, fmt.Errorf("%w: house_type must be standard or big", InvalidReservationData)
	}
	stay, err := b.parseStay(request.CheckIn, request.CheckOut, request.GuestCount)
	if err != nil {
		return nil, err
	}
	phone := strings.TrimSpace(request.GuestPhoneNumber)
	if phone == "" || utf8.RuneCountInString(phone) > 32 {
		return nil, fmt.Errorf("%w: guest_phone_number must contain 1 to 32 characters", InvalidReservationData)
	}
	return b.reservationRepo.CreateReservation(ctx, ReservationParams{
		Stay: stay, HouseType: houseType, GuestPhoneNumber: phone,
	})
}

func (b *BookingService) parseStay(checkIn, checkOut string, guests int) (Stay, error) {
	start, err := time.Parse(time.DateOnly, checkIn)
	if err != nil || start.Year() < 1 {
		return Stay{}, fmt.Errorf("%w: check_in must be YYYY-MM-DD", InvalidReservationData)
	}
	end, err := time.Parse(time.DateOnly, checkOut)
	if err != nil || end.Year() < 1 {
		return Stay{}, fmt.Errorf("%w: check_out must be YYYY-MM-DD", InvalidReservationData)
	}
	if !end.After(start) {
		return Stay{}, fmt.Errorf("%w: check_out must be after check_in", InvalidReservationData)
	}
	today := b.now().In(b.location).Format(time.DateOnly)
	if checkIn < today {
		return Stay{}, fmt.Errorf("%w: check_in cannot be before today at the property", InvalidReservationData)
	}
	if guests < 1 {
		return Stay{}, fmt.Errorf("%w: guest_count must be positive", InvalidReservationData)
	}
	return Stay{CheckIn: start, CheckOut: end, GuestCount: guests}, nil
}
