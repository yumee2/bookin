// Package migrations embeds SQL applied after the GORM model migrations.
package migrations

import _ "embed"

// ReservationOverlap prevents active reservations from overlapping for a house.
//
//go:embed 0001_reservation_overlap.sql
var ReservationOverlap string
