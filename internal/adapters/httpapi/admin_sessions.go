package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"yumee/booking/internal/application/adminauth"

	"github.com/gin-gonic/gin"
)

const adminSessionCookieName = "admin_session"

type AdminSessionService interface {
	CreateSession(ctx context.Context, login, password string) (string, time.Time, error)
	ValidateSessionToken(ctx context.Context, token string) error
}

type AdminSessionHandler struct {
	service AdminSessionService
}

func NewAdminSessionHandler(service AdminSessionService) *AdminSessionHandler {
	return &AdminSessionHandler{service: service}
}

type createAdminSessionRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func (h *AdminSessionHandler) Create(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	var request createAdminSessionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid login request"})
		return
	}

	token, expiresAt, err := h.service.CreateSession(c.Request.Context(), request.Login, request.Password)
	if err != nil {
		if errors.Is(err, adminauth.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create admin session"})
		return
	}

	maxAge := int(time.Until(expiresAt).Seconds())
	if maxAge < 1 {
		maxAge = int(adminauth.SessionLifetime.Seconds())
	}
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(adminSessionCookieName, token, maxAge, "/", "", c.Request.TLS != nil, true)
	c.Status(http.StatusNoContent)
}
