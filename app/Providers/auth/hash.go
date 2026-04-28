package auth

import (
	"crypto/sha256"
	"encoding/hex"
)

// HashPassword hashes a password using SHA-256
func HashPassword(password string) (string, error) {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:]), nil
}

// CheckPasswordHash compares a password with a hash
func CheckPasswordHash(password, hash string) bool {
	expectedHash, _ := HashPassword(password)
	return expectedHash == hash
}
