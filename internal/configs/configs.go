package config

import (
	"fmt"

	"github.com/caarlos0/env/v6"
	"github.com/joho/godotenv"
)

type Config struct {
	RMQLogin      string `env:"RabbitLogin"`
	RMQPassword   string `env:"RabbitPassword"`
	RMQPort       string `env:"RabbitPort"`
	Provider      string `env:"Provider"`
	SMTP_Host     string `env:"SMTP_Host"`
	SMTP_Port     string `env:"SMTP_Port"`
	SMTP_email    string `env:"SMTP_email"`
	SMTP_Password string `env:"SMTP_Password"`
	SMTP_email_to string `env:"SMTP_email_to"`
	Ya360_name    string `env:"Ya360_name"`
}

func Load() (*Config, error) {
	if err := godotenv.Load("./.env"); err != nil {
		return nil, fmt.Errorf("error loading .env file: %w", err)
	}

	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
