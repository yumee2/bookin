package postgres

import "yumee/booking/internal/booking"

type HouseModel struct {
	ID       int               `gorm:"primaryKey"`
	Type     booking.HouseType `gorm:"type:text;not null"`
	Capacity int               `gorm:"not null"`
	Open     bool              `gorm:"not null;default:true"`
}

// To implement Tabler interaface and rename the table in postgres
func (HouseModel) TableName() string {
	return "houses"
}

func toHouseModel(h booking.House) HouseModel {
	return HouseModel{
		ID:       h.ID,
		Type:     h.Type,
		Capacity: h.Capacity,
		Open:     h.Open,
	}
}

func toHouse(m HouseModel) booking.House {
	return booking.House{
		ID:       m.ID,
		Type:     booking.HouseType(m.Type),
		Capacity: m.Capacity,
		Open:     m.Open,
	}
}
