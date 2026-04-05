package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort        string
	DBHost         string
	DBPort         string
	DBUser         string
	DBPassword     string
	DBName         string
	DBSSLMode      string
	AuthCookieName string
	SessionTTLHour int
}

func Load() (*Config, error) {
	envPath, err := findEnvPath()
	if err != nil {
		return nil, err
	}
	if err := godotenv.Load(envPath); err != nil {
		return nil, fmt.Errorf(".env file is required: %w", err)
	}

	appPort, err := getRequiredEnv("APP_PORT")
	if err != nil {
		return nil, err
	}
	dbHost, err := getRequiredEnv("DB_HOST")
	if err != nil {
		return nil, err
	}
	dbPort, err := getRequiredEnv("DB_PORT")
	if err != nil {
		return nil, err
	}
	dbUser, err := getRequiredEnv("DB_USER")
	if err != nil {
		return nil, err
	}
	dbPassword, err := getRequiredEnv("DB_PASSWORD")
	if err != nil {
		return nil, err
	}
	dbName, err := getRequiredEnv("DB_NAME")
	if err != nil {
		return nil, err
	}
	dbSSLMode, err := getRequiredEnv("DB_SSLMODE")
	if err != nil {
		return nil, err
	}
	authCookieName, err := getRequiredEnv("AUTH_COOKIE_NAME")
	if err != nil {
		return nil, err
	}
	sessionTTLStr, err := getRequiredEnv("SESSION_TTL_HOURS")
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		AppPort:        appPort,
		DBHost:         dbHost,
		DBPort:         dbPort,
		DBUser:         dbUser,
		DBPassword:     dbPassword,
		DBName:         dbName,
		DBSSLMode:      dbSSLMode,
		AuthCookieName: authCookieName,
	}

	sessionTTL, err := strconv.Atoi(sessionTTLStr)
	if err != nil || sessionTTL <= 0 {
		return nil, fmt.Errorf("invalid SESSION_TTL_HOURS: %s", sessionTTLStr)
	}
	cfg.SessionTTLHour = sessionTTL

	return cfg, nil
}

func (c *Config) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		c.DBName,
		c.DBSSLMode,
	)
}

func getRequiredEnv(key string) (string, error) {
	val := os.Getenv(key)
	if val == "" {
		return "", fmt.Errorf("%s is required in .env", key)
	}
	return val, nil
}

func findEnvPath() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working directory: %w", err)
	}

	current := wd
	for {
		candidate := filepath.Join(current, ".env")
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}

		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}

	return "", fmt.Errorf(".env file is required, not found from %s up to filesystem root", wd)
}
