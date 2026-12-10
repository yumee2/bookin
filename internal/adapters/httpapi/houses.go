package httpapi

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	domain "yumee/booking/internal/domain/house"

	"github.com/gin-gonic/gin"
)

type HouseRequest struct {
	Type     string `json:"type" binding:"required"`
	Capacity int    `json:"capacity" binding:"required,min=1"`
}

type HouseService interface {
	List(ctx context.Context) ([]domain.House, error)
	Create(ctx context.Context, houseTypeRaw string, capacity int) (*domain.House, error)
	Delete(ctx context.Context, houseID int) error
	SetOpen(ctx context.Context, houseID int, open bool) error
}

// maybe change to private later
type HouseHandler struct {
	houseService HouseService
}

func NewHouseHandler(service HouseService) HouseHandler {
	return HouseHandler{houseService: service}
}

func (h *HouseHandler) GetHouses(c *gin.Context) {
	houses, err := h.houseService.List(c.Request.Context())
	if err != nil {
		log.Default().Printf("get houses: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not get houses",
		})
		return
	}

	items := make([]gin.H, len(houses))
	for i := range houses {
		items[i] = houseJSON(&houses[i])
	}
	c.JSON(http.StatusOK, items)
}

func (h *HouseHandler) AddHouse(c *gin.Context) {
	var req HouseRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println("Error trying to parse json body creating a new house")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newHouse, err := h.houseService.Create(c.Request.Context(), req.Type, req.Capacity)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidData) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Provided data is not valid"})
		} else {
			log.Printf("create house: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create house"})
		}
		return
	}

	c.JSON(http.StatusCreated, houseJSON(newHouse))
}

func (h *HouseHandler) RemoveHouse(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "id must be > 0",
		})
		return
	}

	err = h.houseService.Delete(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrDoesNotExist) {
			log.Println("remove house: house not found")
			c.JSON(http.StatusNotFound, gin.H{
				"error": "House not found",
			})
		} else if errors.Is(err, domain.ErrHasReservations) {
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
	if err := h.houseService.SetOpen(c.Request.Context(), id, open); err != nil {
		switch {
		case errors.Is(err, domain.ErrDoesNotExist):
			c.JSON(http.StatusNotFound, gin.H{"error": "House not found"})
		case errors.Is(err, domain.ErrHasReservations):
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

func houseJSON(house *domain.House) gin.H {
	return gin.H{"id": house.ID, "type": house.Type, "capacity": house.Capacity, "open": house.Open}
}
