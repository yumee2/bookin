package postgres

import (
	"context"
	"fmt"

	"yumee/booking/internal/domain/house"

	"gorm.io/gorm"
)

// SeedHouses initializes this property's five houses only when inventory is empty.
func SeedHouses(ctx context.Context, db *gorm.DB) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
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
			{Type: house.TypeStandard, Capacity: 4, Open: true},
			{Type: house.TypeStandard, Capacity: 4, Open: true},
			{Type: house.TypeStandard, Capacity: 4, Open: true},
			{Type: house.TypeStandard, Capacity: 4, Open: true},
			{Type: house.TypeBig, Capacity: 8, Open: true},
		}
		return tx.Create(&houses).Error
	})
}
