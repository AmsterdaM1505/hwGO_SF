package config

import (
	"os"
	"strconv"
)

type Config struct {
	DBDSN      string
	JWTSecret  string
	SMTPHost   string
	SMTPPort   int
	SMTPUser   string
	SMTPPass   string
	AESKey     string // для шифрования карт (или PGP)
	HMACSecret string
	LogLevel   string
}

func Load() *Config {
	smtpPort := 25
	if p := os.Getenv("SMTP_PORT"); p != "" {
		if n, err := strconv.Atoi(p); err == nil {
			smtpPort = n
		}
	}
	return &Config{
		DBDSN:      getEnv("DB_DSN", "postgres://postgres:postgres@localhost/bank?sslmode=disable"),
		JWTSecret:  getEnv("JWT_SECRET", "supersecret"),
		SMTPHost:   getEnv("SMTP_HOST", "localhost"),
		SMTPPort:   smtpPort,
		SMTPUser:   getEnv("SMTP_USER", "test@test.com"),
		SMTPPass:   getEnv("SMTP_PASS", "test@test.com"),
		AESKey:     getEnv("AES_KEY", "0123456789abcdef0123456789abcdef"),
		HMACSecret: getEnv("HMAC_SECRET", "hmacsecret"),
		LogLevel:   getEnv("LOG_LEVEL", "info"),
	}
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
