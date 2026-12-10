package postgres

import (
	"fmt"
	"log"
	"os"

	"yumee/booking/migrations"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Open connects to PostgreSQL and applies the schema migrations.
func Open(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.New(log.New(os.Stderr, "", log.LstdFlags), logger.Config{
			LogLevel: logger.Warn, ParameterizedQueries: true,
		}),
	})
	if err != nil {
		return nil, err
	}
	if err := migrate(db); err != nil {
		if sqlDB, closeErr := db.DB(); closeErr == nil {
			_ = sqlDB.Close()
		}
		return nil, fmt.Errorf("migrate database: %w", err)
	}
	return db, nil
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
