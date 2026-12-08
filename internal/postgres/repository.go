// This package provides functions to work with postgres repository
package postgres

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"
	"yumee/booking/internal/booking"
	"yumee/booking/migrations"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// maybe change to private later
type Repository struct {
	db *gorm.DB
}

// Init a repository and do the basic migrations
func NewRepository(dsn string) (*Repository, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.New(log.New(os.Stderr, "", log.LstdFlags), logger.Config{
			LogLevel: logger.Warn, ParameterizedQueries: true,
		}),
	})
	if err != nil {
		return nil, err
	}

	err = migrate(db)
	if err != nil {
		if sqlDB, closeErr := db.DB(); closeErr == nil {
			_ = sqlDB.Close()
		}
		return nil, fmt.Errorf("migrate database: %w", err)
	}

	return &Repository{db: db}, nil
}

func migrate(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(current_schema()), hashtext('bookin:migrations'))").Error; err != nil {
			return err
		}
		if err := tx.AutoMigrate(&HouseModel{}, &ReservationModel{}, &AdminSessionModel{}); err != nil {
			return err
		}
		return tx.Exec(migrations.ReservationOverlap).Error
	})
}

// Return all houses with ID and its type
func (r *Repository) GetHouses(ctx context.Context) ([]booking.House, error) {
	var houseModels []HouseModel

	if err := r.db.WithContext(ctx).Find(&houseModels).Error; err != nil {
		return nil, fmt.Errorf("get houses: %w", err)
	}

	houses := make([]booking.House, len(houseModels))

	for i, houseModel := range houseModels {
		houses[i] = toHouse(houseModel)
	}

	return houses, nil
}

// optional
func (r *Repository) AddHouse(ctx context.Context, houseType booking.HouseType, capacity int) (*booking.House, error) {
	houseModel := HouseModel{
		Type:     houseType,
		Capacity: capacity,
	}

	if err := r.db.WithContext(ctx).Create(&houseModel).Error; err != nil {
		return nil, fmt.Errorf("create houses: %w", err)
	}

	house := toHouse(houseModel)

	return &house, nil
}

// optional
func (r *Repository) RemoveHouse(ctx context.Context, houseID int) error {
	result := r.db.WithContext(ctx).Where("id = ?", houseID).Delete(&HouseModel{})
	if result.Error != nil {
		return fmt.Errorf("delete houses: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return booking.HouseDoesNotExist
	}

	return nil
}

func (r *Repository) GetReservations(ctx context.Context, from time.Time) ([]booking.Reservation, error) {
	var reservationsModel []ReservationModel

	if err := r.db.WithContext(ctx).
		Where("check_in >= ?", from.Format("2006-01-02")).
		Order("check_in asc").
		Find(&reservationsModel).Error; err != nil {
		return nil, fmt.Errorf("get reservations: %w", err)
	}

	reservations := make([]booking.Reservation, len(reservationsModel))

	for i, reservation := range reservationsModel {
		reservations[i] = toReservation(reservation)
	}

	return reservations, nil
}
