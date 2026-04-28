package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort       string
	AppTimezone   string
	DBDriver      string
	DBHost        string
	DBPort        string
	DBUser        string
	DBPassword    string
	DBName        string
	RedisAddr     string
	RedisPassword string
	JWTSecret     string

	// Argon2id tuning — loaded from ARGON2_* env vars
	Argon2Memory      uint32 // KiB of memory  (ARGON2_MEMORY)
	Argon2Iterations  uint32 // passes          (ARGON2_ITERATIONS)
	Argon2Parallelism uint8  // threads         (ARGON2_PARALLELISM)
	Argon2SaltLen     uint32 // salt bytes      (ARGON2_SALT_LEN)
	Argon2KeyLen      uint32 // derived-key len (ARGON2_KEY_LEN)

	// OAuth provider credentials
	GoogleClientID     string // GOOGLE_CLIENT_ID
	GitHubClientID     string // GITHUB_CLIENT_ID
	GitHubClientSecret string // GITHUB_CLIENT_SECRET

	// TLS / HTTPS — loaded from SSL_* env vars
	SSLEnabled bool   // SSL_ENABLED  (true|false)
	SSLCert    string // SSL_CERT      path to certificate file  (default: ssl/server.crt)
	SSLKey     string // SSL_KEY       path to private-key file  (default: ssl/server.key)
	HTTPSPort  string // HTTPS_PORT    TLS listener port          (default: 8443)
	HTTPPort   string // HTTP_PORT     plain-HTTP redirect port   (default: same as APP_PORT)

	// Mailer — loaded from MAIL_* env vars
	MailHost     string // MAIL_HOST      SMTP server host
	MailPort     string // MAIL_PORT      SMTP server port (default: 587)
	MailUsername string // MAIL_USERNAME  SMTP auth username / sender address
	MailPassword string // MAIL_PASSWORD  SMTP auth password
	MailFromName string // MAIL_FROM_NAME display name for outgoing emails

	// Frontend URL used to build password-reset links
	FrontendURL string // FRONTEND_URL  (default: http://localhost:3000)
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system env vars")
	}

	return &Config{
		AppPort:       getEnv("APP_PORT", "8080"),
		AppTimezone:   getEnv("APP_TIMEZONE", "Asia/Bangkok"),
		DBDriver:      getEnv("DB_DRIVER", "postgres"),
		DBHost:        getEnv("DB_HOST", "localhost"),
		DBPort:        getEnv("DB_PORT", "5432"),
		DBUser:        getEnv("DB_USER", "usr"),
		DBPassword:    getEnv("DB_PASSWORD", "password"),
		DBName:        getEnv("DB_NAME", "gin_web_push"),
		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		JWTSecret:     getEnv("JWT_SECRET", "super-secret-key"),

		// Argon2id — OWASP defaults if not set in env
		Argon2Memory:      uint32(getEnvUint("ARGON2_MEMORY", 65536)), // 64 MiB
		Argon2Iterations:  uint32(getEnvUint("ARGON2_ITERATIONS", 3)),
		Argon2Parallelism: uint8(getEnvUint("ARGON2_PARALLELISM", 2)),
		Argon2SaltLen:     uint32(getEnvUint("ARGON2_SALT_LEN", 16)),
		Argon2KeyLen:      uint32(getEnvUint("ARGON2_KEY_LEN", 32)),

		// OAuth provider credentials
		GoogleClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
		GitHubClientID:     getEnv("GITHUB_CLIENT_ID", ""),
		GitHubClientSecret: getEnv("GITHUB_CLIENT_SECRET", ""),

		// TLS / HTTPS
		SSLEnabled: getEnvBool("SSL_ENABLED", false),
		SSLCert:    getEnv("SSL_CERT", "ssl/server.crt"),
		SSLKey:     getEnv("SSL_KEY", "ssl/server.key"),
		HTTPSPort:  getEnv("HTTPS_PORT", "8443"),
		HTTPPort:   getEnv("HTTP_PORT", ""), // falls back to APP_PORT when blank

		// Mailer
		MailHost:     getEnv("MAIL_HOST", "smtp.mailtrap.io"),
		MailPort:     getEnv("MAIL_PORT", "587"),
		MailUsername: getEnv("MAIL_USERNAME", ""),
		MailPassword: getEnv("MAIL_PASSWORD", ""),
		MailFromName: getEnv("MAIL_FROM_NAME", "Web Push API"),

		FrontendURL: getEnv("FRONTEND_URL", "http://localhost:3000"),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

// getEnvUint reads an env variable as an unsigned integer, falling back to
// the provided default if the variable is absent or cannot be parsed.
func getEnvUint(key string, fallback uint64) uint64 {
	if raw, exists := os.LookupEnv(key); exists {
		if v, err := strconv.ParseUint(raw, 10, 64); err == nil {
			return v
		}
		log.Printf("[config] %s=%q is not a valid uint, using default %d", key, raw, fallback)
	}
	return fallback
}

// getEnvBool reads an env variable as a boolean ("true"|"1"|"yes" → true).
func getEnvBool(key string, fallback bool) bool {
	if raw, exists := os.LookupEnv(key); exists {
		switch raw {
		case "true", "1", "yes", "on":
			return true
		case "false", "0", "no", "off":
			return false
		default:
			log.Printf("[config] %s=%q is not a valid bool, using default %v", key, raw, fallback)
		}
	}
	return fallback
}
