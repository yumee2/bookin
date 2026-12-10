// Package contains a router to create a HTTP server
package httpapi

import (
	"github.com/gin-gonic/gin"
)

// NewRouter registers the booking API and the original house routes.
func NewRouter(houseService HouseService, reservationService ReservationService, adminSessions AdminSessionService) *gin.Engine {
	r := gin.Default()
	handler := NewHouseHandler(houseService)
	r.GET("/houses", handler.GetHouses)
	legacyAdmin := r.Group("")
	legacyAdmin.Use(AdminMiddleware(adminSessions))
	legacyAdmin.POST("/houses", handler.AddHouse)
	legacyAdmin.DELETE("/houses/:id", handler.RemoveHouse)
	legacyAdmin.POST("/houses/:id/open", handler.OpenHouse)
	legacyAdmin.POST("/houses/:id/close", handler.CloseHouse)

	v1 := r.Group("/api/v1")
	v1.POST("/admin/session", NewAdminSessionHandler(adminSessions).Create)
	v1.GET("/houses", handler.GetHouses)
	adminV1 := v1.Group("")
	adminV1.Use(AdminMiddleware(adminSessions))
	adminV1.POST("/houses", handler.AddHouse)
	adminV1.DELETE("/houses/:id", handler.RemoveHouse)
	adminV1.POST("/houses/:id/open", handler.OpenHouse)
	adminV1.POST("/houses/:id/close", handler.CloseHouse)
	reservations := NewReservationHandler(reservationService)
	adminV1.POST("/admin/reservations", reservations.CreateAdminReservation)
	adminV1.POST("/admin/reservations/:id/cancel", reservations.CancelReservation)
	adminV1.GET("/admin/reservations", reservations.ListReservations)
	v1.GET("/availability", reservations.GetAvailability)
	v1.POST("/reservations", reservations.CreateReservation)

	return r
}
