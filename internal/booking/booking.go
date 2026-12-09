package booking

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type HouseRepository interface {
	GetHouses(ctx context.Context) ([]House, error)
	AddHouse(ctx context.Context, houseType HouseType, capacity int) (*House, error)
	RemoveHouse(ctx context.Context, houseID int) error
	SetHouseOpen(ctx context.Context, houseID int, open bool) error
}

type BookingService struct {
	houseRepo       HouseRepository
	reservationRepo ReservationRepository
	location        *time.Location
	now             func() time.Time
}

type Repository interface {
	HouseRepository
	ReservationRepository
}

func NewBookingService(repo Repository, location *time.Location) *BookingService {
	if location == nil {
		location = time.UTC
	}
	return &BookingService{houseRepo: repo, reservationRepo: repo, location: location, now: time.Now}
}

func (b *BookingService) GetHouses(ctx context.Context) ([]House, error) {
	houses, err := b.houseRepo.GetHouses(ctx)
	if err != nil {
		return nil, err
	}

	return houses, nil
}

func (b *BookingService) AddHouse(ctx context.Context, houseTypeRaw string, capacity int) (*House, error) {
	houseType, err := ParseHouseType(houseTypeRaw)
	if err != nil {
		return nil, InvalidHouseData
	}

	if capacity <= 0 {
		return nil, InvalidHouseData
	}

	house, err := b.houseRepo.AddHouse(ctx, houseType, capacity)
	if err != nil {
		return nil, fmt.Errorf("add house: %w", err)
	}

	return house, nil
}

func (b *BookingService) RemoveHouse(ctx context.Context, houseID int) error {
	if houseID <= 0 {
		return HouseDoesNotExist
	}

	err := b.houseRepo.RemoveHouse(ctx, houseID)
	if err != nil {
		if errors.Is(err, HouseDoesNotExist) {
			return HouseDoesNotExist
		}
		return fmt.Errorf("remove house: %w", err)

	}

	return nil
}

func (b *BookingService) SetHouseOpen(ctx context.Context, houseID int, open bool) error {
	if houseID <= 0 {
		return HouseDoesNotExist
	}
	err := b.houseRepo.SetHouseOpen(ctx, houseID, open)
	if err != nil {
		return fmt.Errorf("set house availability: %w", err)
	}
	return nil
}
