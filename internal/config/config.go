// Package config loads and holds the service's settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config contains configuration data from environment variables.
type Config struct {
	DatabaseURL  string
	ServerPort   string
	ServiceToken string
	JWTSecret    string
	Debug        bool
}

func getRequiredEnv(name string) (string, error) {
	value := os.Getenv(name)
	if value == "" {
		return "", fmt.Errorf("%s required", name)
	}
	return value, nil
}

// Load loads service settings from environment variables.
func Load() (*Config, error) {
	err := godotenv.Load()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("сan't load config: %w", err)
	}

	isDebug := false
	if text := os.Getenv("DEBUG"); text != "" {
		b, err := strconv.ParseBool(text)
		if err != nil {
			return nil, errors.New("DEBUG value incorrect")
		}
		isDebug = b
	}
	databaseURL, err := getRequiredEnv("DATABASE_URL")
	if err != nil {
		return nil, err
	}
	serverPort, err := getRequiredEnv("SERVER_PORT")
	if err != nil {
		return nil, err
	}
	serviceToken, err := getRequiredEnv("SERVICE_TOKEN")
	if err != nil {
		return nil, err
	}
	jwtSecret, err := getRequiredEnv("JWT_SECRET")
	if err != nil {
		return nil, err
	}
	conf := Config{
		DatabaseURL:  databaseURL,
		ServerPort:   serverPort,
		ServiceToken: serviceToken,
		JWTSecret:    jwtSecret,
		Debug:        isDebug,
	}
	return &conf, nil
}
