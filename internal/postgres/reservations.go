package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
	"yumee/booking/internal/booking"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func overlappingReservations(db *gorm.DB, stay booking.Stay) *gorm.DB {
	return db.Model(&ReservationModel{}).
		Where("status IN ?", []string{string(booking.Confirmed), string(booking.Pending)}).
		Where("check_in < ? AND check_out > ?",
			stay.CheckOut.Format(time.DateOnly), stay.CheckIn.Format(time.DateOnly))
}

func (r *Repository) GetAvailability(ctx context.Context, stay booking.Stay) (booking.Availability, error) {
	db := r.db.WithContext(ctx)
	conflicts := overlappingReservations(db, stay).Select("1").Where("reservations.house_id = houses.id")
	var counts []struct {
		Type  booking.HouseType
		Count int
	}
	err := db.Model(&HouseModel{}).
		Select("type, COUNT(*) AS count").
		Where("capacity >= ?", stay.GuestCount).
		Where("NOT EXISTS (?)", conflicts).
		Group("type").Scan(&counts).Error
	if err != nil {
		return nil, fmt.Errorf("get availability: %w", err)
	}
	availability := booking.Availability{booking.HouseTypeStandart: 0, booking.HouseTypeBig: 0}
	for _, count := range counts {
		availability[count.Type] = count.Count
	}
	return availability, nil
}

func (r *Repository) CreateReservation(ctx context.Context, params booking.ReservationParams) (*booking.Reservation, error) {
	var candidates []HouseModel
	if err := r.db.WithContext(ctx).
		Where("type = ? AND capacity >= ?", params.HouseType, params.GuestCount).
		Order("id ASC").Find(&candidates).Error; err != nil {
		return nil, fmt.Errorf("find candidate houses: %w", err)
	}

	for _, candidate := range candidates {
		var model ReservationModel
		err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var house HouseModel
			err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("id = ? AND type = ? AND capacity >= ?", candidate.ID, params.HouseType, params.GuestCount).
				First(&house).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return booking.NoHouseAvailable
			}
			if err != nil {
				return err
			}
			var count int64
			if err := overlappingReservations(tx, params.Stay).
				Where("house_id = ?", house.ID).Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				return booking.NoHouseAvailable
			}
			model = ReservationModel{
				HouseID: house.ID, CheckIn: params.CheckIn, CheckOut: params.CheckOut,
				GuestCount: params.GuestCount, GuestPhoneNumber: params.GuestPhoneNumber,
				Status: string(booking.Confirmed),
			}
			return tx.Omit(clause.Associations).Create(&model).Error
		}, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
		if errors.Is(err, booking.NoHouseAvailable) || isOverlapConflict(err) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("create reservation: %w", err)
		}
		reservation := toReservation(model)
		return &reservation, nil
	}
	return nil, booking.NoHouseAvailable
}

func isOverlapConflict(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23P01" && pgErr.ConstraintName == "reservations_no_overlap"
}
