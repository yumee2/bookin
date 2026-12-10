package house

import (
	"context"

	"yumee/booking/internal/domain/house"
)

type Repository interface {
	List(ctx context.Context) ([]house.House, error)
	Create(ctx context.Context, houseType house.Type, capacity int) (*house.House, error)
	Delete(ctx context.Context, houseID int) error
	SetOpen(ctx context.Context, houseID int, open bool) error
}
