package httpapi

import (
	"errors"
	"net/http"

	"yumee/booking/internal/booking"

	"github.com/gin-gonic/gin"
)

func AdminMiddleware(sessions AdminSessionService) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		token, err := c.Cookie(adminSessionCookieName)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "admin authentication required"})
			c.Abort()
			return
		}

		if err := sessions.ValidateSessionToken(c.Request.Context(), token); err != nil {
			if errors.Is(err, booking.SessionNotFound) {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "admin authentication required"})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "could not validate admin session"})
			}
			c.Abort()
			return
		}
		c.Next()
	}
}
