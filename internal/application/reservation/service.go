package reservation

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"yumee/booking/internal/domain/house"
	domain "yumee/booking/internal/domain/reservation"
)

type Service struct {
	repository Repository
	location   *time.Location
	now        func() time.Time
}

type CreateInput struct {
	HouseType        string
	CheckIn          string
	CheckOut         string
	GuestCount       int
	GuestPhoneNumber string
}

type ListInput struct {
	Status  string
	HouseID int
	From    string
	To      string
	Limit   int
	Offset  int
}

func NewService(repository Repository, location *time.Location) *Service {
	if location == nil {
		location = time.UTC
	}
	return &Service{repository: repository, location: location, now: time.Now}
}

func (s *Service) GetAvailability(ctx context.Context, checkIn, checkOut string, guests int) (domain.Availability, error) {
	stay, err := s.parseStay(checkIn, checkOut, guests)
	if err != nil {
		return nil, err
	}
	return s.repository.GetAvailability(ctx, stay)
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*domain.Reservation, error) {
	houseType, err := house.ParseType(input.HouseType)
	if err != nil {
		return nil, fmt.Errorf("%w: house_type must be standard or big", domain.ErrInvalidData)
	}
	stay, err := s.parseStay(input.CheckIn, input.CheckOut, input.GuestCount)
	if err != nil {
		return nil, err
	}
	phone := strings.TrimSpace(input.GuestPhoneNumber)
	if phone == "" || utf8.RuneCountInString(phone) > 32 {
		return nil, fmt.Errorf("%w: guest_phone_number must contain 1 to 32 characters", domain.ErrInvalidData)
	}
	return s.repository.Create(ctx, CreateParams{Stay: stay, HouseType: houseType, GuestPhoneNumber: phone})
}

func (s *Service) Cancel(ctx context.Context, reservationID int) (*domain.Reservation, error) {
	if reservationID <= 0 {
		return nil, domain.ErrDoesNotExist
	}
	return s.repository.Cancel(ctx, reservationID)
}

func (s *Service) List(ctx context.Context, input ListInput) (*ListResult, error) {
	filters := Filters{Limit: input.Limit, Offset: input.Offset}
	if filters.Limit < 1 || filters.Limit > 100 || filters.Offset < 0 || input.HouseID < 0 {
		return nil, domain.ErrInvalidQuery
	}
	filters.HouseID = input.HouseID
	if input.Status != "" {
		filters.Status = domain.Status(strings.TrimSpace(input.Status))
		switch filters.Status {
		case domain.StatusConfirmed, domain.StatusCancelled, domain.StatusPending:
		default:
			return nil, fmt.Errorf("%w: status must be confirmed, cancelled, or pending", domain.ErrInvalidQuery)
		}
	}
	if input.From != "" {
		from, err := time.Parse(time.DateOnly, input.From)
		if err != nil {
			return nil, fmt.Errorf("%w: from must be YYYY-MM-DD", domain.ErrInvalidQuery)
		}
		filters.From = &from
	}
	if input.To != "" {
		to, err := time.Parse(time.DateOnly, input.To)
		if err != nil {
			return nil, fmt.Errorf("%w: to must be YYYY-MM-DD", domain.ErrInvalidQuery)
		}
		filters.To = &to
	}
	if filters.From != nil && filters.To != nil && !filters.To.After(*filters.From) {
		return nil, fmt.Errorf("%w: to must be after from", domain.ErrInvalidQuery)
	}
	return s.repository.List(ctx, filters)
}

func (s *Service) parseStay(checkIn, checkOut string, guests int) (domain.Stay, error) {
	start, err := time.Parse(time.DateOnly, checkIn)
	if err != nil || start.Year() < 1 {
		return domain.Stay{}, fmt.Errorf("%w: check_in must be YYYY-MM-DD", domain.ErrInvalidData)
	}
	end, err := time.Parse(time.DateOnly, checkOut)
	if err != nil || end.Year() < 1 {
		return domain.Stay{}, fmt.Errorf("%w: check_out must be YYYY-MM-DD", domain.ErrInvalidData)
	}
	if !end.After(start) {
		return domain.Stay{}, fmt.Errorf("%w: check_out must be after check_in", domain.ErrInvalidData)
	}
	today := s.now().In(s.location).Format(time.DateOnly)
	if checkIn < today {
		return domain.Stay{}, fmt.Errorf("%w: check_in cannot be before today at the property", domain.ErrInvalidData)
	}
	if guests < 1 {
		return domain.Stay{}, fmt.Errorf("%w: guest_count must be positive", domain.ErrInvalidData)
	}
	return domain.Stay{CheckIn: start, CheckOut: end, GuestCount: guests}, nil
}
