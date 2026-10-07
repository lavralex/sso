package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL  string
	ServerPort   string
	ServiceToken string
	Debug        bool
}

func Load() (*Config, error) {
	err := godotenv.Load()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("Can't load config: %w", err)
	}
	isDebugText := os.Getenv("DEBUG")
	isDebug, err := strconv.ParseBool(isDebugText)
	if isDebugText == "" {
		isDebug = false
	} else if err != nil {
		return nil, errors.New("DEBUG value incorrect")
	}
	conf := Config{
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		ServerPort:   os.Getenv("SERVER_PORT"),
		ServiceToken: os.Getenv("SERVICE_TOKEN"),
		Debug:        isDebug,
	}
	if conf.DatabaseURL == "" {
		return nil, errors.New("Database URL required")
	}
	if conf.ServerPort == "" {
		return nil, errors.New("Server port required")
	}
	if conf.ServiceToken == "" {
		return nil, errors.New("Service token required")
	}
	return &conf, nil
}
