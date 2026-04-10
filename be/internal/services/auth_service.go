package services

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/reshap0318/go-boilerplate/internal/dtos"
	"github.com/reshap0318/go-boilerplate/internal/helpers"
	"github.com/reshap0318/go-boilerplate/internal/models"
)

// Claims represents JWT claims.
type Claims struct {
	UserID       uint     `json:"user_id"`
	Email        string   `json:"email"`
	Name         string   `json:"name"`
	Applications []string `json:"applications"`
	jwt.RegisteredClaims
}

// AuthValidateToken validates a JWT token and returns the claims.
func (s *Services) AuthValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, helpers.ErrInvalidToken
		}
		return s.cfg.PublicKey, nil
	})

	if err != nil {
		return nil, helpers.ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, helpers.ErrInvalidToken
	}

	if claims.ExpiresAt.Before(time.Now()) {
		return nil, helpers.ErrExpiredToken
	}

	return claims, nil
}

// AuthVerifyToken verifies JWT token and validates user exists with minimal DB queries.
// Returns user info only if both token and user are valid.
func (s *Services) AuthVerifyToken(tokenString string) (bool, *Claims, *dtos.UserDTO, error) {
	// Step 1: Verify JWT signature & expiration (no DB query)
	claims, err := s.AuthValidateToken(tokenString)
	if err != nil {
		return false, nil, nil, err
	}

	// Step 2: Check Redis cache first (fast)
	if s.RedisClient.IsCacheAvailable() {
		sessionKey := fmt.Sprintf("session:%d", claims.UserID)
		var cachedUserDTO dtos.UserDTO
		if err := s.RedisClient.GetJSON(sessionKey, &cachedUserDTO); err == nil {
			// Cache hit - user is valid
			return true, claims, &cachedUserDTO, nil
		}
	}

	// Step 3: Fallback to DB - only check user exists (minimal query)
	_, err = s.repo.User.FindByID(nil, claims.UserID)
	if err != nil {
		return false, claims, nil, helpers.ErrNotFound
	}

	// User valid - cache to Redis if available
	if s.RedisClient.IsCacheAvailable() {
		userWithApps, _ := s.repo.User.FindByID(nil, claims.UserID, "Applications")
		userDTO := dtos.ToUserDTO(userWithApps)
		sessionKey := fmt.Sprintf("session:%d", claims.UserID)
		_ = s.RedisClient.SetJSON(sessionKey, userDTO, s.cfg.Expiration)
		return true, claims, &userDTO, nil
	}

	return true, claims, nil, nil
}

// AuthLogin authenticates a user and returns tokens.
func (s *Services) AuthLogin(ctx context.Context, email, password string) (*dtos.LoginResponse, error) {
	s.Logger.LogStart("AuthLogin", "User login attempt: %s", email)

	user, err := s.repo.User.FindByEmail(email)
	if err != nil {
		s.Logger.LogStep("AuthLogin", "User not found: %s", email)
		s.Logger.LogEndWithError("AuthLogin", "Login failed - user not found")
		return nil, helpers.ErrInvalidCredential
	}

	s.Logger.LogStep("AuthLogin", "User found: %s", email)

	if !s.checkPassword(password, user.Password) {
		s.Logger.LogStep("AuthLogin", "Invalid password for user: %s", email)
		s.Logger.LogEndWithError("AuthLogin", "Login failed - invalid password")
		return nil, helpers.ErrInvalidCredential
	}

	s.Logger.LogStep("AuthLogin", "Password validated successfully")

	// Fetch applications
	applications := s.getUserApplications(user.ID)

	token, err := s.generateTokenWithClaims(user, applications)
	if err != nil {
		s.Logger.LogError("AuthLogin", "Failed to generate token: %v", err)
		s.Logger.LogEndWithError("AuthLogin", "Login failed - token generation error")
		return nil, err
	}

	s.Logger.LogStep("AuthLogin", "Access token generated")

	refreshToken, err := s.generateRefreshTokenWithClaims(user, applications)
	if err != nil {
		s.Logger.LogError("AuthLogin", "Failed to generate refresh token: %v", err)
		s.Logger.LogEndWithError("AuthLogin", "Login failed - refresh token generation error")
		return nil, err
	}

	s.Logger.LogStep("AuthLogin", "Refresh token generated")

	// Reload user with applications for response
	userWithApps, err := s.repo.User.FindByID(s.repo.User.DB, user.ID, "Applications")
	if err != nil {
		s.Logger.LogWarn("AuthLogin", "Failed to load user applications: %v", err)
		userWithApps = user
	}

	// Cache UserDTO to Redis with fallback
	if s.RedisClient.IsCacheAvailable() {
		userDTO := dtos.ToUserDTO(userWithApps)
		sessionKey := fmt.Sprintf("session:%d", userWithApps.ID)
		if err := s.RedisClient.SetJSON(sessionKey, userDTO, s.cfg.Expiration); err != nil {
			s.Logger.LogWarn("AuthLogin", "Failed to cache session to Redis: %v", err)
		} else {
			s.Logger.LogStep("AuthLogin", "Session cached to Redis")
		}
	}

	s.Logger.LogEnd("AuthLogin", "Login successful for user: %s", email)

	return &dtos.LoginResponse{
		Token:        token,
		RefreshToken: refreshToken,
		User:         dtos.ToUserDTO(userWithApps),
	}, nil
}

