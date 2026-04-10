package services

import (
	"crypto/rsa"
	"time"

	"github.com/reshap0318/go-boilerplate/internal/clients/email"
	"github.com/reshap0318/go-boilerplate/internal/database"
	"github.com/reshap0318/go-boilerplate/internal/helpers"
	"github.com/reshap0318/go-boilerplate/internal/repositories"
)

// JWTConfig holds JWT configuration.
type JWTConfig struct {
	Expiration     time.Duration
	RefreshExp     time.Duration
	CookieDomain   string
	CookieSecure   bool
	PrivateKey     *rsa.PrivateKey
	PublicKey      *rsa.PublicKey
	JWKSKid        string
}

// Services holds all service dependencies.
type Services struct {
	repo        *repositories.Repositories
	RedisClient *database.RedisCache
	EmailClient *email.EmailClient
	Logger      *helpers.Logger
	cfg         *JWTConfig
}

// GetCookieDomain returns the cookie domain setting.
func (s *Services) GetCookieDomain() string {
	return s.cfg.CookieDomain
}

// GetCookieSecure returns whether cookies should be secure.
func (s *Services) GetCookieSecure() bool {
	return s.cfg.CookieSecure
}

// NewServices creates and initializes all services.
func NewServices(repo *repositories.Repositories, redisClient *database.RedisCache, emailClient *email.EmailClient, logger *helpers.Logger) *Services {
	cookieDomain := helpers.GetEnv("JWT_COOKIE_DOMAIN", "")
	cookieSecureStr := helpers.GetEnv("JWT_COOKIE_SECURE", "true")
	cookieSecure := cookieSecureStr == "true" || cookieSecureStr == "1"

	// Load RSA keys
	privateKey, publicKey, kid := loadRSAKeys()

	return &Services{
		repo:        repo,
		RedisClient: redisClient,
		EmailClient: emailClient,
		Logger:      logger,
		cfg: &JWTConfig{
			Expiration:   time.Duration(helpers.GetEnvInt("JWT_EXPIRATION", 24)) * time.Hour,
			RefreshExp:   time.Duration(helpers.GetEnvInt("JWT_REFRESH_EXPIRATION", 168)) * time.Hour,
			CookieDomain: cookieDomain,
			CookieSecure: cookieSecure,
			PrivateKey:   privateKey,
			PublicKey:    publicKey,
			JWKSKid:      kid,
		},
	}
}
