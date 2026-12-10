// Seed initializes the property's five houses in an empty database.
package main

import (
	"context"
	"errors"
	"log"
	"os"
	"time"
	"yumee/booking/internal/adapters/postgres"
	"yumee/booking/internal/config"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal("could not load .env")
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	db, err := postgres.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("initialize database: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := postgres.SeedHouses(ctx, db); err != nil {
		log.Fatal(err)
	}
	log.Print("created four standard houses (4 guests each) and one big house (8 guests)")
}
