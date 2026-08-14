package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	PostgresDSN       string
	BootstrapAdmin    string
	BootstrapPassword string
	EncryptionKey     string
	ListenAddress     string
}

func Load() (Config, error) {
	cfg := Config{
		PostgresDSN:       strings.TrimSpace(os.Getenv("POSTGRES_DSN")),
		BootstrapAdmin:    strings.TrimSpace(os.Getenv("BOOTSTRAP_ADMIN")),
		BootstrapPassword: os.Getenv("BOOTSTRAP_ADMIN_PASSWORD"),
		EncryptionKey:     os.Getenv("ENCRYPTION_KEY"),
		ListenAddress:     ":8080",
	}
	var missing []string
	for name, value := range map[string]string{
		"POSTGRES_DSN":             cfg.PostgresDSN,
		"BOOTSTRAP_ADMIN":          cfg.BootstrapAdmin,
		"BOOTSTRAP_ADMIN_PASSWORD": cfg.BootstrapPassword,
		"ENCRYPTION_KEY":           cfg.EncryptionKey,
	} {
		if value == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return Config{}, fmt.Errorf("required environment variables are missing: %s", strings.Join(missing, ", "))
	}
	if len(cfg.BootstrapPassword) < 12 {
		return Config{}, errors.New("BOOTSTRAP_ADMIN_PASSWORD must be at least 12 characters")
	}
	if len(cfg.EncryptionKey) < 32 {
		return Config{}, errors.New("ENCRYPTION_KEY must be at least 32 characters")
	}
	return cfg, nil
}
