package providers

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

// ─── Argon2id Parameters ───────────────────────────────────────────────────────

// Argon2Params holds the tuning parameters for Argon2id.
type Argon2Params struct {
	Memory      uint32 // KiB of memory to use
	Iterations  uint32 // number of passes over the memory
	Parallelism uint8  // number of threads
	SaltLength  uint32 // bytes of random salt
	KeyLength   uint32 // derived-key length in bytes
}

// DefaultArgon2Params returns Argon2id parameters read from environment
// variables, falling back to OWASP-recommended values when a variable is
// absent or contains an invalid number.
//
//	ARGON2_MEMORY      – KiB of memory  (default: 65536 = 64 MiB)
//	ARGON2_ITERATIONS  – passes         (default: 3)
//	ARGON2_PARALLELISM – threads        (default: 2)
//	ARGON2_SALT_LEN    – salt bytes     (default: 16)
//	ARGON2_KEY_LEN     – derived-key    (default: 32)
func DefaultArgon2Params() *Argon2Params {
	return &Argon2Params{
		Memory:      uint32(envUint("ARGON2_MEMORY", 65536)),
		Iterations:  uint32(envUint("ARGON2_ITERATIONS", 3)),
		Parallelism: uint8(envUint("ARGON2_PARALLELISM", 2)),
		SaltLength:  uint32(envUint("ARGON2_SALT_LEN", 16)),
		KeyLength:   uint32(envUint("ARGON2_KEY_LEN", 32)),
	}
}

// envUint reads key from the environment as an unsigned integer.
// Returns fallback if the variable is missing or cannot be parsed.
func envUint(key string, fallback uint64) uint64 {
	if raw := os.Getenv(key); raw != "" {
		if v, err := strconv.ParseUint(raw, 10, 64); err == nil {
			return v
		}
	}
	return fallback
}

// HashPassword derives and returns a PHC-style Argon2id hash string of the
// form:
//
//	$argon2id$v=19$m=<mem>,t=<iter>,p=<par>$<salt-b64>$<hash-b64>
func HashPassword(password string) (string, error) {
	p := DefaultArgon2Params()

	salt := make([]byte, p.SaltLength)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return "", fmt.Errorf("hashing: generate salt: %w", err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		p.Iterations,
		p.Memory,
		p.Parallelism,
		p.KeyLength,
	)

	encoded := fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		p.Memory,
		p.Iterations,
		p.Parallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	)
	return encoded, nil
}

// VerifyPassword checks whether the plain-text password matches the stored
// Argon2id encoded hash. Returns true on match, false on mismatch.
func VerifyPassword(password, encodedHash string) (bool, error) {
	p, salt, storedHash, err := decodeArgon2Hash(encodedHash)
	if err != nil {
		return false, err
	}

	computed := argon2.IDKey(
		[]byte(password),
		salt,
		p.Iterations,
		p.Memory,
		p.Parallelism,
		p.KeyLength,
	)

	// Constant-time comparison to prevent timing attacks.
	if len(computed) != len(storedHash) {
		return false, nil
	}
	var diff byte
	for i := range computed {
		diff |= computed[i] ^ storedHash[i]
	}
	return diff == 0, nil
}

// decodeArgon2Hash parses a PHC-style Argon2id hash string into its
// constituent parameters, salt, and raw hash bytes.
func decodeArgon2Hash(encoded string) (*Argon2Params, []byte, []byte, error) {
	parts := strings.Split(encoded, "$")
	// Expected format: ["", "argon2id", "v=19", "m=…,t=…,p=…", "<salt>", "<hash>"]
	if len(parts) != 6 {
		return nil, nil, nil, errors.New("hashing: invalid argon2id hash format")
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		return nil, nil, nil, fmt.Errorf("hashing: parse version: %w", err)
	}
	if version != argon2.Version {
		return nil, nil, nil, fmt.Errorf("hashing: incompatible argon2 version %d", version)
	}

	p := &Argon2Params{}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.Memory, &p.Iterations, &p.Parallelism); err != nil {
		return nil, nil, nil, fmt.Errorf("hashing: parse params: %w", err)
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return nil, nil, nil, fmt.Errorf("hashing: decode salt: %w", err)
	}
	p.SaltLength = uint32(len(salt))

	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return nil, nil, nil, fmt.Errorf("hashing: decode hash: %w", err)
	}
	p.KeyLength = uint32(len(hash))

	return p, salt, hash, nil
}

// ─── AES-256-GCM Encrypt / Decrypt ────────────────────────────────────────────

// Encrypt encrypts plaintext with AES-256-GCM using a 32-byte key and returns
// a URL-safe base64-encoded string of the form:  nonce || ciphertext.
//
// key must be exactly 32 bytes (AES-256).
func Encrypt(plaintext string, key []byte) (string, error) {
	if len(key) != 32 {
		return "", errors.New("encrypt: key must be 32 bytes for AES-256")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("encrypt: create cipher: %w", err)
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("encrypt: create GCM: %w", err)
	}

	nonce := make([]byte, aesGCM.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("encrypt: generate nonce: %w", err)
	}

	// Seal appends the ciphertext + authentication tag after nonce.
	ciphertext := aesGCM.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.URLEncoding.EncodeToString(ciphertext), nil
}

// Decrypt decodes and decrypts a base64-encoded ciphertext string produced by
// Encrypt. key must be the same 32-byte key used during encryption.
func Decrypt(encoded string, key []byte) (string, error) {
	if len(key) != 32 {
		return "", errors.New("decrypt: key must be 32 bytes for AES-256")
	}

	data, err := base64.URLEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("decrypt: decode base64: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("decrypt: create cipher: %w", err)
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("decrypt: create GCM: %w", err)
	}

	nonceSize := aesGCM.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("decrypt: ciphertext too short")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := aesGCM.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt: authentication failed: %w", err)
	}

	return string(plaintext), nil
}
