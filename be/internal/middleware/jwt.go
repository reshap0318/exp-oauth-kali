package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/reshap0318/go-boilerplate/internal/services"
)

// JWTAuth returns a JWT authentication middleware.
// It verifies the token from Authorization header OR cookie using RS256 public key.
func JWTAuth(svcs *services.Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractToken(c)
		if token == "" {
			c.JSON(401, gin.H{
				"error": "Unauthorized: token required",
			})
			c.Abort()
			return
		}

		// Validate token with RS256 public key
		claims, err := svcs.AuthValidateToken(token)
		if err != nil {
			c.JSON(401, gin.H{
				"error": "Unauthorized: invalid or expired token",
			})
			c.Abort()
			return
		}

		// Set user info in context
		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("user_name", claims.Name)

		c.Next()
	}
}

// extractToken extracts JWT token from Authorization header or cookie.
// Priority: Authorization header > access_token cookie.
func extractToken(c *gin.Context) string {
	// 1. Try Authorization header first
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		parts := strings.Split(authHeader, " ")
		if len(parts) == 2 && parts[0] == "Bearer" {
			return parts[1]
		}
	}

	// 2. Fallback to access_token cookie
	token, _ := c.Cookie("access_token")
	if token != "" {
		return token
	}

	return ""
}
