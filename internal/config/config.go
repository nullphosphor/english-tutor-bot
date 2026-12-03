package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Token           string
	AdminTelegramID int64
	DatabaseURL     string
	TimeZone        *time.Location
}

func LoadConfig() (Config, error) {
	var config Config

	if err := godotenv.Load(".env"); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return Config{}, fmt.Errorf("cannot load config: %w", err)
		}
	}

	botToken := strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN"))
	if botToken == "" {
		return Config{}, errors.New("empty bot token")
	}

	id := strings.TrimSpace(os.Getenv("ADMIN_TELEGRAM_ID"))
	if id == "" {
		return Config{}, errors.New("empty admin telegram ID")
	}

	adminTelegramID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return Config{}, fmt.Errorf("parse id: %w", err)
	}

	if adminTelegramID <= 0 {
		return Config{}, errors.New("admin telegram ID must be more than zero")
	}

	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		return Config{}, errors.New("empty database url")
	}

	tz := strings.TrimSpace(os.Getenv("TIME_ZONE"))
	if tz == "" {
		tz = "UTC"
	}

	zone, err := time.LoadLocation(tz)
	if err != nil {
		return Config{}, fmt.Errorf("load location: %w", err)
	}

	config.TimeZone = zone
	config.Token = botToken
	config.AdminTelegramID = adminTelegramID
	config.DatabaseURL = databaseURL

	return config, nil
}

func LoadConfigMust() Config {
	config, err := LoadConfig()

	if err != nil {
		panic(fmt.Errorf("load config must: %w", err))
	}

	return config
}
