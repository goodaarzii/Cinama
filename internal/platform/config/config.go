package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
	"time"
)

type Config struct {
	AppEnv          string
	HTTPAddr        string
	ShutdownTimeout time.Duration

	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
	DBSSLMode  string

	JWTSecret         string
	JWTIssuer         string
	JWTAccessTokenTTL time.Duration
}

func Load() (Config, error) {
	jwtSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if len(jwtSecret) < 32 {
		return Config{}, errors.New("JWT_SECRET must be at least 32 characters")
	}

	jwtTTL, err := time.ParseDuration(
		getEnv("JWT_ACCESS_TOKEN_TTL", "15m"),
	)
	if err != nil || jwtTTL <= 0 {
		return Config{}, errors.New("invalid JWT_ACCESS_TOKEN_TTL")
	}

	cfg := Config{
		AppEnv:          getEnv("APP_ENV", "development"),
		HTTPAddr:        getEnv("HTTP_ADDR", ":8080"),
		ShutdownTimeout: 10 * time.Second,

		DBHost:     getEnv("DB_HOST", "127.0.0.1"),
		DBPort:     getEnv("DB_PORT", "5433"),
		DBName:     getEnv("DB_NAME", "cinama"),
		DBUser:     getEnv("DB_USER", ""),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		JWTSecret:         jwtSecret,
		JWTIssuer:         getEnv("JWT_ISSUER", "cinama-api"),
		JWTAccessTokenTTL: jwtTTL,
	}

	if cfg.DBUser == "" {
		return Config{}, errors.New("DB_USER is required")
	}

	if cfg.DBName == "" {
		return Config{}, errors.New("DB_NAME is required")
	}

	return cfg, nil
}

func (c Config) DatabaseURL() string {
	u := &url.URL{
		Scheme: "postgres",
		Host:   net.JoinHostPort(c.DBHost, c.DBPort),
		Path:   c.DBName,
	}

	u.User = url.UserPassword(c.DBUser, c.DBPassword)

	query := url.Values{}
	query.Set("sslmode", c.DBSSLMode)

	u.RawQuery = query.Encode()

	return u.String()
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))

	if value == "" {
		return fallback
	}

	return value
}

func (c Config) Validate() error {
	if c.HTTPAddr == "" {
		return errors.New("HTTP_ADDR is required")
	}

	if c.JWTIssuer == "" {
		return errors.New("JWT_ISSUER is required")
	}

	if len(c.JWTSecret) < 32 {
		return errors.New("JWT_SECRET must be at least 32 characters")
	}

	if c.JWTAccessTokenTTL <= 0 {
		return errors.New("JWT_ACCESS_TOKEN_TTL must be positive")
	}

	if c.DBHost == "" || c.DBPort == "" {
		return errors.New("database host and port are required")
	}

	if _, err := fmt.Sscanf(c.DBPort, "%d", new(int)); err != nil {
		return errors.New("invalid DB_PORT")
	}

	return nil
}
