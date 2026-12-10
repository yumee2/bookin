package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	reservationapp "yumee/booking/internal/application/reservation"
	"yumee/booking/internal/domain/house"
	domain "yumee/booking/internal/domain/reservation"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var _ reservationapp.Repository = (*ReservationRepository)(nil)

type ReservationRepository struct {
	db *gorm.DB
}

func NewReservationRepository(db *gorm.DB) *ReservationRepository {
	return &ReservationRepository{db: db}
}

func overlappingReservations(db *gorm.DB, stay domain.Stay) *gorm.DB {
	return db.Model(&ReservationModel{}).
		Where("status IN ?", []string{string(domain.StatusConfirmed), string(domain.StatusPending)}).
		Where("check_in < ? AND check_out > ?", stay.CheckOut.Format(time.DateOnly), stay.CheckIn.Format(time.DateOnly))
}

func (r *ReservationRepository) GetAvailability(ctx context.Context, stay domain.Stay) (domain.Availability, error) {
	db := r.db.WithContext(ctx)
	conflicts := overlappingReservations(db, stay).Select("1").Where("reservations.house_id = houses.id")
	var counts []struct {
		Type  house.Type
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
	availability := domain.Availability{house.TypeStandard: 0, house.TypeBig: 0}
	for _, count := range counts {
		availability[count.Type] = count.Count
	}
	return availability, nil
}

func (r *ReservationRepository) Create(ctx context.Context, params reservationapp.CreateParams) (*domain.Reservation, error) {
	var candidates []HouseModel
	if err := r.db.WithContext(ctx).
		Where("type = ? AND capacity >= ? AND open = TRUE", params.HouseType, params.Stay.GuestCount).
		Order("id ASC").Find(&candidates).Error; err != nil {
		return nil, fmt.Errorf("find candidate houses: %w", err)
	}
	for _, candidate := range candidates {
		var model ReservationModel
		err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var currentHouse HouseModel
			err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("id = ? AND type = ? AND capacity >= ? AND open = TRUE", candidate.ID, params.HouseType, params.Stay.GuestCount).
				First(&currentHouse).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrNoHouseAvailable
			}
			if err != nil {
				return err
			}
			var count int64
			if err := overlappingReservations(tx, params.Stay).Where("house_id = ?", currentHouse.ID).Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				return domain.ErrNoHouseAvailable
			}
			model = ReservationModel{
				HouseID: currentHouse.ID, CheckIn: params.Stay.CheckIn, CheckOut: params.Stay.CheckOut,
				GuestCount: params.Stay.GuestCount, GuestPhoneNumber: params.GuestPhoneNumber,
				Status: string(domain.StatusConfirmed),
			}
			return tx.Omit(clause.Associations).Create(&model).Error
		}, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
		if errors.Is(err, domain.ErrNoHouseAvailable) || isOverlapConflict(err) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("create reservation: %w", err)
		}
		created := toReservation(model)
		return &created, nil
	}
	return nil, domain.ErrNoHouseAvailable
}

func (r *ReservationRepository) Cancel(ctx context.Context, reservationID int) (*domain.Reservation, error) {
	var model ReservationModel
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&model, reservationID).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrDoesNotExist
		} else if err != nil {
			return err
		}
		reservation := toReservation(model)
		if err := reservation.Cancel(); err != nil {
			return err
		}
		return tx.Model(&model).Update("status", string(reservation.Status)).Error
	})
	if err != nil {
		return nil, err
	}
	model.Status = string(domain.StatusCancelled)
	cancelled := toReservation(model)
	return &cancelled, nil
}

func (r *ReservationRepository) List(ctx context.Context, filters reservationapp.Filters) (*reservationapp.ListResult, error) {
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
	if err := query.Order("check_in ASC").Order("id ASC").Limit(filters.Limit).Offset(filters.Offset).Find(&models).Error; err != nil {
		return nil, fmt.Errorf("list reservations: %w", err)
	}
	reservations := make([]domain.Reservation, len(models))
	for i := range models {
		reservations[i] = toReservation(models[i])
	}
	return &reservationapp.ListResult{Reservations: reservations, Total: total, Limit: filters.Limit, Offset: filters.Offset}, nil
}

func isOverlapConflict(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23P01" && pgErr.ConstraintName == "reservations_no_overlap"
}
