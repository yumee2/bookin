package postgres

import (
	"context"
	"fmt"
	"yumee/booking/internal/booking"

	"gorm.io/gorm"
)

// SeedHouses initializes this property's inventory only when the house table is empty.
func (r *Repository) SeedHouses(ctx context.Context) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("LOCK TABLE houses IN EXCLUSIVE MODE").Error; err != nil {
			return err
		}
		var count int64
		if err := tx.Model(&HouseModel{}).Count(&count).Error; err != nil {
			return err
		}
		if count != 0 {
			return fmt.Errorf("houses already exist; inventory was left unchanged")
		}
		houses := []HouseModel{
			{Type: booking.HouseTypeStandart, Capacity: 4},
			{Type: booking.HouseTypeStandart, Capacity: 4},
			{Type: booking.HouseTypeStandart, Capacity: 4},
			{Type: booking.HouseTypeStandart, Capacity: 4},
			{Type: booking.HouseTypeBig, Capacity: 8},
		}
		return tx.Create(&houses).Error
	})
}
