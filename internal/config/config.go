package config

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

type HTTPConfig struct {
	Port string
}

type Config struct {
	DB   DBConfig
	HTTP HTTPConfig
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		slog.Error(fmt.Sprintf("error loading .env file: %v", err))
	}

	requiredEnvs := []string{
		"POSTGRES_HOST",
		"POSTGRES_PORT",
		"POSTGRES_USERNAME",
		"POSTGRES_PASSWORD",
		"POSTGRES_DATABASE",
		"APP_PORT",
	}

	for _, value := range requiredEnvs {
		if os.Getenv(value) == "" {
			slog.Error(fmt.Sprintf("required enviroment variable %s is not set", value))
		}
	}

	return &Config{
		DB: DBConfig{
			Host:     os.Getenv("POSTGRES_HOST"),
			Port:     os.Getenv("POSTGRES_PORT"),
			User:     os.Getenv("POSTGRES_USERNAME"),
			Password: os.Getenv("POSTGRES_PASSWORD"),
			Name:     os.Getenv("POSTGRES_DATABASE"),
			SSLMode:  "disable",
		},
		HTTP: HTTPConfig{
			Port: os.Getenv("APP_PORT"),
		},
	}
}
