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
		Where("capacity >= ? AND open = TRUE", stay.GuestCount).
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
		Where("type = ? AND capacity >= ? AND open = TRUE", params.HouseType, params.GuestCount).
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

func (r *Repository) CancelReservation(ctx context.Context, reservationID int) (*booking.Reservation, error) {
	var model ReservationModel
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&model, reservationID).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return booking.ReservationDoesNotExist
		} else if err != nil {
			return err
		}
		if model.Status != string(booking.Pending) && model.Status != string(booking.Confirmed) {
			return booking.InvalidReservationTransition
		}
		return tx.Model(&model).Update("status", string(booking.Cancelled)).Error
	})
	if err != nil {
		return nil, err
	}
	model.Status = string(booking.Cancelled)
	reservation := toReservation(model)
	return &reservation, nil
}

func (r *Repository) ListReservations(ctx context.Context, filters booking.ReservationFilters) (*booking.ReservationList, error) {
	query := r.db.WithContext(ctx).Model(&ReservationModel{})
	if filters.Status != "" {
		query = query.Where("status = ?", filters.Status)
	}
	if filters.HouseID > 0 {
		query = query.Where("house_id = ?", filters.HouseID)
	}
	if filters.From != nil {
		query = query.Where("check_out > ?", filters.From.Format(time.DateOnly))
	}
	if filters.To != nil {
		query = query.Where("check_in < ?", filters.To.Format(time.DateOnly))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("count reservations: %w", err)
	}
	var models []ReservationModel
	if err := query.Order("check_in ASC").Order("id ASC").
		Limit(filters.Limit).Offset(filters.Offset).Find(&models).Error; err != nil {
		return nil, fmt.Errorf("list reservations: %w", err)
	}
	reservations := make([]booking.Reservation, len(models))
	for i := range models {
		reservations[i] = toReservation(models[i])
	}
	return &booking.ReservationList{
		Reservations: reservations, Total: total, Limit: filters.Limit, Offset: filters.Offset,
	}, nil
}

func isOverlapConflict(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23P01" && pgErr.ConstraintName == "reservations_no_overlap"
}
