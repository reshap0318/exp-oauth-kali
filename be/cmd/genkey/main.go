package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	defaultKeysDir = "keys"
	defaultKid     = "key-1"
)

func main() {
	// Determine keys directory
	keysDir := getEnv("JWT_KEYS_DIR", defaultKeysDir)

	// Create keys directory if not exists
	if err := os.MkdirAll(keysDir, 0755); err != nil {
		log.Fatalf("Error creating keys directory: %v", err)
	}

	// Generate RSA key pair
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		log.Fatalf("Error generating RSA key pair: %v", err)
	}

	// Save private key
	privateKeyPath := filepath.Join(keysDir, "private.pem")
	if err := savePEMKey(privateKeyPath, x509.MarshalPKCS1PrivateKey(privateKey), "RSA PRIVATE KEY"); err != nil {
		log.Fatalf("Error saving private key: %v", err)
	}

	// Save public key
	publicKeyPath := filepath.Join(keysDir, "public.pem")
	if err := savePEMKey(publicKeyPath, x509.MarshalPKCS1PublicKey(&privateKey.PublicKey), "RSA PUBLIC KEY"); err != nil {
		log.Fatalf("Error saving public key: %v", err)
	}

	// Generate and save JWKS
	jwks := generateJWKSDoc(&privateKey.PublicKey, defaultKid)
	jwksPath := filepath.Join(keysDir, "jwks.json")
	if err := saveJWKS(jwksPath, jwks); err != nil {
		log.Fatalf("Error saving JWKS: %v", err)
	}

	fmt.Println("✅ RSA key pair and JWKS generated successfully!")
	fmt.Printf("📁 Private key: %s\n", privateKeyPath)
	fmt.Printf("📁 Public key:  %s\n", publicKeyPath)
	fmt.Printf("📁 JWKS file:   %s\n", jwksPath)
	fmt.Printf("🔑 Key ID (kid): %s\n", defaultKid)
	fmt.Println()
	fmt.Println("⚠️  IMPORTANT: Add .gitignore for keys/ directory to protect private key!")
}

// savePEMKey saves a key in PEM format
func savePEMKey(path string, keyBytes []byte, keyType string) error {
	keyFile, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer keyFile.Close()

	keyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  keyType,
		Bytes: keyBytes,
	})

	if _, err := keyFile.Write(keyPEM); err != nil {
		return fmt.Errorf("failed to write key: %w", err)
	}

	return nil
}

// generateJWKSDoc generates a JWKS document from an RSA public key
func generateJWKSDoc(publicKey *rsa.PublicKey, kid string) map[string]interface{} {
	nBytes := publicKey.N.Bytes()
	eBytes := intToBytes(publicKey.E)

	return map[string]interface{}{
		"keys": []map[string]interface{}{
			{
				"kty": "RSA",
				"use": "sig",
				"kid": kid,
				"alg": "RS256",
				"n":   base64.RawURLEncoding.EncodeToString(nBytes),
				"e":   base64.RawURLEncoding.EncodeToString(eBytes),
			},
		},
	}
}

// intToBytes converts an int to a byte slice (big-endian, minimum 1 byte)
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

// saveJWKS saves JWKS to a JSON file
func saveJWKS(path string, jwks map[string]interface{}) error {
	data, err := json.MarshalIndent(jwks, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JWKS: %w", err)
	}

	return os.WriteFile(path, data, 0644)
}

// getEnv retrieves environment variable or returns default
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Self-test on init: verify RS256 works
func init() {
	privateKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	now := jwt.NewNumericDate(time.Now())

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"sub": "test",
		"iat": now,
	})
	tokenString, _ := token.SignedString(privateKey)

	parsed, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		return &privateKey.PublicKey, nil
	})
	if err != nil || !parsed.Valid {
		log.Fatal("❌ Self-test failed: RS256 signing/verification failed")
	}
}
