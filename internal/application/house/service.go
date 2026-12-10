package house

import (
	"context"
	"fmt"

	domain "yumee/booking/internal/domain/house"
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) List(ctx context.Context) ([]domain.House, error) {
	return s.repository.List(ctx)
}

func (s *Service) Create(ctx context.Context, typeName string, capacity int) (*domain.House, error) {
	houseType, err := domain.ParseType(typeName)
	if err != nil || capacity <= 0 {
		return nil, domain.ErrInvalidData
	}
	house, err := s.repository.Create(ctx, houseType, capacity)
	if err != nil {
		return nil, fmt.Errorf("create house: %w", err)
	}
	return house, nil
}

func (s *Service) Delete(ctx context.Context, houseID int) error {
	if houseID <= 0 {
		return domain.ErrDoesNotExist
	}
	if err := s.repository.Delete(ctx, houseID); err != nil {
		return fmt.Errorf("delete house: %w", err)
	}
	return nil
}

func (s *Service) SetOpen(ctx context.Context, houseID int, open bool) error {
	if houseID <= 0 {
		return domain.ErrDoesNotExist
	}
	if err := s.repository.SetOpen(ctx, houseID, open); err != nil {
		return fmt.Errorf("set house availability: %w", err)
	}
	return nil
}