// AuthRefreshToken refreshes the access token using a refresh token.
func (s *Services) AuthRefreshToken(ctx context.Context, refreshToken string) (*dtos.LoginResponse, error) {
	s.Logger.LogStart("AuthRefreshToken", "Token refresh attempt")

	claims, err := s.AuthValidateToken(refreshToken)
	if err != nil {
		s.Logger.LogStep("AuthRefreshToken", "Invalid refresh token: %v", err)
		s.Logger.LogEndWithError("AuthRefreshToken", "Token refresh failed - invalid token")
		return nil, err
	}

	s.Logger.LogStep("AuthRefreshToken", "Refresh token validated")

	user, err := s.repo.User.FindByID(s.repo.User.DB, claims.UserID)
	if err != nil {
		s.Logger.LogStep("AuthRefreshToken", "User not found: %v", err)
		s.Logger.LogEndWithError("AuthRefreshToken", "Token refresh failed - user not found")
		return nil, helpers.ErrInvalidCredential
	}

	s.Logger.LogStep("AuthRefreshToken", "User found: %s", user.Email)

	// Fetch applications
	applications := s.getUserApplications(user.ID)

	token, err := s.generateTokenWithClaims(user, applications)
	if err != nil {
		s.Logger.LogError("AuthRefreshToken", "Failed to generate token: %v", err)
		s.Logger.LogEndWithError("AuthRefreshToken", "Token refresh failed - token generation error")
		return nil, err
	}

	s.Logger.LogStep("AuthRefreshToken", "Access token regenerated")

	newRefreshToken, err := s.generateRefreshTokenWithClaims(user, applications)
	if err != nil {
		s.Logger.LogError("AuthRefreshToken", "Failed to generate refresh token: %v", err)
		s.Logger.LogEndWithError("AuthRefreshToken", "Token refresh failed - refresh token generation error")
		return nil, err
	}

	s.Logger.LogStep("AuthRefreshToken", "Refresh token regenerated")
	s.Logger.LogEnd("AuthRefreshToken", "Token refreshed successfully for user: %s", user.Email)

	return &dtos.LoginResponse{
		Token:        token,
		RefreshToken: newRefreshToken,
		User:         dtos.ToUserDTO(user),
	}, nil
}

// AuthLogout handles user logout (client-side token clear).
func (s *Services) AuthLogout(ctx context.Context) error {
	// For stateless JWT, logout is handled client-side
	return nil
}

// Helper functions

