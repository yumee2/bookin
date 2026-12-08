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
func NewRouter(service Service, adminSessions AdminSessionService) *gin.Engine {
	r := gin.Default()
	handler := NewHouseHandler(service)
	r.GET("/houses", handler.GetHouses)
	legacyAdmin := r.Group("")
	legacyAdmin.Use(AdminMiddleware(adminSessions))
	legacyAdmin.POST("/houses", handler.AddHouse)
	legacyAdmin.DELETE("/houses/:id", handler.RemoveHouse)

	v1 := r.Group("/api/v1")
	v1.POST("/admin/session", NewAdminSessionHandler(adminSessions).Create)
	v1.GET("/houses", handler.GetHouses)
	adminV1 := v1.Group("")
	adminV1.Use(AdminMiddleware(adminSessions))
	adminV1.POST("/houses", handler.AddHouse)
	adminV1.DELETE("/houses/:id", handler.RemoveHouse)
	reservations := NewReservationHandler(service)
	v1.GET("/availability", reservations.GetAvailability)
	v1.POST("/reservations", reservations.CreateReservation)

	return r
}
