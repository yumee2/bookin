package main

import (
	"errors"
	"log"
	"os"
	"yumee/booking/internal/adapters/httpapi"
	"yumee/booking/internal/adapters/postgres"
	adminauthapp "yumee/booking/internal/application/adminauth"
	houseapp "yumee/booking/internal/application/house"
	reservationapp "yumee/booking/internal/application/reservation"
	"yumee/booking/internal/config"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatalf("load .env: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := postgres.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect to postgres: %v", err)
	}

	houseRepository := postgres.NewHouseRepository(db)
	reservationRepository := postgres.NewReservationRepository(db)
	adminSessionRepository := postgres.NewAdminSessionRepository(db)
	houseService := houseapp.NewService(houseRepository)
	reservationService := reservationapp.NewService(reservationRepository, cfg.PropertyLocation)
	adminSessions := adminauthapp.NewService(adminSessionRepository, cfg.AdminLogin, cfg.AdminPassword)
	router := httpapi.NewRouter(houseService, reservationService, adminSessions)

	if err := router.Run(cfg.HTTPAddr); err != nil {
		log.Fatal(err)
	}
}
