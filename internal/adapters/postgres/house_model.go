package postgres

import "yumee/booking/internal/domain/house"

type HouseModel struct {
	ID       int        `gorm:"primaryKey"`
	Type     house.Type `gorm:"type:text;not null"`
	Capacity int        `gorm:"not null"`
	Open     bool       `gorm:"not null;default:true"`
}

// To implement Tabler interaface and rename the table in postgres
func (HouseModel) TableName() string {
	return "houses"
}

func toHouseModel(h house.House) HouseModel {
	return HouseModel{
		ID:       h.ID,
		Type:     h.Type,
		Capacity: h.Capacity,
		Open:     h.Open,
	}
}

func toHouse(m HouseModel) house.House {
	return house.House{
		ID:       m.ID,
		Type:     house.Type(m.Type),
		Capacity: m.Capacity,
		Open:     m.Open,
	}
}
