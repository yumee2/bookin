package httpapi

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"yumee/booking/internal/booking"

	"github.com/gin-gonic/gin"
)

type HouseRequest struct {
	Type     string `json:"type" binding:"required"`
	Capacity int    `json:"capacity" binding:"required,min=1"`
}

type HouseService interface {
	GetHouses(ctx context.Context) ([]booking.House, error)
	AddHouse(ctx context.Context, houseTypeRaw string, capacity int) (*booking.House, error)
	RemoveHouse(ctx context.Context, houseID int) error
	SetHouseOpen(ctx context.Context, houseID int, open bool) error
}

// maybe change to private later
type HouseHandler struct {
	houseService HouseService
}

func NewHouseHandler(service HouseService) HouseHandler {
	return HouseHandler{houseService: service}
}

func (h *HouseHandler) GetHouses(c *gin.Context) {
	houses, err := h.houseService.GetHouses(c.Request.Context())
	if err != nil {
		log.Default().Printf("get houses: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not get houses",
		})
		return
	}

	c.JSON(http.StatusOK, houses)
}

func (h *HouseHandler) AddHouse(c *gin.Context) {
	var req HouseRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println("Error trying to parse json body creating a new house")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newHouse, err := h.houseService.AddHouse(c.Request.Context(), req.Type, req.Capacity)
	if err != nil {
		if errors.Is(err, booking.InvalidHouseData) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Provided data is not valid"})
		} else {
			log.Printf("create house: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create house"})
		}
		return
	}

	c.JSON(http.StatusCreated, newHouse)
}

func (h *HouseHandler) RemoveHouse(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "id must be > 0",
		})
		return
	}

	err = h.houseService.RemoveHouse(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, booking.HouseDoesNotExist) {
			log.Println("remove house: house not found")
			c.JSON(http.StatusNotFound, gin.H{
				"error": "House not found",
			})
		} else if errors.Is(err, booking.HouseHasReservations) {
			c.JSON(http.StatusConflict, gin.H{"error": "House has reservations and cannot be removed"})
		} else {
			log.Printf("remove house: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "could not remove house",
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

func (h *HouseHandler) SetHouseOpen(c *gin.Context, open bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id must be > 0"})
		return
	}
	if err := h.houseService.SetHouseOpen(c.Request.Context(), id, open); err != nil {
		switch {
		case errors.Is(err, booking.HouseDoesNotExist):
			c.JSON(http.StatusNotFound, gin.H{"error": "House not found"})
		case errors.Is(err, booking.HouseHasReservations):
			c.JSON(http.StatusConflict, gin.H{"error": "House has active reservations and cannot be closed"})
		default:
			log.Printf("set house availability: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not change house availability"})
		}
		return
	}
	status := "closed"
	if open {
		status = "open"
	}
	c.JSON(http.StatusOK, gin.H{"id": id, "open": open, "status": status})
}

func (h *HouseHandler) OpenHouse(c *gin.Context)  { h.SetHouseOpen(c, true) }
func (h *HouseHandler) CloseHouse(c *gin.Context) { h.SetHouseOpen(c, false) }
