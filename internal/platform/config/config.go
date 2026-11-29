package config

import (
	"net"
	"net/url"
	"os"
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
}

func Load() Config {
	return Config{
		AppEnv:          getEnv("APP_ENV", "development"),
		HTTPAddr:        getEnv("HTTP_ADDR", ":8080"),
		ShutdownTimeout: 10 * time.Second,

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBName:     getEnv("DB_NAME", "cinama"),
		DBUser:     getEnv("DB_USER", "cinama"),
		DBPassword: getEnv("DB_PASSWORD", "cinama_dev_password"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),
	}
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
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}
