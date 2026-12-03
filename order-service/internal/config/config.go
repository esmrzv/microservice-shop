package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPPort        string
	DBName          string
	DBUser          string
	DBPass          string
	DBHost          string
	DBPort          string
	ProductGRPCAddr string
	RabbitMQUrl     string

	JwtSECRET string
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("error loading .env file: %w", err)
		}
	}

	config := &Config{
		HTTPPort:        os.Getenv("HTTP_PORT"),
		DBName:          os.Getenv("DB_NAME"),
		DBUser:          os.Getenv("DB_USER"),
		DBPass:          os.Getenv("DB_PASSWORD"),
		DBHost:          os.Getenv("DB_HOST"),
		DBPort:          os.Getenv("DB_PORT"),
		JwtSECRET:       os.Getenv("JWT_SECRET"),
		ProductGRPCAddr: os.Getenv("PRODUCT_GRPC_ADDR"),
		RabbitMQUrl:     os.Getenv("RABBITMQ_URL"),
	}
	if err := config.Validate(); err != nil {
		return nil, err
	}
	return config, nil

}

func (c *Config) Validate() error {
	fields := []struct {
		name  string
		filed string
	}{
		{"HTTP_PORT", c.HTTPPort},
		{"DB_NAME", c.DBName},
		{"DB_USER", c.DBUser},
		{"DB_PASS", c.DBPass},
		{"DB_HOST", c.DBHost},
		{"DB_PORT", c.DBPort},
		{"JWT_SECRET", c.JwtSECRET},
		{"PRODUCT_GRPC_ADDR", c.ProductGRPCAddr},
		{"RABBITMQ_URL", c.RabbitMQUrl},
	}

	for _, field := range fields {
		if strings.TrimSpace(field.filed) == "" {
			return fmt.Errorf("%s is required", field.name)
		}
	}
	return nil

}
