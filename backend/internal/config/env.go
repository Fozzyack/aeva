package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

func LoadDotEnv() error {
	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("locate .env: %w", err)
	}
	return loadDotEnv(dir)
}

func loadDotEnv(dir string) error {
	path := filepath.Join(dir, ".env")
	values, err := godotenv.Read(path)
	if errors.Is(err, os.ErrNotExist) && filepath.Base(dir) == "backend" {
		parent := filepath.Dir(dir)
		if _, statErr := os.Stat(filepath.Join(parent, "docker-compose.yaml")); statErr == nil {
			path = filepath.Join(parent, ".env")
			values, err = godotenv.Read(path)
		}
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		var pathErr *os.PathError
		if errors.As(err, &pathErr) {
			return fmt.Errorf("load .env: %w", err)
		}
		return fmt.Errorf("invalid .env syntax in %s", path)
	}
	for key, value := range values {
		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, value); err != nil {
				return fmt.Errorf("set environment variable %q from %s: %w", key, path, err)
			}
		}
	}
	return nil
}