func (s *Services) checkPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// getUserApplications fetches application names for a user
func (s *Services) getUserApplications(userID uint) []string {
	user, err := s.repo.User.FindByID(s.repo.User.DB, userID, "Applications")
	if err != nil {
		return []string{}
	}

	appSet := make(map[string]bool)
	for _, a := range user.Applications {
		appSet[a.Name] = true
	}

	var applications []string
	for name := range appSet {
		applications = append(applications, name)
	}

	if applications == nil {
		applications = []string{}
	}

	return applications
}

func (s *Services) generateTokenWithClaims(user *models.User, applications []string) (string, error) {
	claims := Claims{
		UserID:       user.ID,
		Email:        user.Email,
		Name:         user.Name,
		Applications: applications,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.cfg.Expiration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = s.cfg.JWKSKid
	return token.SignedString(s.cfg.PrivateKey)
}

func (s *Services) generateRefreshTokenWithClaims(user *models.User, applications []string) (string, error) {
	claims := Claims{
		UserID:       user.ID,
		Email:        user.Email,
		Name:         user.Name,
		Applications: applications,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.cfg.RefreshExp)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = s.cfg.JWKSKid
	return token.SignedString(s.cfg.PrivateKey)
}

// AuthForgetPassword generates a reset token and sends it via email.
func (s *Services) AuthForgetPassword(ctx context.Context, email string) error {
	s.Logger.LogStart("AuthForgetPassword", "Reset password request for: %s", email)

	user, err := s.repo.User.FindByEmail(email)
	if err != nil {
		s.Logger.LogStep("AuthForgetPassword", "User not found: %s", email)
		s.Logger.LogEndWithError("AuthForgetPassword", "Reset password failed - user not found")
		return helpers.ErrNotFound
	}

	s.Logger.LogStep("AuthForgetPassword", "User found: %s", email)

	frontendURL := helpers.GetEnv("APP_FE_URL", "http://localhost:3000")

	token, err := helpers.GenerateRandomString(32)
	if err != nil {
		s.Logger.LogError("AuthForgetPassword", "Failed to generate token: %v", err)
		s.Logger.LogEndWithError("AuthForgetPassword", "Reset password failed - token generation error")
		return err
	}

	s.Logger.LogStep("AuthForgetPassword", "Reset token generated")

	hashedToken, err := helpers.HashString(token)
	if err != nil {
		s.Logger.LogError("AuthForgetPassword", "Failed to hash token: %v", err)
		s.Logger.LogEndWithError("AuthForgetPassword", "Reset password failed - token hashing error")
		return err
	}

	s.Logger.LogStep("AuthForgetPassword", "Token hashed successfully")

	expiresAt := time.Now().Add(1 * time.Hour)

	passwordReset := &models.PasswordReset{
		Email:     user.Email,
		Token:     hashedToken,
		ExpiresAt: expiresAt,
		Used:      false,
	}

	if _, err := s.repo.PasswordReset.Create(nil, passwordReset); err != nil {
		s.Logger.LogError("AuthForgetPassword", "Failed to save reset token: %v", err)
		s.Logger.LogEndWithError("AuthForgetPassword", "Reset password failed - database error")
		return err
	}

	s.Logger.LogStep("AuthForgetPassword", "Reset token saved to database")

	resetURL := frontendURL + "/reset-password?token=" + token

	// Async email sending dengan logger
	go func() {
		if err := s.EmailClient.SendResetPasswordEmail(user.Email, token, resetURL); err != nil {
			s.Logger.LogError("AuthForgetPassword", "Failed to send reset email to %s: %v", user.Email, err)
		} else {
			s.Logger.LogStep("AuthForgetPassword", "Reset email sent successfully to %s", user.Email)
		}
	}()

	s.Logger.LogEnd("AuthForgetPassword", "Reset password request processed successfully")

	return nil
}

// AuthResetPassword validates token and resets user password.
func (s *Services) AuthResetPassword(ctx context.Context, token, newPassword string) error {
	// Hash token to find in database
	hashedToken, err := helpers.HashString(token)
	if err != nil {
		return helpers.ErrTokenInvalid
	}

	_, err = s.repo.TxManager.WithinTransactionWithResult(func(tx *gorm.DB) (interface{}, error) {
		// Find reset record by token (hashed)
		reset, err := s.repo.PasswordReset.FindByToken(hashedToken)
		if err != nil {
			return nil, helpers.ErrTokenInvalid
		}

		// Check if token is expired
		if reset.ExpiresAt.Before(time.Now()) {
			return nil, helpers.ErrTokenExpired
		}

		// Check if token already used
		if reset.Used {
			return nil, helpers.ErrTokenUsed
		}

		// Find user by email
		if _, err := s.repo.User.FindByEmail(reset.Email); err != nil {
			return nil, helpers.ErrNotFound
		}

		// Hash new password
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}

		// Update user password using generic Update
		if _, err := s.repo.User.Update(tx, &models.User{Email: reset.Email}, &models.User{Password: string(hashedPassword)}); err != nil {
			return nil, err
		}

		// Invalidate the token using generic Update
		if _, err := s.repo.PasswordReset.Update(tx, &models.PasswordReset{Token: reset.Token}, &models.PasswordReset{Used: true}); err != nil {
			return nil, err
		}

		return nil, nil
	})

	return err
}

