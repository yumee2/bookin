package postgres

import (
	"context"
	"errors"
	"fmt"

	houseapp "yumee/booking/internal/application/house"
	domain "yumee/booking/internal/domain/house"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var _ houseapp.Repository = (*HouseRepository)(nil)

type HouseRepository struct {
	db *gorm.DB
}

func NewHouseRepository(db *gorm.DB) *HouseRepository { return &HouseRepository{db: db} }

func (r *HouseRepository) List(ctx context.Context) ([]domain.House, error) {
	var models []HouseModel
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&models).Error; err != nil {
		return nil, fmt.Errorf("list houses: %w", err)
	}
	houses := make([]domain.House, len(models))
	for i := range models {
		houses[i] = toHouse(models[i])
	}
	return houses, nil
}

func (r *HouseRepository) Create(ctx context.Context, houseType domain.Type, capacity int) (*domain.House, error) {
	model := HouseModel{Type: houseType, Capacity: capacity, Open: true}
	if err := r.db.WithContext(ctx).Create(&model).Error; err != nil {
		return nil, fmt.Errorf("create house: %w", err)
	}
	house := toHouse(model)
	return &house, nil
}

func (r *HouseRepository) Delete(ctx context.Context, houseID int) error {
	result := r.db.WithContext(ctx).Where("id = ?", houseID).Delete(&HouseModel{})
	if result.Error != nil {
		var pgErr *pgconn.PgError
		if errors.As(result.Error, &pgErr) && pgErr.Code == "23503" {
			return domain.ErrHasReservations
		}
		return fmt.Errorf("delete house: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return domain.ErrDoesNotExist
	}
	return nil
}

func (r *HouseRepository) SetOpen(ctx context.Context, houseID int, open bool) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var model HouseModel
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&model, houseID).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrDoesNotExist
		} else if err != nil {
			return err
		}
		currentHouse := toHouse(model)
		hasActiveReservations := false
		if !open && currentHouse.Open {
			var count int64
			if err := tx.Model(&ReservationModel{}).
				Where("house_id = ? AND status IN ?", houseID, []string{"pending", "confirmed"}).
				Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				hasActiveReservations = true
			}
		}
		if err := currentHouse.SetOpen(open, hasActiveReservations); err != nil {
			return err
		}
		return tx.Model(&model).Update("open", currentHouse.Open).Error
	})
}
