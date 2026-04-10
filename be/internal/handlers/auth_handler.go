package handlers

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/reshap0318/go-boilerplate/internal/dtos"
	"github.com/reshap0318/go-boilerplate/internal/helpers"
)

const (
	accessTokenCookieName  = "access_token"
	refreshTokenCookieName = "refresh_token"
	userCookieName         = "user_data"
)

// setJWTCookies sets access and refresh tokens as HTTP-only cookies.
func (h *Handlers) setJWTCookies(c *gin.Context, accessToken, refreshToken string) {
	domain := h.svcs.GetCookieDomain()
	secure := h.svcs.GetCookieSecure()
	accessMaxAge := int(helpers.GetEnvInt("JWT_EXPIRATION", 24)) * 3600
	refreshMaxAge := int(helpers.GetEnvInt("JWT_REFRESH_EXPIRATION", 168)) * 3600

	// Access token cookie (httpOnly=true, JavaScript tidak bisa baca)
	c.SetCookie(accessTokenCookieName, accessToken, accessMaxAge, "/", domain, secure, true)

	// Refresh token cookie (httpOnly=true, JavaScript tidak bisa baca)
	c.SetCookie(refreshTokenCookieName, refreshToken, refreshMaxAge, "/", domain, secure, true)
}

// setUserDataCookie sets user data as a readable cookie (httpOnly=false).
func (h *Handlers) setUserDataCookie(c *gin.Context, user dtos.UserDTO) {
	domain := h.svcs.GetCookieDomain()
	secure := h.svcs.GetCookieSecure()
	maxAge := int(helpers.GetEnvInt("JWT_EXPIRATION", 24)) * 3600

	// Marshal user data to JSON
	userJSON, err := json.Marshal(user)
	if err != nil {
		return
	}

	// Base64 encode untuk aman di cookie
	userEncoded := base64.RawURLEncoding.EncodeToString(userJSON)

	// Set cookie (httpOnly=false agar bisa dibaca FE)
	c.SetCookie(userCookieName, userEncoded, maxAge, "/", domain, secure, false)
}

// clearUserDataCookie clears user data cookie.
func (h *Handlers) clearUserDataCookie(c *gin.Context) {
	domain := h.svcs.GetCookieDomain()
	secure := h.svcs.GetCookieSecure()
	c.SetCookie(userCookieName, "", -1, "/", domain, secure, false)
}

// clearJWTCookies clears JWT cookies on logout.
func (h *Handlers) clearJWTCookies(c *gin.Context) {
	domain := h.svcs.GetCookieDomain()
	secure := h.svcs.GetCookieSecure()

	// Clear cookies by setting empty value and maxAge = -1
	c.SetCookie(accessTokenCookieName, "", -1, "/", domain, secure, true)
	c.SetCookie(refreshTokenCookieName, "", -1, "/", domain, secure, true)
}

// AuthLogin handles user login.
func (h *Handlers) AuthLogin(c *gin.Context) {
	var req dtos.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(c, err.Error())
		return
	}

	response, err := h.svcs.AuthLogin(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		helpers.Unauthorized(c, err.Error())
		return
	}

	// Set tokens as cookies
	h.setJWTCookies(c, response.Token, response.RefreshToken)
	h.setUserDataCookie(c, response.User)

	// Return response with tokens (tokens are also in cookies)
	helpers.OK(c, "Login successful", response)
}

// AuthRefreshToken handles token refresh.
func (h *Handlers) AuthRefreshToken(c *gin.Context) {
	// Try to get refresh token from cookie first, then from request body
	refreshToken, _ := c.Cookie(refreshTokenCookieName)

	if refreshToken == "" {
		var req dtos.RefreshTokenRequest
		if err := c.ShouldBindJSON(&req); err == nil && req.RefreshToken != "" {
			refreshToken = req.RefreshToken
		}
	}

	if refreshToken == "" {
		helpers.Unauthorized(c, "Refresh token required")
		return
	}

	response, err := h.svcs.AuthRefreshToken(c.Request.Context(), refreshToken)
	if err != nil {
		helpers.Unauthorized(c, err.Error())
		return
	}

	// Set new tokens as cookies
	h.setJWTCookies(c, response.Token, response.RefreshToken)
	h.setUserDataCookie(c, response.User)

	// Return response with tokens
	helpers.OK(c, "Token refreshed successfully", response)
}

// AuthLogout handles user logout.
func (h *Handlers) AuthLogout(c *gin.Context) {
	h.clearJWTCookies(c)
	h.clearUserDataCookie(c)

	// Also invalidate Redis session if available
	userID, exists := c.Get("user_id")
	if exists && h.svcs.RedisClient.IsCacheAvailable() {
		sessionKey := "session:" + helpers.ToString(userID)
		h.svcs.RedisClient.Delete(sessionKey)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Logout successful",
	})
}

// AuthForgetPassword handles forget password request.
func (h *Handlers) AuthForgetPassword(c *gin.Context) {
	var req dtos.ForgetPasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(c, err.Error())
		return
	}

	if err := h.svcs.AuthForgetPassword(c.Request.Context(), req.Email); err != nil {
		if err == helpers.ErrNotFound {
			helpers.NotFound(c, "Email not found")
			return
		}
		helpers.InternalServerError(c, err.Error())
		return
	}

	helpers.OK(c, "Reset password email sent", nil)
}

// AuthResetPassword handles reset password request.
func (h *Handlers) AuthResetPassword(c *gin.Context) {
	var req dtos.ResetPasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(c, err.Error())
		return
	}

	if err := h.svcs.AuthResetPassword(c.Request.Context(), req.Token, req.NewPassword); err != nil {
		if err == helpers.ErrTokenInvalid || err == helpers.ErrTokenExpired || err == helpers.ErrTokenUsed {
			helpers.Unauthorized(c, err.Error())
			return
		}
		if err == helpers.ErrNotFound {
			helpers.NotFound(c, err.Error())
			return
		}
		helpers.InternalServerError(c, err.Error())
		return
	}

	helpers.OK(c, "Password has been reset successfully", nil)
}

// AuthVerifyToken handles POST /api/auth/verify
// Verifies JWT token from header or cookie, returns validity and user info.
func (h *Handlers) AuthVerifyToken(c *gin.Context) {
	// Get token from header or cookie
	token, _ := c.Cookie(accessTokenCookieName)
	if token == "" {
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" {
			parts := strings.Split(authHeader, " ")
			if len(parts) == 2 && parts[0] == "Bearer" {
				token = parts[1]
			}
		}
	}

	if token == "" {
		c.JSON(401, gin.H{
			"code":    401,
			"valid":   false,
			"message": "Token required",
		})
		return
	}

	valid, _, userDTO, err := h.svcs.AuthVerifyToken(token)
	if err != nil || !valid {
		c.JSON(401, gin.H{
			"code":    401,
			"valid":   false,
			"message": err.Error(),
		})
		return
	}

	response := gin.H{
		"valid": true,
	}
	if userDTO != nil {
		response["user"] = userDTO
	}

	helpers.OK(c, "Token is valid", response)
}

// AuthMe handles GET /api/auth/me.
func (h *Handlers) AuthMe(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		helpers.Unauthorized(c, "Invalid token")
		return
	}

	userDTO, err := h.svcs.UserGetByID(c.Request.Context(), userID.(uint))
	if err != nil {
		helpers.NotFound(c, "User not found")
		return
	}

	helpers.OK(c, "User info retrieved", userDTO)
}
