// Package config reads and validates startup configuration from the environment.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/Debcharon/tego/internal/verification"
)

type Config struct {
	Token        string
	AdminID      int64
	Verification *verification.Config
}

func Load() (Config, error) {
	cfg := Config{Token: strings.TrimSpace(os.Getenv("BOT_TOKEN"))}
	if cfg.Token == "" {
		return Config{}, fmt.Errorf("BOT_TOKEN is required")
	}
	id, err := strconv.ParseInt(os.Getenv("ADMIN_ID"), 10, 64)
	if err != nil || id <= 0 {
		return Config{}, fmt.Errorf("ADMIN_ID must be a positive Telegram user ID")
	}
	cfg.AdminID = id
	cfg.Verification, err = verification.New(os.Getenv("VERIFY_URL"), os.Getenv("VERIFY_SIGNING_KEY"))
	if err != nil {
		return Config{}, err
	}
	return cfg, nil
}
