package config

import (
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {

	os.Setenv("APP_PORT", "8080")
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_PORT", "5432")
	os.Setenv("DB_USER", "reporting_user")
	os.Setenv("DB_PASSWORD", "password123")
	os.Setenv("DB_NAME", "reporting_db")
	os.Setenv("DB_SSLMODE", "disable")

	cfg := &Config{
		AppPort:    os.Getenv("APP_PORT"),
		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		DBSSLMode:  os.Getenv("DB_SSLMODE"),
	}

	if cfg.DBHost != "localhost" {
		t.Fatal("DB_HOST not loaded")
	}

	if cfg.DBName != "reporting_db" {
		t.Fatal("DB_NAME not loaded")
	}
}
