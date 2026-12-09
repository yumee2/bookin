package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"
	"yumee/booking/internal/booking"

	"github.com/gin-gonic/gin"
)

type ReservationService interface {
	GetAvailability(ctx context.Context, checkIn, checkOut string, guests int) (booking.Availability, error)
	CreateReservation(ctx context.Context, request booking.ReservationRequest) (*booking.Reservation, error)
	CancelReservation(ctx context.Context, reservationID int) (*booking.Reservation, error)
	ListReservations(ctx context.Context, params booking.ReservationListParams) (*booking.ReservationList, error)
}

type ReservationHandler struct {
	service ReservationService
}

func NewReservationHandler(service ReservationService) *ReservationHandler {
	return &ReservationHandler{service: service}
}

func (h *ReservationHandler) GetAvailability(c *gin.Context) {
	guests, err := strconv.Atoi(c.Query("guests"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "guests must be a positive integer"})
		return
	}
	availability, err := h.service.GetAvailability(c.Request.Context(), c.Query("check_in"), c.Query("check_out"), guests)
	if err != nil {
		writeReservationError(c, err)
		return
	}
	c.JSON(http.StatusOK, availability)
}

func (h *ReservationHandler) ListReservations(c *gin.Context) {
	houseID, err := queryInt(c, "house_id", 0)
	if err != nil || (c.Query("house_id") != "" && houseID <= 0) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "house_id must be a positive integer"})
		return
	}
	limit, err := queryInt(c, "limit", 50)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be an integer from 1 to 100"})
		return
	}
	offset, err := queryInt(c, "offset", 0)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "offset must be a non-negative integer"})
		return
	}
	result, err := h.service.ListReservations(c.Request.Context(), booking.ReservationListParams{
		Status: c.Query("status"), HouseID: houseID, From: c.Query("from"), To: c.Query("to"),
		Limit: limit, Offset: offset,
	})
	if err != nil {
		if errors.Is(err, booking.InvalidReservationQuery) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list reservations"})
		}
		return
	}
	items := make([]gin.H, len(result.Reservations))
	for i := range result.Reservations {
		items[i] = reservationJSON(&result.Reservations[i])
	}
	c.JSON(http.StatusOK, gin.H{
		"reservations": items, "total": result.Total, "limit": result.Limit, "offset": result.Offset,
	})
}

func queryInt(c *gin.Context, key string, defaultValue int) (int, error) {
	value := c.Query(key)
	if value == "" {
		return defaultValue, nil
	}
	return strconv.Atoi(value)
}

func (h *ReservationHandler) CreateReservation(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16*1024)
	var request booking.ReservationRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid reservation JSON"})
		return
	}
	reservation, err := h.service.CreateReservation(c.Request.Context(), request)
	if err != nil {
		writeReservationError(c, err)
		return
	}
	writeReservation(c, http.StatusCreated, reservation)
}

func (h *ReservationHandler) CreateAdminReservation(c *gin.Context) { h.CreateReservation(c) }

func (h *ReservationHandler) CancelReservation(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id must be > 0"})
		return
	}
	reservation, err := h.service.CancelReservation(c.Request.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, booking.ReservationDoesNotExist):
			c.JSON(http.StatusNotFound, gin.H{"error": "Reservation not found"})
		case errors.Is(err, booking.InvalidReservationTransition):
			c.JSON(http.StatusConflict, gin.H{"error": "Reservation status does not allow cancellation"})
		default:
			writeReservationError(c, err)
		}
		return
	}
	writeReservation(c, http.StatusOK, reservation)
}

func writeReservation(c *gin.Context, status int, reservation *booking.Reservation) {
	c.JSON(status, reservationJSON(reservation))
}

func reservationJSON(reservation *booking.Reservation) gin.H {
	// Stay dates are calendar dates; audit timestamps are UTC instants.
	return gin.H{
		"id": reservation.ID, "house_id": reservation.HouseID,
		"check_in": reservation.CheckIn.Format(time.DateOnly), "check_out": reservation.CheckOut.Format(time.DateOnly),
		"guest_count": reservation.GuestCount, "guest_phone_number": reservation.GuestPhoneNumber,
		"status": reservation.Status, "created_at": reservation.CreatedAt.UTC(), "updated_at": reservation.UpdatedAt.UTC(),
	}
}

func writeReservationError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, booking.InvalidReservationData):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, booking.NoHouseAvailable):
		c.JSON(http.StatusConflict, gin.H{"error": booking.NoHouseAvailable.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not process reservation request"})
	}
}
