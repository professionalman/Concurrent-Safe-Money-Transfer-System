package auth

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"payment-service/internal/jwtutil"
)

const (
	AuthenticatedUserIDKey        = "authenticated_user_id"
	AuthenticatedAccountNumberKey = "authenticated_account_number"
)

func Middleware() gin.HandlerFunc {
	return MiddlewareWithSecret(jwtutil.SecretFromEnv(), time.Now)
}

func MiddlewareWithSecret(secret string, now func() time.Time) gin.HandlerFunc {
	if now == nil {
		now = time.Now
	}
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			unauthorized(c)
			return
		}

		parts := strings.Fields(authHeader)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			unauthorized(c)
			return
		}

		claims, err := jwtutil.ParseToken(secret, parts[1], now())
		if err != nil {
			unauthorized(c)
			return
		}

		c.Set(AuthenticatedUserIDKey, claims.UserID)
		c.Set(AuthenticatedAccountNumberKey, claims.AccountNumber)
		c.Next()
	}
}

func unauthorized(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
}
