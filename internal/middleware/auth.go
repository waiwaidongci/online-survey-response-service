package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"survey-api/internal/pkg/apperror"
	"survey-api/internal/pkg/jwtutil"
)

func AdminAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			respondUnauthorized(c)
			c.Abort()
			return
		}

		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		claims, err := jwtutil.Parse(secret, token)
		if err != nil {
			respondUnauthorized(c)
			c.Abort()
			return
		}

		c.Set("admin_username", claims.Username)
		c.Next()
	}
}

func respondUnauthorized(c *gin.Context) {
	c.JSON(http.StatusUnauthorized, apperror.Unauthorized("unauthorized", "missing or invalid token"))
}
