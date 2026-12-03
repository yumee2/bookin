// Package contains a router to create a HTTP server
package httpapi

import (
	"github.com/gin-gonic/gin"
)

type Service interface {
	HouseService
	ReservationService
}

// NewRouter registers the booking API and the original house routes.
func NewRouter(service Service) *gin.Engine {
	r := gin.Default()
	handler := NewHouseHandler(service)
	r.GET("/houses", handler.GetHouses)
	r.POST("/houses", handler.AddHouse)
	r.DELETE("/houses/:id", handler.RemoveHouse)

	v1 := r.Group("/api/v1")
	v1.GET("/houses", handler.GetHouses)
	v1.POST("/houses", handler.AddHouse)
	v1.DELETE("/houses/:id", handler.RemoveHouse)
	reservations := NewReservationHandler(service)
	v1.GET("/availability", reservations.GetAvailability)
	v1.POST("/reservations", reservations.CreateReservation)

	return r
}