// GetPrivateKey returns the RSA private key for signing.
func (s *Services) GetPrivateKey() *rsa.PrivateKey {
	return s.cfg.PrivateKey
}

// GetPublicKey returns the RSA public key for verification.
func (s *Services) GetPublicKey() *rsa.PublicKey {
	return s.cfg.PublicKey
}

// GetJWKSKid returns the JWKS key ID.
func (s *Services) GetJWKSKid() string {
	return s.cfg.JWKSKid
}

// GenerateJWKS generates a JWKS document from the loaded public key.
func (s *Services) GenerateJWKS() map[string]interface{} {
	pubKey := s.cfg.PublicKey
	return helpers.JWKS(pubKey.N.Bytes(), intToBytes(pubKey.E), s.cfg.JWKSKid)
}

// loadRSAKeys loads RSA keys from PEM files.
func loadRSAKeys() (*rsa.PrivateKey, *rsa.PublicKey, string) {
	keysDir := helpers.GetEnv("JWT_KEYS_DIR", "keys")
	kid := helpers.GetEnv("JWT_KEY_ID", "key-1")

	privateKeyPath := keysDir + "/private.pem"
	publicKeyPath := keysDir + "/public.pem"

	privateKey, err := loadPrivateKey(privateKeyPath)
	if err != nil {
		panic(fmt.Sprintf("failed to load private key: %v", err))
	}

	publicKey, err := loadPublicKey(publicKeyPath)
	if err != nil {
		panic(fmt.Sprintf("failed to load public key: %v", err))
	}

	return privateKey, publicKey, kid
}

// loadPrivateKey loads an RSA private key from a PEM file.
func loadPrivateKey(path string) (*rsa.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM")
	}

	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse key: %w", err)
	}

	return key, nil
}

// loadPublicKey loads an RSA public key from a PEM file.
func loadPublicKey(path string) (*rsa.PublicKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM")
	}

	pub, err := x509.ParsePKCS1PublicKey(block.Bytes)
	if err != nil {
		// Try PKIX format
		pkixPub, err2 := x509.ParsePKIXPublicKey(block.Bytes)
		if err2 != nil {
			return nil, fmt.Errorf("failed to parse key: %w", err)
		}
		rsaPub, ok := pkixPub.(*rsa.PublicKey)
		if !ok {
			return nil, fmt.Errorf("not an RSA public key")
		}
		return rsaPub, nil
	}

	return pub, nil
}

// intToBytes converts an int to a byte slice (big-endian).
func intToBytes(i int) []byte {
	buf := make([]byte, 4)
	buf[0] = byte(i >> 24)
	buf[1] = byte(i >> 16)
	buf[2] = byte(i >> 8)
	buf[3] = byte(i)

	for len(buf) > 1 && buf[0] == 0 {
		buf = buf[1:]
	}

	return buf
}
