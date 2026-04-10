package helpers

import (
	"encoding/base64"
	"strconv"
	"strings"
)

// Base64RawURLEncode encodes bytes to base64 raw URL encoding (no padding).
func Base64RawURLEncode(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}

// JWKS returns a JWKS document from an RSA public key.
func JWKS(nBytes, eBytes []byte, kid string) map[string]interface{} {
	return map[string]interface{}{
		"keys": []map[string]interface{}{
			{
				"kty": "RSA",
				"use": "sig",
				"kid": kid,
				"alg": "RS256",
				"n":   Base64RawURLEncode(nBytes),
				"e":   Base64RawURLEncode(eBytes),
			},
		},
	}
}

// ParseUint parses a string to uint. Returns 0 if parsing fails.
func ParseUint(s string) uint {
	if val, err := strconv.ParseUint(strings.TrimSpace(s), 10, 64); err == nil {
		return uint(val)
	}
	return 0
}

// ParseUintOrDefault parses a string to uint or returns a default value.
func ParseUintOrDefault(s string, defaultValue uint) uint {
	if val, err := strconv.ParseUint(strings.TrimSpace(s), 10, 64); err == nil {
		return uint(val)
	}
	return defaultValue
}

// ParseInt parses a string to int. Returns 0 if parsing fails.
func ParseInt(s string) int {
	if val, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
		return val
	}
	return 0
}

// ParseIntOrDefault parses a string to int or returns a default value.
func ParseIntOrDefault(s string, defaultValue int) int {
	if val, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
		return val
	}
	return defaultValue
}

// ParseFloat64 parses a string to float64. Returns 0 if parsing fails.
func ParseFloat64(s string) float64 {
	if val, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil {
		return val
	}
	return 0
}

// ParseFloat64OrDefault parses a string to float64 or returns a default value.
func ParseFloat64OrDefault(s string, defaultValue float64) float64 {
	if val, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil {
		return val
	}
	return defaultValue
}

// ParseBool parses a string to bool. Returns false if parsing fails.
func ParseBool(s string) bool {
	if val, err := strconv.ParseBool(strings.TrimSpace(s)); err == nil {
		return val
	}
	return false
}

// ParseBoolOrDefault parses a string to bool or returns a default value.
func ParseBoolOrDefault(s string, defaultValue bool) bool {
	if val, err := strconv.ParseBool(strings.TrimSpace(s)); err == nil {
		return val
	}
	return defaultValue
}

// ToString converts any value to its string representation.
func ToString(v any) string {
	switch val := v.(type) {
	case string:
		return val
	case int:
		return strconv.Itoa(val)
	case int64:
		return strconv.FormatInt(val, 10)
	case uint:
		return strconv.FormatUint(uint64(val), 10)
	case uint64:
		return strconv.FormatUint(val, 10)
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(val)
	default:
		return ""
	}
}
